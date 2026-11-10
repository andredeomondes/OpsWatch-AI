package investigator

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"time"

	"github.com/andredeomondes/OpsWatch-AI/backend/internal/ai"
)

const AnalysisStep = 7

type AnalysisStore interface {
	AISettings(context.Context) (ai.Settings, error)
	AIProviders(context.Context) ([]ai.Provider, error)
	AIAttempts(context.Context, int64, int64) ([]ai.Attempt, error)
	AIRouteCooldowns(context.Context) (map[int64]time.Time, error)
	InvestigationPrivacy(context.Context) (Privacy, error)
	ReserveAI(context.Context, Job, ai.Reservation) (int64, error)
	ReconcileAI(context.Context, Job) error
	OwnsAI(context.Context, Job) (bool, error)
	FinishAI(context.Context, Job, int64, ai.Usage, *int64, *ai.Report, string, *time.Time) error
	WaitAI(context.Context, Job, string, string, *time.Time) error
}

type Analyzer struct {
	Store  AnalysisStore
	Client *ai.Client
}

type analysisContext struct {
	EvidenceIDs []int64 `json:"evidenceIds"`
	ServiceName string  `json:"serviceName"`
}

type promptEvidence struct {
	ID     int64     `json:"id"`
	Kind   string    `json:"kind"`
	Start  time.Time `json:"start"`
	End    time.Time `json:"end"`
	Sample any       `json:"sample"`
}

func (w Worker) prompt(ctx context.Context, job Job) (string, string, []int64, error) {
	var prepared analysisContext
	if err := w.Store.CheckpointData(ctx, job.ID, 6, &prepared); err != nil {
		return "", "", nil, err
	}
	if len(prepared.EvidenceIDs) == 0 || len(prepared.EvidenceIDs) > MaxAlerts+2 {
		return "", "", nil, ErrInvalid
	}
	if prepared.ServiceName == "" {
		var serviceID int64
		if err := w.Store.CheckpointData(ctx, job.ID, 1, &serviceID); err != nil {
			return "", "", nil, err
		}
		prepared.ServiceName = "Serviço #" + strconv.FormatInt(serviceID, 10)
	}
	items, err := w.Store.InvestigationEvidence(ctx, job.ID)
	if err != nil {
		return "", "", nil, err
	}
	envelope := struct {
		Service  string           `json:"service"`
		Evidence []promptEvidence `json:"evidence"`
	}{Service: Redact(prepared.ServiceName, 120)}
	allowed := []int64{}
	var raw []byte
	for _, item := range items {
		if !slices.Contains(prepared.EvidenceIDs, item.ID) {
			continue
		}
		if !item.Valid() {
			return "", "", nil, ErrInvalid
		}
		var sample any
		if json.Unmarshal(item.Snapshot, &sample) != nil {
			return "", "", nil, ErrInvalid
		}
		if values, ok := sample.([]any); ok {
			count := min(6, len(values))
			if item.Kind == "metric" {
				count = min(12, len(values))
			}
			sample = values[:count]
		}
		envelope.Evidence = append(envelope.Evidence, promptEvidence{ID: item.ID, Kind: item.Kind, Start: item.Start, End: item.End, Sample: redactSample(sample)})
		candidate, err := json.Marshal(envelope)
		if err != nil {
			return "", "", nil, ErrInvalid
		}
		candidateIDs := append(allowed, item.ID)
		if len(candidate)+len(ai.Instructions)+len(ai.ReportSchema(envelope.Service, candidateIDs, true)) > ai.MaxPayload {
			envelope.Evidence = envelope.Evidence[:len(envelope.Evidence)-1]
			continue
		}
		raw = candidate
		allowed = candidateIDs
	}
	if len(allowed) == 0 {
		return "", "", nil, ErrInvalid
	}
	return string(raw), envelope.Service, allowed, nil
}

func redactSample(value any) any {
	switch value := value.(type) {
	case string:
		return Redact(value, 512)
	case []any:
		for i, item := range value {
			value[i] = redactSample(item)
		}
	case map[string]any:
		for key, item := range value {
			value[key] = redactSample(item)
		}
	}
	return value
}

