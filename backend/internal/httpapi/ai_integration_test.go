package httpapi

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/andredeomondes/OpsWatch-AI/backend/internal/ai"
	"github.com/andredeomondes/OpsWatch-AI/backend/internal/investigator"
)

func TestAIReservationAndReportWithPostgres(t *testing.T) {
	store := authDatabase(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	require := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	user, err := store.Bootstrap(ctx, "Admin", "ai@example.test", []byte("hash"), []byte("session"), time.Now().Add(time.Hour))
	require(err)
	var incident int64
	require(store.QueryRow(ctx, `WITH service AS (
	  INSERT INTO services (name,environment) VALUES ('Checkout','prod') RETURNING id
	) INSERT INTO incidents (service_id,group_key,title,description,severity,status)
	  SELECT id,'fixture','Checkout','',1,'Triggered' FROM service RETURNING id`).Scan(&incident))
	id, _, err := store.CreateInvestigation(ctx, incident, user.ID)
	require(err)
	_, err = store.Exec(ctx, "UPDATE investigations SET step=7 WHERE id=$1", id)
	require(err)

	save := func(kind, endpoint string, free bool, price int64) ai.Provider {
		t.Helper()
		p, err := store.SaveAIProvider(ctx, ai.Provider{
			Name: kind, Kind: kind, Endpoint: endpoint, Model: "fixture", Enabled: true, InputPrice: price, OutputPrice: price,
		}, false)
		require(err)
		require(store.VerifyAIProvider(ctx, p, ai.Model{
			ID: p.Model, Structured: true, PriceKnown: true, Free: free, InputPrice: price, OutputPrice: price,
		}))
		p, err = store.AIProvider(ctx, p.ID)
		require(err)
		return p
	}
	local := save(ai.Ollama, "http://localhost:11434", true, 0)
	cloud := save(ai.Compatible, "https://fixture.example", false, 100)
	settings, err := store.AISettings(ctx)
	require(err)
	claim := func(worker string) investigator.Job {
		t.Helper()
		job, err := store.ClaimInvestigation(ctx, worker)
		require(err)
		if job == nil {
			t.Fatal("expected analysis lease")
		}
		return *job
	}
	job := claim("test-1")
	request := ai.Reservation{Provider: cloud, InputTokens: 256, OutputTokens: 256, CostNanos: 51200, Settings: settings, PayloadHash: "fixture"}
	expect := func(want error) {
		t.Helper()
		if _, err := store.ReserveAI(ctx, job, request); !errors.Is(err, want) {
			t.Fatalf("ReserveAI = %v, want %v", err, want)
		}
	}
	expect(ai.ErrPolicy)
	require(store.SaveInvestigationPrivacy(ctx, user.ID, investigator.Privacy{AllowExternal: true}))
	expect(ai.ErrPolicy)
	settings.AllowPaid = true
	require(store.SaveAISettings(ctx, settings))
	request.Settings = settings
	expect(ai.ErrBudget)

	request.Provider, request.Free, request.CostNanos = local, true, 0
	request.InputTokens = settings.MaxTokens
	expect(ai.ErrBudget)
	request.InputTokens = 256
	first, err := store.ReserveAI(ctx, job, request)
	require(err)
	require(store.ChangeInvestigation(ctx, id, user.ID, false))
	if err := store.FinishAI(ctx, job, first, ai.Usage{}, nil, nil, "timeout", nil); !errors.Is(err, investigator.ErrLease) {
		t.Fatalf("cancelled attempt could write: %v", err)
	}
	require(store.ChangeInvestigation(ctx, id, user.ID, true))
	job = claim("test-2")
	request.Provider, request.Free, request.CostNanos, request.Fallback = cloud, false, 51200, true
	expect(ai.ErrPolicy)
	request.Provider, request.Free, request.CostNanos = local, true, 0
	second, err := store.ReserveAI(ctx, job, request)
	require(err)
	inconclusive := true
	report := &ai.Report{Version: 1, Inconclusive: &inconclusive}
	require(store.FinishAI(ctx, job, second, ai.Usage{}, nil, report, "completed", nil))
	if err := store.FinishAI(ctx, job, second, ai.Usage{}, nil, report, "completed", nil); !errors.Is(err, investigator.ErrLease) {
		t.Fatalf("finished attempt could write twice: %v", err)
	}
	attempts, err := store.AIAttempts(ctx, id, 1000)
	require(err)
	if len(attempts) != 2 || attempts[0].Outcome != "completed" || attempts[1].Outcome != "interrupted" {
		t.Fatalf("attempts: %+v", attempts)
	}
	persisted, err := store.AIReport(ctx, id)
	require(err)
	if len(persisted) == 0 {
		t.Fatal("missing report")
	}
	diagnostics, err := store.QueueDiagnostics(ctx)
	require(err)
	if diagnostics.Running != 0 || diagnostics.Queued != 0 || diagnostics.ProviderFailuresHour != 1 {
		t.Fatalf("queue diagnostics: %+v", diagnostics)
	}
}
