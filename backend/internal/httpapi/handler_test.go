package httpapi

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type testStore struct {
	Store
	initialized bool
	err         error
}

func (s testStore) Ping(context.Context) error                         { return s.err }
func (s testStore) Initialized(context.Context) (bool, error)          { return s.initialized, s.err }
func (s testStore) RecordWebhookFailure(context.Context, string) error { return nil }

func TestFoundationEndpoints(t *testing.T) {
	dbError := errors.New("private database detail")
	cases := []struct {
		name   string
		path   string
		store  testStore
		status int
		body   string
	}{
		{"liveness independent of database", "/api/healthz", testStore{err: dbError}, 200, `"status":"ok"`},
		{"database ready", "/api/readyz", testStore{}, 200, `"status":"ok"`},
		{"database unavailable", "/api/readyz", testStore{err: dbError}, 503, `"code":"database_unavailable"`},
		{"new instance", "/api/setup/status", testStore{}, 200, `"initialized":false`},
		{"initialized instance", "/api/setup/status", testStore{initialized: true}, 200, `"initialized":true`},
		{"status unavailable", "/api/setup/status", testStore{err: dbError}, 503, `"code":"database_unavailable"`},
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := httptest.NewRecorder()
			New(tc.store, logger, Config{}).ServeHTTP(res, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if body := res.Body.String(); res.Code != tc.status || !strings.Contains(body, tc.body) || strings.Contains(body, dbError.Error()) {
				t.Fatalf("unexpected response: %d %s", res.Code, body)
			}
			if got := res.Header().Get("Cache-Control"); got != "no-store" {
				t.Errorf("cache control = %q", got)
			}
		})
	}
}
