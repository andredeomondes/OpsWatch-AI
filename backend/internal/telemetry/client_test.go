package telemetry

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestDestinationPolicy(t *testing.T) {
	for _, value := range []string{"127.0.0.1", "172.18.0.3", "192.168.1.8", "::1", "fd12::42"} {
		if !safeIP(netip.MustParseAddr(value)) {
			t.Errorf("blocked local address %s", value)
		}
	}
	for _, value := range []string{"169.254.169.254", "::ffff:169.254.169.254", "fd00:ec2::254", "100.100.100.200", "168.63.129.16", "0.0.0.1", "224.0.0.1", "fe80::1"} {
		if safeIP(netip.MustParseAddr(value)) {
			t.Errorf("accepted blocked address %s", value)
		}
	}
	client, err := NewClient(`{"http://prometheus:9090":{}}`)
	if err != nil {
		t.Fatal(err)
	}
	for _, endpoint := range []string{"http://prometheus:9090@other", "http://prometheus:9090?token=x", "http://prometheus:9090/../api", "http://prometheus:9090#frag", "http://another:9090", "file:///tmp/secret"} {
		if _, err := client.Endpoint(endpoint); !errors.Is(err, ErrEndpoint) {
			t.Errorf("accepted %s", endpoint)
		}
	}
	if result, err := client.Endpoint("http://prometheus:9090/prefix/"); err != nil || result != "http://prometheus:9090/prefix" {
		t.Fatal(result, err)
	}
	if _, err := NewClient(`{"http://prometheus:9090":{"bearerToken":"secret"}}`); err == nil {
		t.Fatal("allowed bearer without TLS")
	}
}

func TestSelectorValidation(t *testing.T) {
	valid := Binding{SourceID: 1, Kind: Prometheus, LabelName: "job", LabelValue: `a"} or {job="b`, MetricName: "up"}
	if !ValidBinding(valid) || selector(valid) != `{job="a\"} or {job=\"b"}` {
		t.Fatalf("selector: %s", selector(valid))
	}
	valid.MetricName = "up or vector(1)"
	if ValidBinding(valid) {
		t.Fatal("accepted expression in metric name")
	}
}

func TestProviderQueries(t *testing.T) {
	end := time.Now().Truncate(time.Second)
	start := end.Add(-time.Hour)
	fixture := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		values := r.URL.Query()
		var data any
		switch r.URL.Path {
		case "/proxy/api/v1/query":
			if values.Get("query") != "vector(1)" {
				t.Error("invalid Prometheus probe")
			}
			data = map[string]any{"resultType": "vector", "result": []any{}}
		case "/proxy/api/v1/query_range":
			if values.Get("query") != `avg(up{job="checkout"})` || values.Get("step") != "16" || values.Get("timeout") != "2s" {
				t.Error("unexpected metrics query")
			}
			data = map[string]any{"resultType": "matrix", "result": []any{map[string]any{"values": [][]any{{start.Unix(), "1"}, {end.Unix(), "NaN"}}}}}
		case "/loki/api/v1/labels":
			data = []string{"job"}
		case "/loki/api/v1/query_range":
			if values.Get("query") != `{job="checkout"}` || values.Get("limit") != "100" || values.Get("direction") != "backward" {
				t.Error("unexpected logs query")
			}
			data = map[string]any{"resultType": "streams", "result": []any{map[string]any{"values": [][]string{
				{strconv.FormatInt(start.UnixNano(), 10), "older"},
				{strconv.FormatInt(end.Add(-time.Second).UnixNano(), 10), strings.Repeat("é", 3000)},
			}}}}
		default:
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "success", "data": data})
	}))
	defer fixture.Close()
	client, err := NewClient(fmt.Sprintf(`{%q:{}}`, fixture.URL))
	if err != nil {
		t.Fatal(err)
	}
	prom := Source{Endpoint: fixture.URL + "/proxy", Kind: Prometheus, TimeoutSeconds: 2}
	loki := Source{Endpoint: fixture.URL, Kind: Loki, TimeoutSeconds: 2}
	for _, source := range []Source{prom, loki} {
		if err := client.Test(context.Background(), source); err != nil {
			t.Fatal(err)
		}
	}
	binding := Binding{LabelName: "job", LabelValue: "checkout", MetricName: "up"}
	metrics, err := client.Metrics(context.Background(), prom, binding, start, end)
	if err != nil || len(metrics) != 1 || metrics[0].Value != 1 {
		t.Fatal(metrics, err)
	}
	logs, err := client.Logs(context.Background(), loki, binding, start, end)
	if err != nil || len(logs) != 2 || !strings.HasSuffix(logs[0].Line, "…") || logs[1].Line != "older" {
		t.Fatal("unexpected logs", err)
	}
}

