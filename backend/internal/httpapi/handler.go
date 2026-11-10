package httpapi

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
)

type Store interface {
	authStore
	catalogStore
	incidentStore
	operationsStore
	investigationStore
	aiStore
	Ping(context.Context) error
	Initialized(context.Context) (bool, error)
}

func New(store Store, logger *slog.Logger, config Config) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/healthz", func(w http.ResponseWriter, r *http.Request) {
		respond(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /api/readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := store.Ping(ctx); err != nil {
			unavailable(w, logger, "readiness")
			return
		}
		respond(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /api/setup/status", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		initialized, err := store.Initialized(ctx)
		if err != nil {
			unavailable(w, logger, "setup_status")
			return
		}
		respond(w, http.StatusOK, map[string]bool{"initialized": initialized})
	})
	access := authentication{store: store, logger: logger, config: config,
		attempts: &credentialLimiter{buckets: make(map[string]*credentialBucket)}, passwordWork: make(chan struct{}, 2)}
	access.register(mux)
	operationsAPI{store: store, logger: logger}.register(mux, access)
	investigationAPI{store: store, logger: logger}.register(mux, access)
	if config.AI != nil {
		aiAPI{store: store, privacy: store, client: config.AI, logger: logger}.register(mux, access)
	}
	incidentAPI{store: store, logger: logger, token: config.AlertmanagerToken, slots: make(chan struct{}, 8)}.register(mux, access)
	if config.Telemetry != nil {
		catalog{store: store, client: config.Telemetry, logger: logger}.register(mux, access)
	}
	mux.HandleFunc("GET /api/", func(w http.ResponseWriter, _ *http.Request) {
		fail(w, http.StatusNotFound, "not_found", "Rota não encontrada.")
	})
	if config.StaticDir != "" {
		mux.HandleFunc("GET /", frontend(config.StaticDir))
	}
	return observeRequests(mux, logger)
}

func unavailable(w http.ResponseWriter, logger *slog.Logger, operation string) {
	logger.Warn("database operation failed", "operation", operation, "request_id", w.Header().Get("X-Request-ID"))
	respond(w, http.StatusServiceUnavailable, map[string]any{
		"error": map[string]string{
			"code":    "database_unavailable",
			"message": "O banco de dados está indisponível.",
		},
	})
}

func respond(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
