package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/andredeomondes/OpsWatch-AI/backend/internal/auth"
)

func TestAccountSecurityWithPostgres(t *testing.T) {
	store := authDatabase(t)
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	h := New(store, slog.New(slog.NewTextHandler(io.Discard, nil)), Config{Origin: testOrigin, BootstrapToken: testToken})
	makeRequest := func(method, path, body string, cookie *http.Cookie, want int) []byte {
		t.Helper()
		response := perform(h, method, path, testOrigin, body, cookie)
		status(t, response, want)
		return response.Body.Bytes()
	}
	login := func(email, password string, want int) *http.Cookie {
		t.Helper()
		body, _ := json.Marshal(map[string]string{"email": email, "password": password})
		result := perform(h, "POST", "/api/auth/login", testOrigin, string(body), nil)
		status(t, result, want)
		if want == 200 {
			return result.Result().Cookies()[0]
		}
		return nil
	}
	adminResponse := perform(h, "POST", "/api/setup/bootstrap", testOrigin,
		`{"name":"Admin","email":"admin@example.test","password":"initial-admin-password","bootstrapToken":"`+testToken+`"}`, nil)
	status(t, adminResponse, 201)
	admin := adminResponse.Result().Cookies()[0]
	makeRequest("PATCH", "/api/admin/users/1", `{"enabled":false}`, admin, 409)
	makeRequest("POST", "/api/admin/users", `{"name":"Viewer","email":"viewer@example.test","role":"Viewer","password":"initial-viewer-password"}`, admin, 201)
	makeRequest("POST", "/api/admin/users", `{"name":"Other","email":"VIEWER@example.test","role":"Member","password":"duplicate-email-password"}`, admin, 409)
	viewer := login("viewer@example.test", "initial-viewer-password", 200)
	makeRequest("GET", "/api/admin/users", "", viewer, 403)
	status(t, perform(h, "PATCH", "/api/admin/users/2", "https://wrong.example", `{"enabled":false}`, admin), 403)
	var accounts []auth.Account
	if err := json.Unmarshal(makeRequest("GET", "/api/admin/users", "", admin, 200), &accounts); err != nil || len(accounts) != 2 || !accounts[1].Enabled {
		t.Fatalf("invalid account list: %v", err)
	}
	_, _, version, err := store.Credentials(ctx, "viewer@example.test")
	if err != nil {
		t.Fatal(err)
	}
	makeRequest("PATCH", "/api/admin/users/2", `{"role":"Member","revokeSessions":true}`, admin, 200)
	makeRequest("GET", "/api/auth/session", "", viewer, 401)
	if err := store.CreateSession(ctx, 2, auth.TokenHash("late login"), time.Now().Add(time.Hour), version); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Fatalf("stale login accepted: %v", err)
	}
	viewer = login("viewer@example.test", "initial-viewer-password", 200)
	makeRequest("PATCH", "/api/admin/users/2", `{"enabled":false}`, admin, 200)
	makeRequest("GET", "/api/auth/session", "", viewer, 401)
	login("viewer@example.test", "initial-viewer-password", 401)
	makeRequest("PATCH", "/api/admin/users/2", `{"enabled":true,"password":"admin-reset-viewer-password"}`, admin, 200)
	viewer = login("viewer@example.test", "admin-reset-viewer-password", 200)
	makeRequest("POST", "/api/auth/password", `{"currentPassword":"incorrect","newPassword":"self-service-viewer-password"}`, viewer, 403)
	makeRequest("POST", "/api/auth/password", `{"currentPassword":"admin-reset-viewer-password","newPassword":"self-service-viewer-password"}`, viewer, 204)
	makeRequest("GET", "/api/auth/session", "", viewer, 401)

	_, digest := auth.NewToken()
	if err := store.IssueRecovery(ctx, "viewer@example.test", digest); !errors.Is(err, auth.ErrRecovery) {
		t.Fatal(err)
	}
	if err := store.IssueRecovery(ctx, "admin@example.test", digest); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Exec(ctx, "UPDATE admin_recovery_tokens SET expires_at=now()"); err != nil {
		t.Fatal(err)
	}
	if err := store.RecoverAccount(ctx, "admin@example.test", digest, []byte("expired")); !errors.Is(err, auth.ErrRecovery) {
		t.Fatal(err)
	}
	if err := store.IssueRecovery(ctx, "admin@example.test", digest); err != nil {
		t.Fatal(err)
	}
	hash := auth.HashPassword("operator-recovered-password")
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for range 2 {
		wg.Go(func() { results <- store.RecoverAccount(ctx, "admin@example.test", digest, hash) })
	}
	wg.Wait()
	first, second := <-results, <-results
	if !((first == nil && errors.Is(second, auth.ErrRecovery)) || (second == nil && errors.Is(first, auth.ErrRecovery))) {
		t.Fatalf("recovery outcomes %v, %v", first, second)
	}
	makeRequest("GET", "/api/auth/session", "", admin, 401)
	makeRequest("POST", "/api/auth/recover", `{}`, nil, 405)
	admin = login("admin@example.test", "operator-recovered-password", 200)
	makeRequest("PATCH", "/api/admin/users/2", `{"role":"Administrator"}`, admin, 200)
	other := login("viewer@example.test", "self-service-viewer-password", 200)
	outcomes := make(chan int, 2)
	wg.Go(func() {
		outcomes <- perform(h, "PATCH", "/api/admin/users/1", testOrigin, `{"role":"Viewer"}`, admin).Code
	})
	wg.Go(func() {
		outcomes <- perform(h, "PATCH", "/api/admin/users/2", testOrigin, `{"enabled":false}`, other).Code
	})
	wg.Wait()
	a, b := <-outcomes, <-outcomes
	if !((a == 200 && b == 409) || (a == 409 && b == 200)) {
		t.Fatalf("concurrent administrator changes: %d, %d", a, b)
	}
	var restored int
	if err := store.QueryRow(ctx, "SELECT count(*) FROM account_security_events WHERE kind='recovery_completed' AND actor_id IS NULL").Scan(&restored); err != nil || restored != 1 {
		t.Fatalf("recovery audit count %d: %v", restored, err)
	}
}
