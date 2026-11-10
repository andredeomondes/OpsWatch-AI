package ai

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/netip"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

func TestLiveOllamaProtocol(t *testing.T) {
	endpoint := os.Getenv("OPSWATCH_LIVE_OLLAMA_URL")
	if endpoint == "" {
		t.Skip("set the URL of an isolated, cloud-disabled Ollama")
	}
	model := os.Getenv("OPSWATCH_LIVE_OLLAMA_MODEL")
	target, err := url.Parse(endpoint)
	if err != nil || target.Scheme != "http" {
		t.Fatal("expected a loopback HTTP Ollama endpoint")
	}
	ip, err := netip.ParseAddr(target.Hostname())
	if err != nil || !ip.IsLoopback() || !ValidModel(model) {
		t.Fatal("live protocol test accepts only a loopback IP and an installed model")
	}

	check := func(t *testing.T, client *Client, provider Provider, schema json.RawMessage) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		_, found, err := client.Verify(ctx, provider)
		if err != nil || !found.Free || !found.Structured {
			t.Fatalf("installed model verification failed: %v", err)
		}
		const service = "Synthetic Checkout"
		const prompt = `The only evidence is alert 17 for Synthetic Checkout. Return this report as JSON:
{"version":1,"inconclusive":true,"summary":"Alerta sintético.","affectedServices":["Synthetic Checkout"],"facts":[{"text":"Alerta observado.","evidenceIds":[17]}],"hypotheses":[],"recommendations":[],"missingEvidence":[],"risks":[],"limitations":["Somente um alerta sintético."]}`
		raw, usage, err := client.Generate(ctx, provider, "Return the complete example JSON exactly. Do not add commentary.", prompt, 768, schema)
		if err != nil {
			t.Fatalf("generation failed: %v", err)
		}
		if usage.ActualModel == "" || usage.InputTokens == nil || usage.OutputTokens == nil ||
			*usage.InputTokens < 1 || *usage.OutputTokens < 1 || *usage.OutputTokens > 768 {
			t.Fatal("missing model or out-of-budget token counters")
		}
		t.Logf("model=%s input_tokens=%d output_tokens=%d", usage.ActualModel, *usage.InputTokens, *usage.OutputTokens)
		if _, err := ValidateReport(raw, service, []int64{17}, func(s string, _ int) string { return s }); err != nil {
			var shape Report
			decoded := json.Unmarshal([]byte(raw), &shape) == nil
			inconclusive := shape.Inconclusive != nil && *shape.Inconclusive
			t.Fatalf("output outside report contract: JSON=%t decoded=%t version=%d summary=%t inconclusive=%t services=%d facts=%d hypotheses=%d limitations=%d",
				json.Valid([]byte(raw)), decoded, shape.Version, strings.TrimSpace(shape.Summary) != "", inconclusive,
				len(shape.AffectedServices), len(shape.Facts), len(shape.Hypotheses), len(shape.Limitations))
		}
	}

	t.Run("native", func(t *testing.T) {
		targets, _ := json.Marshal([]string{endpoint})
		client, err := NewClient(string(targets), "")
		if err != nil {
			t.Fatal(err)
		}
		check(t, client, Provider{Kind: Ollama, Endpoint: endpoint, Model: model}, ReportSchema("Synthetic Checkout", []int64{17}, true))
	})
	t.Run("compatible", func(t *testing.T) {
		if os.Getenv("OPSWATCH_LIVE_LOCAL_COMPATIBLE") != "1" {
			t.Skip("explicit opt-in is required for the local TLS compatibility fixture")
		}
		proxy := httptest.NewTLSServer(httputil.NewSingleHostReverseProxy(target))
		defer proxy.Close()
		compatibleEndpoint := proxy.URL + "/v1"
		targets, _ := json.Marshal([]string{compatibleEndpoint})
		client, err := NewClient(string(targets), "")
		if err != nil {
			t.Fatal(err)
		}
		roots := proxy.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs
		transport := client.remote.Transport.(*http.Transport)
		transport.TLSClientConfig = &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}
		// The actual inference target and the TLS listener both remain on loopback.
		host, _, _ := net.SplitHostPort(proxy.Listener.Addr().String())
		if address, err := netip.ParseAddr(host); err != nil || !address.IsLoopback() {
			t.Fatal("compatibility proxy must be loopback")
		}
		check(t, client, Provider{Kind: Compatible, Endpoint: compatibleEndpoint, Model: model, JSONConfirmed: true, FreeConfirmed: true}, nil)
	})
}
