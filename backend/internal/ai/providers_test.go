package ai

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

type rewriteTransport struct{ target *url.URL }

func (r rewriteTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.URL.Scheme, clone.URL.Host = r.target.Scheme, r.target.Host
	return http.DefaultTransport.RoundTrip(clone)
}

func TestProviderWireContracts(t *testing.T) {
	fixture := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var response string
		switch r.URL.Path {
		case "/api/v1/key":
			if r.Header.Get("Authorization") != "Bearer fixture-key" {
				w.WriteHeader(401)
				return
			}
			response = `{"data":{}}`
		case "/api/v1/models":
			response = `{"data":[{"id":"vendor/model:free","supported_parameters":["response_format"],"pricing":{"prompt":"0","completion":"0"}},{"id":"openrouter/free","supported_parameters":["structured_outputs"],"pricing":{"prompt":"0","completion":"0"}},{"id":"vendor/incompatible","supported_parameters":[],"pricing":{"prompt":"0","completion":"0"}}]}`
		case "/api/v1/chat/completions", "/v1/chat/completions":
			if r.URL.Path == "/api/v1/chat/completions" {
				var request struct {
					Model          string
					ResponseFormat struct{ Type string } `json:"response_format"`
					Provider       struct {
						MaxPrice map[string]float64 `json:"max_price"`
					}
				}
				if err := json.NewDecoder(r.Body).Decode(&request); err != nil ||
					len(request.Provider.MaxPrice) != 3 || request.Provider.MaxPrice["prompt"] != 0 ||
					request.Provider.MaxPrice["completion"] != 0 || request.Provider.MaxPrice["request"] != 0 {
					t.Errorf("free route must enforce zero pricing: %+v, %v", request, err)
				}
				if (request.Model == "openrouter/free" && request.ResponseFormat.Type != "json_schema") ||
					(request.Model != "openrouter/free" && request.ResponseFormat.Type != "json_object") {
					t.Errorf("incompatible response format for %s: %s", request.Model, request.ResponseFormat.Type)
				}
			}
			response = `{"model":"vendor/actual","choices":[{"finish_reason":"stop","message":{"content":"{}"}}],"usage":{"prompt_tokens":12,"completion_tokens":4}}`
		case "/v1/models":
			response = `{"data":[{"id":"compatible-model"}]}`
		case "/v1beta/models":
			if r.Header.Get("x-goog-api-key") != "fixture-key" {
				t.Error("missing Gemini key header")
			}
			response = `{"models":[{"name":"models/gemini-fixture","supportedGenerationMethods":["generateContent"]}]}`
		case "/v1beta/models/gemini-fixture:generateContent":
			response = `{"modelVersion":"gemini-fixture","candidates":[{"finishReason":"STOP","content":{"parts":[{"text":"{}"}]}}],"usageMetadata":{"promptTokenCount":12,"candidatesTokenCount":4}}`
		case "/api/tags":
			response = `{"models":[{"name":"local-fixture"}]}`
		case "/api/show":
			response = `{"capabilities":["completion"]}`
		case "/api/chat":
			var request struct{ Format json.RawMessage }
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil ||
				!strings.Contains(string(request.Format), `"enum":[42]`) ||
				!strings.Contains(string(request.Format), `"enum":["Checkout"]`) {
				t.Error("local format must constrain evidence references and the service name")
			}
			response = `{"model":"local-fixture","done":true,"done_reason":"stop","message":{"content":"{}"},"prompt_eval_count":12,"eval_count":4}`
		default:
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(response))
	}))
	defer fixture.Close()
	c, err := NewClient(`["http://local.test","https://compatible.test/v1"]`, base64.StdEncoding.EncodeToString(make([]byte, 32)))
	if err != nil {
		t.Fatal(err)
	}
	target, _ := url.Parse(fixture.URL)
	wire := &http.Client{Transport: rewriteTransport{target}}
	c.cloud, c.local, c.remote = wire, wire, wire
	for _, p := range []Provider{
		{Kind: OpenRouter, Endpoint: routerBase, Model: "vendor/model:free"},
		{Kind: OpenRouter, Endpoint: routerBase, Model: "openrouter/free"},
		{Kind: Gemini, Endpoint: geminiBase, Model: "gemini-fixture", JSONConfirmed: true, FreeConfirmed: true},
		{Kind: Ollama, Endpoint: "http://local.test", Model: "local-fixture"},
		{Kind: Compatible, Endpoint: "https://compatible.test/v1", Model: "compatible-model", JSONConfirmed: true, FreeConfirmed: true},
	} {
		t.Run(p.Model, func(t *testing.T) {
			if p.Kind == OpenRouter || p.Kind == Gemini {
				p.Secret, err = c.Seal(p, "fixture-key")
				if err != nil || strings.Contains(string(p.Secret), "fixture-key") {
					t.Fatal("credential was not encrypted", err)
				}
			}
			_, model, err := c.Verify(context.Background(), p)
			if err != nil || !model.Structured || !model.Free {
				t.Fatal(model, err)
			}
			var schema json.RawMessage
			if model.NativeSchema || p.Kind == Ollama {
				schema = ReportSchema("Checkout", []int64{42}, p.Kind == Ollama)
			}
			raw, usage, err := c.Generate(context.Background(), p, "system", "{}", 256, schema)
			if err != nil || raw != "{}" || usage.InputTokens == nil || *usage.InputTokens != 12 {
				t.Fatal(raw, usage, err)
			}
		})
	}
	p := Provider{Kind: OpenRouter, Endpoint: routerBase, Model: "vendor/incompatible"}
	p.Secret, _ = c.Seal(p, "fixture-key")
	if _, _, err := c.Verify(context.Background(), p); err == nil {
		t.Fatal("accepted incompatible model")
	}
	p.Secret, _ = c.Seal(p, "wrong-key")
	if _, err := c.Discover(context.Background(), p); !errors.Is(err, Failure{Code: "invalid_key"}) {
		t.Fatal(err)
	}
	if _, err := c.Endpoint(Compatible, "https://169.254.169.254/v1"); err == nil {
		t.Fatal("accepted unapproved endpoint")
	}
}

