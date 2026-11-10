package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/andredeomondes/OpsWatch-AI/backend/internal/auth"
	"github.com/andredeomondes/OpsWatch-AI/backend/internal/incidents"
	"github.com/andredeomondes/OpsWatch-AI/backend/internal/telemetry"
)

const webhookToken = "test-webhook-token-with-32-characters"

func deliver(handler http.Handler, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", alertWebhookPath, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	return res
}

func TestWebhookGuards(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	status(t, deliver(New(testStore{}, logger, Config{}), "", "{}"), 503)
	handler := New(testStore{}, logger, Config{AlertmanagerToken: webhookToken})
	status(t, deliver(handler, "", "{}"), 401)
	status(t, deliver(handler, "incorrect", "{}"), 401)
	status(t, deliver(handler, webhookToken, `{"version":"4","status":"firing","alerts":[]}`), 400)
	status(t, deliver(handler, webhookToken, `{"version":`), 400)
	status(t, deliver(handler, webhookToken, `{"data":"`+strings.Repeat("a", 256<<10)+`"}`), 413)
}

func TestAlertmanagerIncidentLifecycleWithPostgres(t *testing.T) {
	store := authDatabase(t)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	config := Config{Origin: testOrigin, BootstrapToken: testToken, AlertmanagerToken: webhookToken}
	handler := New(store, logger, config)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	service, err := store.SaveService(ctx, telemetry.Service{Name: "Checkout", Environment: "Produção"})
	if err != nil {
		t.Fatal(err)
	}
	encode := func(value any) string {
		raw, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	access := perform(handler, "POST", "/api/setup/bootstrap", testOrigin, encode(credentials{
		Name: "Admin", Email: "admin@example.test", Password: testPassword, BootstrapToken: testToken,
	}), nil)
	status(t, access, 201)
	admin := access.Result().Cookies()[0]
	session := func(role auth.Role) *http.Cookie {
		var userID int64
		if err := store.QueryRow(ctx, "INSERT INTO local_users (name,email,password_hash,role) VALUES ($1,$2,$3,$1) RETURNING id",
			role, strings.ToLower(string(role))+"@example.test", []byte("test")).Scan(&userID); err != nil {
			t.Fatal(err)
		}
		token, digest := auth.NewToken()
		if err := store.CreateSession(ctx, userID, digest, time.Now().Add(time.Hour), 0); err != nil {
			t.Fatal(err)
		}
		return &http.Cookie{Name: admin.Name, Value: token}
	}
	member, viewer := session(auth.Member), session(auth.Viewer)
	write := func(method, path string, body any, who *http.Cookie, want int) *httptest.ResponseRecorder {
		raw := ""
		if body != nil {
			raw = encode(body)
		}
		res := perform(handler, method, path, testOrigin, raw, who)
		status(t, res, want)
		return res
	}
	get := func(path string, who *http.Cookie, want int) *httptest.ResponseRecorder {
		res := perform(handler, "GET", path, "", "", who)
		status(t, res, want)
		return res
	}
	settings := incidents.Settings{ServiceLabel: "app", EnvironmentLabel: "env", GroupBy: []string{"cluster"}, Mappings: []incidents.Mapping{
		{Value: "checkout-api", Environment: "prod", ServiceID: service.ID},
	}}
	write("PUT", "/api/alerts/settings", settings, member, 403)
	write("PUT", "/api/alerts/settings", settings, admin, 204)
	status(t, perform(handler, "PUT", "/api/alerts/settings", "https://wrong.example", encode(settings), admin), 403)
	get("/api/alerts/settings", viewer, 403)
	get("/api/incidents", nil, 401)
	res := write("POST", "/api/alerts/test", nil, admin, 200)
	if !strings.Contains(res.Body.String(), `"applied":1`) {
		t.Fatal(res.Body.String())
	}
	get("/api/alerts", viewer, 200)
	if records, err := store.Incidents(ctx, 1000); err != nil || len(records) != 0 {
		t.Fatal("diagnostic opened incident", records, err)
	}

	now := time.Now().UTC().Add(-time.Hour).Truncate(time.Microsecond)
	alert := func(fp, name, cluster string, start time.Time) incidents.Incoming {
		return incidents.Incoming{Status: "firing", Fingerprint: fp, StartsAt: start, Labels: map[string]string{
			"alertname": name, "app": "checkout-api", "env": "prod", "cluster": cluster, "severity": "critical",
		}, Annotations: map[string]string{"summary": "Falha no checkout"}}
	}
	notification := func(alerts ...incidents.Incoming) string {
		raw, err := json.Marshal(incidents.Notification{Version: "4", Status: "firing", Alerts: alerts})
		if err != nil {
			panic(err)
		}
		return string(raw)
	}
	send := func(a incidents.Incoming, applied, ignored int) {
		t.Helper()
		res := deliver(handler, webhookToken, notification(a))
		status(t, res, 200)
		var result incidents.Result
		if err := json.Unmarshal(res.Body.Bytes(), &result); err != nil || result.Applied != applied || result.Ignored != ignored {
			t.Fatal(res.Body.String(), err)
		}
	}
	a, b := alert("abc", "Failure", "east", now), alert("def", "OtherFailure", "east", now)
	sendBad := b
	sendBad.Labels = nil
	status(t, deliver(handler, webhookToken, notification(a, sendBad)), 400)
	responses := make(chan *httptest.ResponseRecorder, 6)
	for j := range 6 {
		go func() {
			item := a
			if j%2 == 1 {
				item = b
			}
			responses <- deliver(handler, webhookToken, notification(item))
		}()
	}
	applied := 0
	for range 6 {
		result := <-responses
		status(t, result, 200)
		var value incidents.Result
		if err := json.Unmarshal(result.Body.Bytes(), &value); err != nil {
			t.Fatal(err)
		}
		applied += value.Applied
	}
	if applied != 2 {
		t.Fatalf("expected two occurrences, got %d", applied)
	}
	rows, err := store.Incidents(ctx, 1000)
	if err != nil || len(rows) != 1 || rows[0].Active != 2 || rows[0].ServiceID != service.ID || rows[0].Severity != 4 {
		t.Fatal(rows, err)
	}
	id := rows[0].ID
	path := fmt.Sprintf("/api/incidents/%d", id)
	change := func(value string, who *http.Cookie, want int) {
		write("PUT", path+"/status", map[string]string{"status": value}, who, want)
	}
	change(incidents.Investigating, viewer, 403)
	change(incidents.Investigating, member, 204)
	change(incidents.Resolved, admin, 409)
	write("PUT", path+"/assignee", map[string]any{}, admin, 422)
	write("PUT", path+"/assignee", map[string]any{"assigneeId": 1}, member, 204)
	write("POST", path+"/notes", map[string]string{"note": "Verificar o serviço."}, member, 204)
	get(path+"/history", viewer, 200)
	check := func(want string, active int) {
		t.Helper()
		got, err := store.Incident(ctx, id)
		if err != nil || got.Status != want || got.Active != active {
			t.Fatal(got, err)
		}
	}
	resolve := func(a incidents.Incoming) incidents.Incoming {
		a.Status = "resolved"
		a.EndsAt = a.StartsAt.Add(time.Minute)
		return a
	}
	send(resolve(a), 1, 0)
	send(a, 0, 1)
	check(incidents.Investigating, 1)
	send(resolve(b), 1, 0)
	check(incidents.Resolved, 0)
	change(incidents.Closed, admin, 204)
	check(incidents.Closed, 0)
	change(incidents.Investigating, admin, 204)
	change(incidents.Resolved, admin, 204)
	change(incidents.Closed, admin, 204)

	next := alert("abc", "Failure", "east", now.Add(2*time.Minute))
	send(next, 1, 0)
	send(a, 0, 1)
	send(alert("abc", "Failure", "east", now.Add(-time.Minute)), 0, 1)
	change(incidents.Investigating, admin, 409)
	newer := alert("abc", "Failure", "east", now.Add(4*time.Minute))
	send(newer, 1, 0)
	send(resolve(next), 0, 1)
	rows, err = store.Incidents(ctx, 1000)
	if err != nil || len(rows) != 2 || rows[0].Active != 1 || rows[1].Status != incidents.Closed {
		t.Fatal(rows, err)
	}
	unseen := alert("unseen", "Failure", "west", now)
	send(resolve(unseen), 1, 0)
	send(unseen, 0, 1)
	unmatched := alert("unmapped", "Unknown", "north", now)
	unmatched.Labels["app"] = "no-mapping"
	send(unmatched, 1, 0)

	handler = New(store, logger, config)
	if res := get(path+"/history", viewer, 200); !strings.Contains(res.Body.String(), "Verificar o serviço.") || !strings.Contains(res.Body.String(), `"actor":"Member"`) {
		t.Fatal("history or actor not persisted", res.Body.String())
	}
	get("/api/incidents/not-an-id", viewer, 404)
}