func TestProviderFailures(t *testing.T) {
	fixture := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/redirect/api/v1/query":
			http.Redirect(w, r, "/followed", 302)
		case "/followed":
			t.Error("client followed redirect")
		case "/auth/api/v1/query":
			w.WriteHeader(401)
		case "/slow/api/v1/query":
			<-r.Context().Done()
		case "/large/api/v1/query":
			_, _ = io.WriteString(w, strings.Repeat("x", maxBody+1))
		default:
			_, _ = io.WriteString(w, `{"status":"success","data":{"resultType":"matrix"}}`)
		}
	}))
	defer fixture.Close()
	client, err := NewClient(fmt.Sprintf(`{%q:{}}`, fixture.URL))
	if err != nil {
		t.Fatal(err)
	}
	for suffix, want := range map[string]error{"/redirect": ErrUpstream, "/auth": ErrCredentials, "/slow": ErrTimeout, "/large": ErrLimit, "/malformed": ErrResponse} {
		err := client.Test(context.Background(), Source{Kind: Prometheus, Endpoint: fixture.URL + suffix, TimeoutSeconds: 1})
		if !errors.Is(err, want) {
			t.Errorf("%s: got %v, want %v", suffix, err, want)
		}
	}
}

func TestSourcePreview(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	binding := Binding{LabelName: "service", LabelValue: `sample" or {}`}
	fixture := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		params := r.URL.Query()
		var data any
		switch r.URL.Path {
		case "/api/v1/label/__name__/values":
			if params.Get("limit") != "20" || params.Get("start") != strconv.FormatInt(now.Add(-15*time.Minute).Unix(), 10) {
				t.Error("unbounded metric preview")
			}
			data = []string{"up", "invalid\nmetric", "up", "http_duration_seconds"}
		case "/loki/api/v1/labels":
			if params.Get("since") != "15m" {
				t.Error("unbounded label preview")
			}
			data = []string{"service", "environment"}
		case "/loki/api/v1/query_range":
			if params.Get("limit") != "5" || params.Get("query") != `{service="sample\" or {}"}` ||
				params.Get("start") != strconv.FormatInt(now.Add(-15*time.Minute).UnixNano(), 10) {
				t.Error("unbounded or unescaped Loki preview")
			}
			data = map[string]any{"resultType": "streams", "result": []any{map[string]any{"values": [][]string{
				{strconv.FormatInt(now.Add(-time.Second).UnixNano(), 10), "sample"},
			}}}}
		default:
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "success", "data": data})
	}))
	defer fixture.Close()
	client, err := NewClient(fmt.Sprintf(`{%q:{}}`, fixture.URL))
	if err != nil {
		t.Fatal(err)
	}
	source := Source{Endpoint: fixture.URL, Kind: Prometheus, TimeoutSeconds: 2}
	names, err := client.PreviewNames(t.Context(), source, now)
	if err != nil || !slices.Equal(names, []string{"http_duration_seconds", "up"}) {
		t.Fatal(names, err)
	}
	source.Kind = Loki
	names, err = client.PreviewNames(t.Context(), source, now)
	if err != nil || !slices.Equal(names, []string{"environment", "service"}) {
		t.Fatal(names, err)
	}
	logs, err := client.PreviewLogs(t.Context(), source, binding, now)
	if err != nil || len(logs) != 1 || logs[0].Line != "sample" {
		t.Fatal(logs, err)
	}
}

func TestServerSideCredentials(t *testing.T) {
	fixture := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer fixture-token" || r.Header.Get("X-Scope-OrgID") != "tenant-a" {
			t.Error("expected server-side credentials for Loki")
		}
		if r.URL.RawQuery != "since=15m" {
			t.Error("unexpected URL parameters")
		}
		_, _ = io.WriteString(w, `{"status":"success","data":["service_name"]}`)
	}))
	defer fixture.Close()
	client, err := NewClient(fmt.Sprintf(`{%q:{"bearerToken":"fixture-token","lokiTenant":"tenant-a"}}`, fixture.URL))
	if err != nil {
		t.Fatal(err)
	}
	client.http.Transport.(*http.Transport).TLSClientConfig = fixture.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
	if err := client.Test(context.Background(), Source{Kind: Loki, Endpoint: fixture.URL, TimeoutSeconds: 2}); err != nil {
		t.Fatal(err)
	}
}
