package httpapi

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequestLogUsesGeneratedIDAndRouteTemplate(t *testing.T) {
	var logs bytes.Buffer
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/resources/{id}", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	})
	req := httptest.NewRequest("POST", "/api/resources/private-path?token=private-query", strings.NewReader("private-body"))
	req.Header.Set("X-Request-ID", "spoofed-id")
	req.Header.Set("Authorization", "private-header")
	res := httptest.NewRecorder()
	observeRequests(mux, slog.New(slog.NewJSONHandler(&logs, nil))).ServeHTTP(res, req)
	id := res.Header().Get("X-Request-ID")
	if len(id) != 32 || !strings.Contains(logs.String(), id) ||
		!strings.Contains(logs.String(), "POST /api/resources/{id}") || res.Code != http.StatusBadRequest {
		t.Fatalf("response %d, request ID %q, log %s", res.Code, id, logs.String())
	}
	for _, secret := range []string{"private-path", "private-query", "private-body", "private-header", "spoofed-id"} {
		if strings.Contains(logs.String(), secret) {
			t.Fatalf("unexpected input in logs: %s", secret)
		}
	}
}