func (w Worker) analyze(ctx context.Context, job Job) error {
	a := w.Analysis
	if a == nil {
		return ErrInvalid
	}
	if err := a.Store.ReconcileAI(ctx, job); err != nil {
		return err
	}
	settings, err := a.Store.AISettings(ctx)
	if err != nil {
		return err
	}
	policy, err := a.Store.InvestigationPrivacy(ctx)
	if err != nil {
		return err
	}
	providers, err := a.Store.AIProviders(ctx)
	if err != nil {
		return err
	}
	attempts, err := a.Store.AIAttempts(ctx, job.ID, math.MaxInt64)
	if err != nil {
		return err
	}
	cooldowns, err := a.Store.AIRouteCooldowns(ctx)
	if err != nil {
		return err
	}
	candidates, next, rateLimited := routes(settings, policy, providers, attempts, cooldowns, time.Now())
	if len(attempts) >= settings.MaxAttempts {
		return a.Store.WaitAI(ctx, job, Waiting, "analysis_budget", nil)
	}
	if len(candidates) == 0 {
		if next != nil {
			status, code := Queued, "provider_cooldown"
			if rateLimited {
				status, code = "Rate Limited", "rate_limited"
			}
			return a.Store.WaitAI(ctx, job, status, code, next)
		}
		return a.Store.WaitAI(ctx, job, Waiting, "no_compatible_model", nil)
	}
	prompt, service, allowed, err := w.prompt(ctx, job)
	if errors.Is(err, ErrInvalid) {
		return a.Store.WaitAI(ctx, job, Failed, "checkpoint_invalid", nil)
	}
	if err != nil {
		return err
	}
	baseInputBudget := len(prompt) + len(ai.Instructions) + 512
	outputBudget := settings.MaxOutputTokens
	digest := sha256.Sum256([]byte(ai.Instructions + "\x00" + prompt))
	reason := "no_compatible_model"
	for _, p := range candidates {
		schema := ai.ReportSchema(service, allowed, p.Kind == ai.Ollama)
		inputBudget := baseInputBudget
		if p.Kind == ai.OpenRouter {
			// The provider may add the schema to its input accounting.
			inputBudget += len(schema)
		}
		cost := int64(inputBudget)*p.InputPrice + int64(outputBudget)*p.OutputPrice
		fallback := len(attempts) > 0 && (attempts[0].ProviderID != p.ID || attempts[0].Model != p.Model)
		id, err := a.Store.ReserveAI(ctx, job, ai.Reservation{Provider: p, InputTokens: inputBudget, OutputTokens: outputBudget,
			CostNanos: cost, Free: p.VerifiedFree, Fallback: fallback, PayloadHash: hex.EncodeToString(digest[:]), Settings: settings})
		switch {
		case err == nil:
			return a.call(ctx, job, id, p, prompt, service, allowed, schema, inputBudget, outputBudget, len(attempts))
		case errors.Is(err, ai.ErrBudget):
			reason = "analysis_budget"
		case errors.Is(err, ai.ErrPolicy):
			reason = "privacy_or_cost_policy"
		case errors.Is(err, ai.ErrDaily):
			now := time.Now().UTC()
			tomorrow := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, time.UTC)
			return a.Store.WaitAI(ctx, job, "Rate Limited", "daily_limit", &tomorrow)
		case errors.Is(err, ai.ErrChanged):
			soon := time.Now().Add(2 * time.Second)
			return a.Store.WaitAI(ctx, job, Queued, "configuration_changed", &soon)
		default:
			return err
		}
	}
	return a.Store.WaitAI(ctx, job, Waiting, reason, nil)
}

func routes(settings ai.Settings, policy Privacy, providers []ai.Provider, attempts []ai.Attempt, cooldowns map[int64]time.Time, now time.Time) ([]ai.Provider, *time.Time, bool) {
	fresh, retries := []ai.Provider{}, []ai.Provider{}
	var next *time.Time
	limited := false
	for _, p := range providers {
		if !p.Enabled || p.VerifiedAt == nil || p.Model == "" || (p.External() && (policy.LocalOnly || !policy.AllowExternal)) ||
			(!p.VerifiedFree && (!settings.AllowPaid || (len(attempts) > 0 && !settings.AllowPaidFallback))) ||
			(settings.Strategy == "free_first" && !p.VerifiedFree) ||
			(settings.Strategy == "manual" && (settings.ManualProviderID == nil || p.ID != *settings.ManualProviderID)) {
			continue
		}
		var prior *ai.Attempt
		for _, attempt := range attempts {
			if attempt.ProviderID == p.ID && attempt.ProviderVersion == p.Version && attempt.Model == p.Model {
				prior = &attempt
				break
			}
		}
		if prior != nil && !retryableOutcome(prior.Outcome) {
			continue
		}
		until := cooldowns[p.ID]
		if until.After(now) {
			if next == nil || until.Before(*next) {
				next = &until
			}
			if prior == nil || prior.Outcome == "rate_limited" {
				limited = true
			}
			continue
		}
		if prior == nil {
			fresh = append(fresh, p)
		} else {
			retries = append(retries, p)
		}
	}
	ranked := append(fresh, retries...)
	if settings.Strategy == "local_first" {
		slices.SortStableFunc(ranked, func(a, b ai.Provider) int {
			if a.External() == b.External() {
				return 0
			}
			if a.External() {
				return 1
			}
			return -1
		})
	}
	return ranked, next, limited
}

