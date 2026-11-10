package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/andredeomondes/OpsWatch-AI/backend/internal/auth"
	"github.com/andredeomondes/OpsWatch-AI/backend/internal/incidents"
	"github.com/andredeomondes/OpsWatch-AI/backend/internal/investigator"
	"github.com/andredeomondes/OpsWatch-AI/backend/internal/telemetry"
)

func TestInvestigationDurabilityWithPostgres(t *testing.T) {
	store := authDatabase(t)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := New(store, logger, Config{Origin: testOrigin, BootstrapToken: testToken, AlertmanagerToken: webhookToken})
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	encoded := func(value any) string {
		b, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	adminResponse := perform(handler, "POST", "/api/setup/bootstrap", testOrigin, encoded(credentials{
		Name: "Admin", Email: "admin@example.test", Password: testPassword, BootstrapToken: testToken,
	}), nil)
	status(t, adminResponse, 201)
	admin := adminResponse.Result().Cookies()[0]
	var viewerID int64
	if err := store.QueryRow(ctx, "INSERT INTO local_users (name,email,password_hash,role) VALUES ('Viewer','viewer@example.test',$1,'Viewer') RETURNING id", []byte("fixture")).Scan(&viewerID); err != nil {
		t.Fatal(err)
	}
	token, digest := auth.NewToken()
	if err := store.CreateSession(ctx, viewerID, digest, time.Now().Add(time.Hour), 0); err != nil {
		t.Fatal(err)
	}
	viewer := &http.Cookie{Name: admin.Name, Value: token}

	var metricCalls, logCalls atomic.Int32
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var data any
		switch r.URL.Path {
		case "/api/v1/query_range":
			if metricCalls.Add(1) == 1 {
				w.WriteHeader(503)
				return
			}
			start, _ := strconv.ParseInt(r.URL.Query().Get("start"), 10, 64)
			points := make([][]any, 120)
			for i := range points {
				points[i] = []any{start + int64(i), "2.5"}
			}
			data = map[string]any{"resultType": "matrix", "result": []any{map[string]any{"values": points}}}
		case "/loki/api/v1/query_range":
			if logCalls.Add(1) == 1 {
				w.WriteHeader(503)
				return
			}
			end, _ := strconv.ParseInt(r.URL.Query().Get("end"), 10, 64)
			values := make([][]string, 30)
			for i := range values {
				values[i] = []string{strconv.FormatInt(end-int64(i+1)*int64(time.Second), 10), "Checkout timeout password=do-not-store Authorization: Bearer redaction-fixture"}
			}
			data = map[string]any{"resultType": "streams", "result": []any{map[string]any{"values": values}}}
		default:
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "success", "data": data})
	}))
	defer provider.Close()
	client, err := telemetry.NewClient(fmt.Sprintf(`{%q:{}}`, provider.URL))
	if err != nil {
		t.Fatal(err)
	}

	bindings := []telemetry.Binding{}
	for _, kind := range []string{telemetry.Prometheus, telemetry.Loki} {
		source, err := store.SaveSource(ctx, telemetry.Source{Name: kind, Kind: kind, Endpoint: provider.URL, Enabled: true, TimeoutSeconds: 2})
		if err != nil {
			t.Fatal(err)
		}
		binding := telemetry.Binding{SourceID: source.ID, Kind: kind, LabelName: "job", LabelValue: "checkout"}
		if kind == telemetry.Prometheus {
			binding.MetricName = "up"
		}
		bindings = append(bindings, binding)
	}
	if _, err := store.SaveService(ctx, telemetry.Service{Name: "Checkout", Environment: "prod", Bindings: bindings}); err != nil {
		t.Fatal(err)
	}
	send := func(name string) {
		notification := incidents.Notification{Version: "4", Status: "firing", Alerts: []incidents.Incoming{{
			Status: "firing", Fingerprint: name, StartsAt: time.Now().Add(-time.Minute),
			Labels:      map[string]string{"alertname": name, "service": "Checkout", "environment": "prod"},
			Annotations: map[string]string{"summary": "token=alert-fixture-secret"},
		}}}
		status(t, deliver(handler, webhookToken, encoded(notification)), 200)
	}
	send("CheckoutFailure")
	records, err := store.Incidents(ctx, 1000)
	if err != nil || len(records) != 1 {
		t.Fatal(records, err)
	}
	incidentID := records[0].ID
	body := encoded(map[string]int64{"incidentId": incidentID})
	status(t, perform(handler, "POST", "/api/investigations", testOrigin, body, viewer), 403)
	status(t, perform(handler, "GET", "/api/investigations", "", "", nil), 401)
	status(t, perform(handler, "GET", "/api/investigations/privacy", "", "", viewer), 403)

	responses := make(chan *httptest.ResponseRecorder, 5)
	for range 5 {
		go func() { responses <- perform(handler, "POST", "/api/investigations", testOrigin, body, admin) }()
	}
	var id int64
	created := 0
	for range 5 {
		response := <-responses
		if response.Code == 201 {
			created++
		} else {
			status(t, response, 200)
		}
		var result struct{ ID int64 }
		if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil || result.ID < 1 || (id != 0 && result.ID != id) {
			t.Fatal(result, err)
		}
		id = result.ID
	}
	if created != 1 {
		t.Fatal("expected one durable investigation")
	}
	abandoned, err := store.ClaimInvestigation(ctx, "dead-worker")
	if err != nil || abandoned == nil {
		t.Fatal(abandoned, err)
	}
	if _, err := store.Exec(ctx, "UPDATE investigations SET lease_until=now()-interval '1 second' WHERE id=$1", id); err != nil {
		t.Fatal(err)
	}
	if err := store.AdvanceInvestigation(ctx, *abandoned, investigator.Output{Summary: "Stale commit"}); !errors.Is(err, investigator.ErrLease) {
		t.Fatal(err)
	}

	workerCtx, stop := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		investigator.Worker{Store: store, Client: client, Logger: logger}.Run(workerCtx, "new-process")
	}()
	defer func() { stop(); <-done }()
	for {
		current, err := store.Investigation(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if current.Status == investigator.Waiting {
			break
		}
		if current.Status == investigator.Failed {
			t.Fatal(current)
		}
		select {
		case <-ctx.Done():
			t.Fatal("worker did not finish", current)
		case <-time.After(150 * time.Millisecond):
		}
	}
	stop()
	<-done
	if metricCalls.Load() != 2 || logCalls.Load() != 2 {
		t.Fatal("unexpected calls", metricCalls.Load(), logCalls.Load())
	}
	checkpoints, err := store.InvestigationProgress(ctx, id)
	if err != nil || len(checkpoints) != 7 {
		t.Fatal(checkpoints, err)
	}
	evidence, err := store.InvestigationEvidence(ctx, id)
	if err != nil || len(evidence) != 3 {
		t.Fatal(evidence, err)
	}
	for _, item := range evidence {
		if !item.Valid() || strings.Contains(string(item.Snapshot), "do-not-store") || strings.Contains(string(item.Snapshot), "alert-fixture-secret") ||
			strings.Contains(string(item.Snapshot), "redaction-fixture") {
			t.Fatal("invalid evidence", item.Kind)
		}
		if item.Kind == "alert" {
			var protected bool
			if err := store.QueryRow(ctx, "SELECT retention_protected FROM alert_occurrences WHERE id=$1", *item.AlertID).Scan(&protected); err != nil || !protected {
				t.Fatal("alert is not protected", err)
			}
		} else {
			var entries []json.RawMessage
			expected := investigator.MaxPoints
			if item.Kind == "log" {
				expected = investigator.MaxLogs
			}
			if json.Unmarshal(item.Snapshot, &entries) != nil || len(entries) != expected {
				t.Fatal(item.Kind, len(entries))
			}
		}
	}
	events, err := store.InvestigationEvents(ctx, id, 1000)
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]int{}
	for _, event := range events {
		kinds[event.Kind]++
	}
	if kinds["retry"] != 2 || kinds["recovered"] != 1 {
		t.Fatal(kinds)
	}
	decisions, err := store.InvestigationPrivacyEvents(ctx, 1000)
	if err != nil || len(decisions) != 1 || decisions[0].Decision != "blocked_local_only" {
		t.Fatal(decisions, err)
	}
	status(t, perform(handler, "PUT", "/api/investigations/privacy", testOrigin, `{"localOnly":true,"allowExternal":true}`, admin), 422)
	status(t, perform(handler, "PUT", "/api/investigations/privacy", testOrigin, `{"localOnly":false,"allowExternal":true}`, admin), 200)
	path := fmt.Sprintf("/api/investigations/%d", id)
	status(t, perform(handler, "GET", path+"/evidence", "", "", viewer), 200)
	status(t, perform(handler, "POST", path+"/resume", testOrigin, "", admin), 409)

	send("AnotherFailure")
	records, err = store.Incidents(ctx, 1000)
	if err != nil || len(records) != 2 {
		t.Fatal(records, err)
	}
	id2, created2, err := store.CreateInvestigation(ctx, records[0].ID, 1)
	if err != nil || !created2 {
		t.Fatal(id2, err)
	}
	running, err := store.ClaimInvestigation(ctx, "worker-two")
	if err != nil || running == nil || running.ID != id2 {
		t.Fatal(running, err)
	}
	path = fmt.Sprintf("/api/investigations/%d", id2)
	status(t, perform(handler, "POST", path+"/cancel", testOrigin, "", viewer), 403)
	status(t, perform(handler, "POST", path+"/cancel", testOrigin, "", admin), 204)
	if err := store.AdvanceInvestigation(ctx, *running, investigator.Output{Summary: "Late after cancellation"}); !errors.Is(err, investigator.ErrLease) {
		t.Fatal(err)
	}
	status(t, perform(handler, "POST", path+"/resume", testOrigin, "", admin), 204)
	resumed, err := store.ClaimInvestigation(ctx, "worker-three")
	if err != nil || resumed == nil || resumed.Step != 0 || resumed.Version <= running.Version {
		t.Fatal(resumed, err)
	}
}