func TestFailureClassification(t *testing.T) {
	now := time.Now()
	if got := classify(429, "15", nil, now); got.Code != "rate_limited" || !got.Retry || got.RetryAfter != 15*time.Second {
		t.Fatal(got)
	}
	if got := classify(429, "10", []byte(`{"error":{"status":"RESOURCE_EXHAUSTED","details":[{"@type":"type.googleapis.com/google.rpc.RetryInfo","retryDelay":"19.5s"}]}}`), now); got.Code != "rate_limited" || got.RetryAfter != 19500*time.Millisecond {
		t.Fatal(got)
	}
	if got := classify(503, now.Add(time.Minute).UTC().Format(http.TimeFormat), nil, now); got.Code != "upstream_unavailable" || got.RetryAfter < 59*time.Second {
		t.Fatal(got)
	}
	if got := classify(400, "", []byte(`{"error":{"details":[{"reason":"API_KEY_INVALID"}]}}`), now); got.Code != "invalid_key" || got.Retry {
		t.Fatal(got)
	}
	if got := classify(403, "", []byte(`{"error":{"message":"Blocked by safety policy"}}`), now); got.Code != "safety_refusal" || got.Retry {
		t.Fatal(got)
	}
	fixture := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
	defer fixture.Close()
	c, err := NewClient(`["`+fixture.URL+`"]`, "")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer cancel()
	_, err = c.Discover(ctx, Provider{Kind: Ollama, Endpoint: fixture.URL})
	var failure Failure
	if !errors.As(err, &failure) || failure.Code != "timeout" {
		t.Fatal(err)
	}
}

func TestOllamaBlocksRemoteModelsBeforeSendingEvidence(t *testing.T) {
	fixture := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			_, _ = w.Write([]byte(`{"models":[{"name":"cloud-alias","remote_host":"https://ollama.com"},{"name":"example:cloud"},{"name":"fixture-local"}]}`))
		case "/api/show":
			_, _ = w.Write([]byte(`{"capabilities":["completion"],"remote_model":"example","remote_host":"https://ollama.com"}`))
		default:
			t.Errorf("sent a request to %s before confirming a local model", r.URL.Path)
			w.WriteHeader(500)
		}
	}))
	defer fixture.Close()
	client, err := NewClient(`["`+fixture.URL+`"]`, "")
	if err != nil {
		t.Fatal(err)
	}
	p := Provider{Kind: Ollama, Endpoint: fixture.URL, Model: "cloud-alias"}
	models, err := client.Discover(context.Background(), p)
	if err != nil || len(models) != 1 || models[0].ID != "fixture-local" {
		t.Fatalf("catalog: %+v, %v", models, err)
	}
	if _, _, err := client.Generate(context.Background(), p, "system", "evidence", 256, nil); !errors.Is(err, Failure{Code: "incompatible"}) {
		t.Fatalf("generate: %v", err)
	}
}

func TestGenerationTimeout(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	fixture := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/show":
			_, _ = w.Write([]byte(`{"capabilities":["completion"]}`))
		case "/api/chat":
			_, _ = io.Copy(io.Discard, r.Body)
			close(started)
			select {
			case <-r.Context().Done():
			case <-release:
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer func() { close(release); fixture.Close() }()
	client, err := NewClient(`["`+fixture.URL+`"]`, "")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	_, _, err = client.Generate(ctx, Provider{Kind: Ollama, Endpoint: fixture.URL, Model: "local-fixture"}, "system", "{}", 256, nil)
	if !errors.Is(err, Failure{Code: "timeout", Retry: true}) {
		t.Fatalf("expected retryable timeout, got %v", err)
	}
	select {
	case <-started:
	default:
		t.Fatal("generation was not reached")
	}
}

func TestReportValidation(t *testing.T) {
	raw := `{"version":1,"inconclusive":false,"summary":"Resumo","affectedServices":["Checkout"],"facts":[{"text":"Fato","evidenceIds":[1]}],"hypotheses":[{"text":"Hipótese","supporting":[1],"contrary":[],"missing":[]}],"recommendations":[],"missingEvidence":[],"risks":[],"limitations":["Limitação"]}`
	clean := func(text string, _ int) string { return text }
	if _, err := ValidateReport(raw, "Checkout", []int64{1}, clean); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{raw[:len(raw)-2], strings.Replace(raw, "[1]", "[2]", 1), raw + " {}", strings.Replace(raw, "Checkout", "Outro serviço", 1)} {
		if _, err := ValidateReport(bad, "Checkout", []int64{1}, clean); err == nil {
			t.Fatal("accepted invalid report")
		}
	}
}
