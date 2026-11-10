package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/andredeomondes/OpsWatch-AI/backend/internal/auth"
	"github.com/andredeomondes/OpsWatch-AI/backend/internal/incidents"
	"github.com/andredeomondes/OpsWatch-AI/backend/internal/operations"
	"github.com/andredeomondes/OpsWatch-AI/backend/internal/telemetry"
)

func TestOperationsWithPostgres(t *testing.T) {
	store := authDatabase(t)
	handler := New(store, slog.New(slog.NewTextHandler(io.Discard, nil)), Config{
		Origin: testOrigin, BootstrapToken: testToken, AlertmanagerToken: webhookToken,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	encode := func(v any) string {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	raw := encode(credentials{Name: "Admin", Email: "admin@example.test", Password: testPassword, BootstrapToken: testToken})
	res := perform(handler, "POST", "/api/setup/bootstrap", testOrigin, raw, nil)
	status(t, res, 201)
	admin := res.Result().Cookies()[0]
	var viewerID int64
	if err := store.QueryRow(ctx, `INSERT INTO local_users (name,email,password_hash,role)
 VALUES ('Viewer','viewer@example.test',$1,'Viewer') RETURNING id`, []byte("fixture")).Scan(&viewerID); err != nil {
		t.Fatal(err)
	}
	token, digest := auth.NewToken()
	if err := store.CreateSession(ctx, viewerID, digest, time.Now().Add(time.Hour), 0); err != nil {
		t.Fatal(err)
	}
	viewer := &http.Cookie{Name: admin.Name, Value: token}
	get := func(path string, user *http.Cookie, want int) *httptest.ResponseRecorder {
		res := perform(handler, "GET", path, "", "", user)
		status(t, res, want)
		return res
	}
	put := func(path, body string, user *http.Cookie, want int) *httptest.ResponseRecorder {
		res := perform(handler, "PUT", path, testOrigin, body, user)
		status(t, res, want)
		return res
	}

	now := time.Now().UTC().Truncate(time.Microsecond)
	old := now.AddDate(0, 0, -40)
	fixture := func(fp string) incidents.Incoming {
		return incidents.Incoming{Status: "firing", Fingerprint: fp, StartsAt: old,
			Labels:      map[string]string{"alertname": "CheckoutFailure", "severity": "critical"},
			Annotations: map[string]string{"summary": "Original evidence"},
		}
	}
	send := func(a incidents.Incoming) incidents.Result {
		payload := encode(incidents.Notification{Version: "4", Status: a.Status, Alerts: []incidents.Incoming{a}})
		response := deliver(handler, webhookToken, payload)
		status(t, response, 200)
		var result incidents.Result
		if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	a, b := fixture("pending-a"), fixture("pending-b")
	aid, bid := send(a).FirstAlertID, send(b).FirstAlertID
	status(t, deliver(handler, "invalid", "{}"), 401)
	for range 2 {
		status(t, deliver(handler, webhookToken, "{}"), 400)
	}
	get("/api/alerts/diagnostics", viewer, 403)
	var diagnostic operations.Diagnostics
	if err := json.Unmarshal(get("/api/alerts/diagnostics", admin, 200).Body.Bytes(), &diagnostic); err != nil {
		t.Fatal(err)
	}
	if diagnostic.Received != 2 || diagnostic.Applied != 2 || diagnostic.Unlinked != 2 || len(diagnostic.Errors) != 1 || diagnostic.Errors[0].Count != 2 {
		t.Fatalf("unexpected diagnostics: %+v", diagnostic)
	}
	service, err := store.SaveService(ctx, telemetry.Service{Name: "Checkout", Environment: "Produção"})
	if err != nil {
		t.Fatal(err)
	}
	path := func(id int64) string { return fmt.Sprintf("/api/alerts/%d/association", id) }
	choice := encode(map[string]int64{"serviceId": service.ID})
	put(path(aid), choice, viewer, 403)
	put(path(aid), `{"serviceId":null}`, admin, 200)
	original, err := store.Alert(ctx, aid)
	if err != nil || original.AssociationReason != "missing_service_label" || original.ServiceID != nil {
		t.Fatal(original, err)
	}
	replies := make(chan *httptest.ResponseRecorder, 4)
	for _, id := range []int64{aid, bid, aid, bid} {
		go func() { replies <- perform(handler, "PUT", path(id), testOrigin, choice, admin) }()
	}
	for range 4 {
		status(t, <-replies, 200)
	}
	list, err := store.Incidents(ctx, 1000)
	if err != nil || len(list) != 1 || list[0].Active != 2 {
		t.Fatal(list, err)
	}
	id := list[0].ID
	for _, alertID := range []int64{aid, bid} {
		linked, err := store.Alert(ctx, alertID)
		if err != nil || linked.Link == nil || linked.Link.Actor != "Admin" || linked.IncidentID == nil || *linked.IncidentID != id ||
			linked.Annotations["summary"] != "Original evidence" || !linked.StartsAt.Equal(old) {
			t.Fatal(linked, err)
		}
	}
	alerts, err := store.Alerts(ctx, 1000, 0, true)
	if err != nil || len(alerts) != 0 {
		t.Fatal(alerts, err)
	}
	a.Status = "resolved"
	a.EndsAt = old.Add(time.Hour)
	send(a)
	put(fmt.Sprintf("/api/incidents/%d/assignee", id), `{"assigneeId":1}`, admin, 204)
	put(fmt.Sprintf("/api/incidents/%d/status", id), `{"status":"Investigating"}`, admin, 204)

	feed, err := store.Notifications(ctx, 1, 1000)
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]int{}
	var private, shared int64
	for _, n := range feed {
		kinds[n.Kind]++
		if n.Kind == "incident_assigned" {
			private = n.ID
		}
		if n.Kind == "incident_opened" {
			shared = n.ID
		}
	}
	if private == 0 || shared == 0 || kinds["integration_failed"] != 1 || kinds["incident_status"] != 1 {
		t.Fatalf("unexpected feed: %+v", feed)
	}
	read := func(id int64) string { return fmt.Sprintf("/api/notifications/%d/read", id) }
	put(read(private), "", viewer, 404)
	put(read(shared), "", viewer, 204)
	put(read(shared), "", viewer, 204)
	viewerFeed, err := store.Notifications(ctx, viewerID, 1000)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range viewerFeed {
		if n.ID == private || (n.ID == shared && !n.Read) {
			t.Fatal("private notification or read state invalid", n)
		}
	}
	var sharedRead bool
	if err := store.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM notification_reads WHERE notification_id=$1 AND user_id=1)", shared).Scan(&sharedRead); err != nil || sharedRead {
		t.Fatal("read leaked to another user", err)
	}

	// Age only isolated fixtures and exercise the job with a deterministic clock.
	_, err = store.Exec(ctx, `INSERT INTO alert_occurrences (fingerprint,starts_at,ends_at,status,name,labels,annotations,severity,received_at)
 SELECT 'old-'||n,$1,$1,'resolved','Old','{}','{}',0,$1 FROM generate_series(1,251) n`, old)
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.Exec(ctx, `INSERT INTO alert_occurrences (fingerprint,starts_at,ends_at,status,name,labels,annotations,severity,received_at,retention_protected)
 VALUES ('evidence',$1,$1,'resolved','Evidence','{}','{}',0,$1,true),
 ('old-firing',$1,NULL,'firing','Active','{}','{}',0,$1,false)`, old)
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.Exec(ctx, "UPDATE alert_occurrences SET received_at=$1 WHERE id=$2 OR id=$3", old, aid, bid)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.Exec(ctx, "INSERT INTO webhook_deliveries (code,created_at) VALUES ('accepted',$1)", old); err != nil {
		t.Fatal(err)
	}
	if _, err = store.Exec(ctx, "INSERT INTO internal_notifications (kind,message,created_at) VALUES ('fixture','Old',$1)", old); err != nil {
		t.Fatal(err)
	}
	if _, ran, err := store.RunRetention(ctx, now); err != nil || ran {
		t.Fatal("disabled job ran", err)
	}
	policy := `{"enabled":true,"alertDays":7,"deliveryDays":7,"notificationDays":7}`
	put("/api/settings/retention", policy, viewer, 403)
	put("/api/settings/retention", `{"enabled":true,"alertDays":1,"deliveryDays":7,"notificationDays":7}`, admin, 422)
	put("/api/settings/retention", policy, admin, 200)

	type jobResult struct {
		result operations.Cleanup
		ran    bool
		err    error
	}
	jobs := make(chan jobResult, 2)
	for range 2 {
		go func() { r, ran, err := store.RunRetention(ctx, now); jobs <- jobResult{r, ran, err} }()
	}
	total := 0
	for range 2 {
		job := <-jobs
		if job.err != nil {
			t.Fatal(job.err)
		}
		if job.ran {
			total++
			if job.result != (operations.Cleanup{Alerts: 250, Deliveries: 1, Notifications: 1}) {
				t.Fatal(job.result)
			}
		}
	}
	if total != 1 {
		t.Fatal("retention ran more than once")
	}
	second, ran, err := store.RunRetention(ctx, now.Add(time.Hour))
	if err != nil || !ran || second.Alerts != 1 {
		t.Fatal(second, ran, err)
	}
	var kept int
	if err := store.QueryRow(ctx, "SELECT count(*) FROM alert_occurrences WHERE id IN ($1,$2) OR fingerprint IN ('evidence','old-firing')", aid, bid).Scan(&kept); err != nil || kept != 4 {
		t.Fatal("linked, protected or active alerts were removed", kept, err)
	}
	late := fixture("old-1")
	late.Labels["service"] = "Checkout"
	if replay := send(late); replay.Ignored != 1 || replay.Applied != 0 {
		t.Fatal("pruned occurrence resurrected", replay)
	}
	audit, err := store.RetentionAudit(ctx, 1000)
	if err != nil || len(audit) != 3 || audit[2].Actor != "Admin" {
		t.Fatal(audit, err)
	}
}