func retryableOutcome(code string) bool {
	switch code {
	case "rate_limited", "timeout", "network", "upstream_unavailable", "interrupted":
		return true
	}
	return false
}

func (a Analyzer) call(ctx context.Context, job Job, id int64, p ai.Provider, prompt, service string, allowed []int64, schema json.RawMessage, input, output, previous int) error {
	req, cancel := context.WithTimeout(ctx, 45*time.Second)
	monitorDone := make(chan struct{})
	go func() {
		defer close(monitorDone)
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-req.Done():
				return
			case <-ticker.C:
				check, stop := context.WithTimeout(req, time.Second)
				owned, err := a.Store.OwnsAI(check, job)
				stop()
				if err != nil || !owned {
					cancel()
					return
				}
			}
		}
	}()
	raw, usage, err := a.generate(req, p, prompt, schema, output)
	cancel()
	<-monitorDone
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if !ai.ValidModel(usage.ActualModel) {
		usage.ActualModel = ""
	}
	usage.InputTokens = validTokens(usage.InputTokens)
	usage.OutputTokens = validTokens(usage.OutputTokens)
	var estimate *int64
	if usage.InputTokens != nil && usage.OutputTokens != nil {
		value := int64(*usage.InputTokens)*p.InputPrice + int64(*usage.OutputTokens)*p.OutputPrice
		estimate = &value
		if *usage.InputTokens > input || *usage.OutputTokens > output {
			err = ai.Failure{Code: "billing_limit_reported"}
		}
	}
	var report *ai.Report
	if err == nil {
		parsed, parseErr := ai.ValidateReport(raw, service, allowed, Redact)
		err = parseErr
		if err == nil {
			report = &parsed
		}
	}
	outcome := "completed"
	var cooldown *time.Time
	if err != nil {
		var failure ai.Failure
		if !errors.As(err, &failure) {
			failure = ai.Failure{Code: "network", Retry: true}
		}
		outcome = failure.Code
		if failure.Retry {
			base := time.Duration(2<<uint(min(previous, 5))) * time.Second
			delay := max(failure.RetryAfter, base+time.Duration(rand.Int64N(int64(base/2))))
			until := time.Now().Add(delay)
			cooldown = &until
		}
	}
	return a.Store.FinishAI(ctx, job, id, usage, estimate, report, outcome, cooldown)
}

func (a Analyzer) generate(ctx context.Context, p ai.Provider, prompt string, schema json.RawMessage, output int) (string, ai.Usage, error) {
	useSchema := p.Kind == ai.Ollama
	if p.Kind == ai.OpenRouter {
		check, cancel := context.WithTimeout(ctx, 5*time.Second)
		_, model, err := a.Client.Verify(check, p)
		cancel()
		if err != nil {
			return "", ai.Usage{}, err
		}
		if model.Free != p.VerifiedFree || model.InputPrice != p.InputPrice || model.OutputPrice != p.OutputPrice {
			return "", ai.Usage{}, ai.Failure{Code: "provider_verification_required"}
		}
		useSchema = model.NativeSchema
	}
	if p.External() {
		policy, err := a.Store.InvestigationPrivacy(ctx)
		if err != nil {
			return "", ai.Usage{}, err
		}
		if policy.LocalOnly || !policy.AllowExternal {
			return "", ai.Usage{}, ai.Failure{Code: "privacy_or_cost_policy"}
		}
	}
	if !useSchema {
		schema = nil
	}
	return a.Client.Generate(ctx, p, ai.Instructions, prompt, output, schema)
}

func validTokens(value *int) *int {
	if value == nil || *value < 0 || *value > 2_000_000 {
		return nil
	}
	return value
}
