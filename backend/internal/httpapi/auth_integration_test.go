package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/andredeomondes/OpsWatch-AI/backend/internal/auth"
	"github.com/andredeomondes/OpsWatch-AI/backend/internal/database"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const testOrigin = "https://opswatch.example"
const testToken = "a-test-bootstrap-token-of-32-bytes"
const testPassword = "long password for testing"

func authDatabase(t *testing.T) database.Store {
	t.Helper()
	url := os.Getenv("OPSWATCH_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("requires a disposable PostgreSQL database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal("invalid test database configuration")
	}
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	schema := "auth_test_" + strings.ToLower(strings.ReplaceAll(time.Now().UTC().Format("20060102T150405.000000000"), ".", "_"))
	if _, err := pool.Exec(ctx, "CREATE SCHEMA "+pgx.Identifier{schema}.Sanitize()); err != nil {
		t.Fatal(err)
	}
	config.ConnConfig.RuntimeParams["search_path"] = schema
	isolated, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(isolated.Close)
	if err := database.Migrate(ctx, isolated); err != nil {
		t.Fatal(err)
	}
	return database.Store{Pool: isolated}
}

func perform(handler http.Handler, method, path, origin, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, testOrigin+path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	return res
}

func status(t *testing.T, res *httptest.ResponseRecorder, want int) {
	t.Helper()
	if res.Code != want {
		t.Fatalf("expected %d, got %d: %s", want, res.Code, res.Body.String())
	}
}

func TestLocalAuthWithPostgres(t *testing.T) {
	store := authDatabase(t)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	config := Config{Origin: testOrigin, BootstrapToken: testToken}
	handler := New(store, logger, config)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	get := func(path string, cookie *http.Cookie) *httptest.ResponseRecorder {
		return perform(handler, http.MethodGet, path, "", "", cookie)
	}
	post := func(path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
		return perform(handler, http.MethodPost, path, testOrigin, body, cookie)
	}

	if res := get("/api/setup/status", nil); res.Code != 200 || !strings.Contains(res.Body.String(), `"initialized":false`) {
		t.Fatalf("expected new installation: %s", res.Body.String())
	}
	status(t, get("/api/auth/session", nil), 401)
	status(t, get("/api/admin/users", nil), 401)

	body := func(token string) string {
		raw, _ := json.Marshal(credentials{Name: "Admin", Email: " ADMIN@example.test ", Password: testPassword, BootstrapToken: token})
		return string(raw)
	}
	status(t, perform(handler, "POST", "/api/setup/bootstrap", "https://other.example", body(testToken), nil), 403)
	status(t, post("/api/setup/bootstrap", body("incorrect"), nil), 403)
	status(t, perform(New(store, logger, Config{Origin: testOrigin}), "POST", "/api/setup/bootstrap", testOrigin, body(testToken), nil), 403)
	var results = make(chan *httptest.ResponseRecorder, 2)
	for range 2 {
		go func() { results <- post("/api/setup/bootstrap", body(testToken), nil) }()
	}
	first, second := <-results, <-results
	if first.Code != 201 {
		first, second = second, first
	}
	status(t, first, 201)
	status(t, second, 409)
	if res := get("/api/setup/status", nil); res.Code != 200 || !strings.Contains(res.Body.String(), `"initialized":true`) {
		t.Fatalf("expected completed installation: %s", res.Body.String())
	}

	cookies := first.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatal("expected one session cookie")
	}
	cookie := cookies[0]
	if cookie.Name != "__Host-opswatch_session" || !cookie.HttpOnly || !cookie.Secure ||
		cookie.SameSite != http.SameSiteStrictMode || cookie.Path != "/" || cookie.Domain != "" ||
		cookie.MaxAge != int(sessionLifetime.Seconds()) {
		t.Fatal("incorrect session cookie attributes")
	}
	handler = New(store, logger, config)
	status(t, get("/api/auth/session", cookie), 200)
	res := get("/api/admin/users", cookie)
	status(t, res, 200)
	var users []auth.User
	if err := json.Unmarshal(res.Body.Bytes(), &users); err != nil || len(users) != 1 ||
		users[0].Role != auth.Administrator || users[0].Email != "admin@example.test" {
		t.Fatalf("expected exactly one administrator: %v", err)
	}
	status(t, perform(handler, "POST", "/api/auth/logout", "", "", cookie), 403)
	status(t, get("/api/auth/session", cookie), 200)
	status(t, post("/api/auth/logout", "", cookie), 204)
	status(t, get("/api/auth/session", cookie), 401)

	status(t, post("/api/auth/login", `{"email":"admin@example.test","password":"incorrect"}`, nil), 401)
	status(t, post("/api/auth/login", `{"email":"missing@example.test","password":"incorrect"}`, nil), 401)
	loginBody, _ := json.Marshal(credentials{Email: "admin@example.test", Password: testPassword})
	res = post("/api/auth/login", string(loginBody), nil)
	status(t, res, 200)
	renewed := res.Result().Cookies()[0]
	if renewed.Value == cookie.Value {
		t.Fatal("login reused old token")
	}
	status(t, get("/api/auth/session", renewed), 200)

	for _, role := range []auth.Role{auth.Member, auth.Viewer} {
		var userID int64
		if err := store.QueryRow(ctx, "INSERT INTO local_users (name, email, password_hash, role) VALUES ($1,$2,$3,$4) RETURNING id",
			string(role), strings.ToLower(string(role))+"@example.test", auth.HashPassword(testPassword), role).Scan(&userID); err != nil {
			t.Fatal(err)
		}
		token, digest := auth.NewToken()
		if err := store.CreateSession(ctx, userID, digest, time.Now().Add(time.Hour), 0); err != nil {
			t.Fatal(err)
		}
		other := &http.Cookie{Name: cookie.Name, Value: token}
		status(t, get("/api/auth/session", other), 200)
		status(t, get("/api/admin/users", other), 403)
		if _, err := store.Exec(ctx, "UPDATE local_users SET enabled=false WHERE id=$1", userID); err != nil {
			t.Fatal(err)
		}
		status(t, get("/api/auth/session", other), 401)
	}

	if _, err := store.Exec(ctx, "UPDATE local_sessions SET expires_at=now() WHERE token_hash=$1", auth.TokenHash(renewed.Value)); err != nil {
		t.Fatal(err)
	}
	status(t, get("/api/auth/session", renewed), 401)
}

func TestAuthenticationRateLimit(t *testing.T) {
	handler := New(testStore{}, slog.New(slog.NewTextHandler(io.Discard, nil)), Config{Origin: testOrigin})
	for range 8 {
		status(t, perform(handler, "POST", "/api/auth/login", testOrigin, "{}", nil), 400)
	}
	response := perform(handler, "POST", "/api/auth/login", testOrigin, "{}", nil)
	status(t, response, 429)
	if response.Header().Get("Retry-After") == "" {
		t.Fatal("expected Retry-After")
	}
	req := httptest.NewRequest("POST", testOrigin+"/api/auth/login", strings.NewReader("{}"))
	req.RemoteAddr = "192.0.2.42:40001"
	req.Header.Set("Origin", testOrigin)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Forwarded-For", "192.0.2.1")
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	status(t, res, 400)
}
