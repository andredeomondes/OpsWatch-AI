package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

type observedResponse struct {
	http.ResponseWriter
	status int
}

func (w *observedResponse) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (w *observedResponse) WriteHeader(status int) {
	if w.status == 0 && status >= 200 {
		w.status = status
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *observedResponse) Write(data []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(data)
}

func observeRequests(next http.Handler, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		if r.URL.Path != "/api" && !strings.HasPrefix(r.URL.Path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}
		var nonce [16]byte
		_, _ = rand.Read(nonce[:])
		id := hex.EncodeToString(nonce[:])
		w.Header().Set("X-Request-ID", id)
		start := time.Now()
		result := &observedResponse{ResponseWriter: w}
		next.ServeHTTP(result, r)
		status := result.status
		if status == 0 {
			status = http.StatusOK
		}
		if status == 200 && (r.Pattern == "GET /api/healthz" || r.Pattern == "GET /api/readyz") {
			return
		}
		level := slog.LevelInfo
		if status >= 500 {
			level = slog.LevelWarn
		}
		logger.Log(r.Context(), level, "api request", "request_id", id, "route", r.Pattern,
			"status", status, "duration_ms", time.Since(start).Milliseconds())
	})
}
