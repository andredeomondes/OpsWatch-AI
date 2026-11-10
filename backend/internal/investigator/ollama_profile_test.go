package investigator

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/andredeomondes/OpsWatch-AI/backend/internal/ai"
)

// This opt-in profile sends only synthetic evidence to an isolated Ollama.
func TestOllamaLocalProfile(t *testing.T) {
	endpoint := os.Getenv("OPSWATCH_PROFILE_OLLAMA_URL")
	if endpoint == "" {
		t.Skip("configure an isolated Ollama on loopback")
	}
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "http" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || !net.ParseIP(u.Hostname()).IsLoopback() {
		t.Fatal("use a loopback HTTP origin without credentials")
	}
	models := strings.Split(os.Getenv("OPSWATCH_PROFILE_OLLAMA_MODELS"), ",")
	if len(models) > 3 {
		t.Fatal("profile at most three local models")
	}
	client := &http.Client{
		Transport:     &http.Transport{DialContext: (&net.Dialer{Timeout: 2 * time.Second}).DialContext},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	defer client.CloseIdleConnections()
	for _, model := range models {
		if !ai.ValidModel(model) || strings.Contains(model, "/") || strings.HasSuffix(model, ":cloud") {
			t.Fatal("provide installed local model names")
		}
		var listed struct {
			Models []struct {
				Name       string `json:"name"`
				RemoteHost string `json:"remote_host"`
			} `json:"models"`
		}
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		request, _ := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"/api/tags", nil)
		response, err := client.Do(request)
		if err != nil {
			cancel()
			t.Fatal(err)
		}
		err = json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&listed)
		response.Body.Close()
		cancel()
		found := false
		for _, item := range listed.Models {
			found = found || item.Name == model && item.RemoteHost == ""
		}
		if response.StatusCode != http.StatusOK || err != nil || !found {
			t.Fatalf("model %s is absent from the local catalog", model)
		}
		for _, mode := range []string{"full-cold", "full-warm", "compact"} {
			t.Run(model+"/"+mode, func(t *testing.T) {
				profileOllama(t, client, endpoint, model, mode)
			})
		}
	}
}

func profileOllama(t *testing.T, client *http.Client, endpoint, model, mode string) {
	const service = "checkout-lab"
	const limit = 768
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	start := now.Add(-time.Minute)
	alert := map[string]string{"name": "CheckoutLaboratorioDegradado", "status": "firing", "summary": "Checkout com lentidão ou erros", "description": "Compare a duração com os logs do checkout."}
	points := make([]map[string]any, 0, 12)
	for i := range 12 {
		points = append(points, map[string]any{"time": start.Add(time.Duration(i) * 5 * time.Second).UnixMilli(), "value": []float64{0.025, 0.85, 0.15}[min(i/4, 2)]})
	}
	logs := make([]map[string]string, 0, 6)
	for i := range 6 {
		status := []int{500, 503, 200}[i/2]
		logs = append(logs, map[string]string{"time": now.Add(-time.Duration(i) * time.Second).Format(time.RFC3339), "line": fmt.Sprintf(`{"service":"checkout-lab","status":%d,"message":"Resposta sintética do checkout","durationMs":%d}`, status, 25+i*150)})
	}
	if mode == "compact" {
		points = []map[string]any{points[0], points[4], points[8], points[11]}
		logs = []map[string]string{logs[0], logs[2], logs[4]}
	}
	samples := []promptEvidence{
		{ID: 1, Kind: "alert", Start: now, End: now, Sample: alert},
		{ID: 2, Kind: "metric", Start: start, End: now, Sample: points},
		{ID: 3, Kind: "log", Start: start, End: now, Sample: logs},
	}
	prompt, _ := json.Marshal(map[string]any{"service": service, "evidence": samples})
	numCtx := len(ai.Instructions) + len(prompt) + limit + 256
	body, _ := json.Marshal(map[string]any{
		"model": model, "stream": true, "keep_alive": "5m", "format": ai.ReportSchema(service, []int64{1, 2, 3}, true),
		"messages": []map[string]string{{"role": "system", "content": ai.Instructions}, {"role": "user", "content": string(prompt)}},
		"options":  map[string]any{"temperature": 0, "num_ctx": numCtx, "num_predict": limit},
	})
	ctx, cancel := context.WithTimeout(t.Context(), 65*time.Second)
	defer cancel()
	started := time.Now()
	var connected time.Duration
	ctx = httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{GotConn: func(httptrace.GotConnInfo) { connected = time.Since(started) }})
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, endpoint+"/api/chat", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("Ollama HTTP %d", res.StatusCode)
	}
	var output strings.Builder
	var first time.Duration
	decoder := json.NewDecoder(io.LimitReader(res.Body, 2<<20))
	for {
		var event struct {
			Message struct{ Content string }
			Done    bool
			Reason  string        `json:"done_reason"`
			Load    time.Duration `json:"load_duration"`
			Prompt  time.Duration `json:"prompt_eval_duration"`
			Eval    time.Duration `json:"eval_duration"`
			Total   time.Duration `json:"total_duration"`
			Input   int           `json:"prompt_eval_count"`
			Output  int           `json:"eval_count"`
		}
		if err := decoder.Decode(&event); err != nil {
			t.Fatalf("elapsed=%s first=%s context=%d: %v", time.Since(started), first, numCtx, err)
		}
		if first == 0 && event.Message.Content != "" {
			first = time.Since(started)
		}
		output.WriteString(event.Message.Content)
		if event.Done {
			_, reportErr := ai.ValidateReport(output.String(), service, []int64{1, 2, 3}, Redact)
			t.Logf("prompt_bytes=%d requested_ctx=%d connection=%s first=%s wall=%s load=%s prompt_eval=%s eval=%s server_total=%s input=%d output=%d reason=%s report_valid=%t",
				len(prompt), numCtx, connected, first, time.Since(started), event.Load, event.Prompt, event.Eval, event.Total, event.Input, event.Output, event.Reason, reportErr == nil && event.Reason == "stop")
			return
		}
	}
}
