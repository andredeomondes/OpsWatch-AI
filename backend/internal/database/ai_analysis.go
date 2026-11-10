package database

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/andredeomondes/OpsWatch-AI/backend/internal/ai"
	"github.com/andredeomondes/OpsWatch-AI/backend/internal/investigator"
	"github.com/jackc/pgx/v5"
)

const attemptFields = `id,provider_id,provider_version,provider_name,kind,model,actual_model,external,fallback,
 reserved_tokens,reserved_nanos,input_tokens,output_tokens,estimated_nanos,outcome,cooldown_until,created_at`

func (s Store) AIAttempts(ctx context.Context, id, before int64) ([]ai.Attempt, error) {
	rows, err := s.Query(ctx, "SELECT "+attemptFields+` FROM ai_attempts
  WHERE id<$2 AND ($1=0 OR investigation_id=$1) ORDER BY id DESC LIMIT 51`, id, before)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[ai.Attempt])
}

func (s Store) AIRouteCooldowns(ctx context.Context) (map[int64]time.Time, error) {
	rows, err := s.Query(ctx, `SELECT a.provider_id,max(a.cooldown_until) FROM ai_attempts a
  JOIN ai_providers p ON p.id=a.provider_id AND p.version=a.provider_version
  WHERE a.cooldown_until>now() GROUP BY a.provider_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := map[int64]time.Time{}
	for rows.Next() {
		var id int64
		var until time.Time
		if err := rows.Scan(&id, &until); err != nil {
			return nil, err
		}
		result[id] = until
	}
	return result, rows.Err()
}

func (s Store) AIReport(ctx context.Context, id int64) (json.RawMessage, error) {
	var raw json.RawMessage
	err := s.QueryRow(ctx, "SELECT result FROM investigation_reports WHERE investigation_id=$1", id).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return raw, err
}

func fenceAI(ctx context.Context, tx pgx.Tx, job investigator.Job) error {
	var id int64
	err := tx.QueryRow(ctx, "SELECT id FROM investigations"+ownedJob+" AND step=7 FOR UPDATE", job.ID, job.Version, job.Worker).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return investigator.ErrLease
	}
	return err
}

func (s Store) OwnsAI(ctx context.Context, job investigator.Job) (bool, error) {
	var own bool
	err := s.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM investigations"+ownedJob+" AND step=7)", job.ID, job.Version, job.Worker).Scan(&own)
	return own, err
}

func (s Store) ReconcileAI(ctx context.Context, job investigator.Job) error {
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if err := fenceAI(ctx, tx, job); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE ai_attempts SET outcome='interrupted',finished_at=now(),cooldown_until=now()+interval '3 seconds'
   WHERE investigation_id=$1 AND outcome='reserved' AND lease_version<>$2`, job.ID, job.Version)
		return err
	})
}

func sameSettings(a, b ai.Settings) bool {
	if (a.ManualProviderID == nil) != (b.ManualProviderID == nil) {
		return false
	}
	if a.ManualProviderID != nil && *a.ManualProviderID != *b.ManualProviderID {
		return false
	}
	a.ManualProviderID, b.ManualProviderID = nil, nil
	return a == b
}

func (s Store) ReserveAI(ctx context.Context, job investigator.Job, request ai.Reservation) (int64, error) {
	var id int64
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(291396807)"); err != nil {
			return err
		}
		if err := fenceAI(ctx, tx, job); err != nil {
			return err
		}
		settings, err := readAISettings(ctx, tx, " FOR SHARE")
		if err != nil {
			return err
		}
		if !sameSettings(settings, request.Settings) {
			return ai.ErrChanged
		}
		policy, err := readPrivacy(ctx, tx)
		if err != nil {
			return err
		}
		if request.Provider.External() && (policy.LocalOnly || !policy.AllowExternal) {
			return ai.ErrPolicy
		}
		p, err := getAIProvider(ctx, tx, request.Provider.ID, " FOR SHARE")
		if err != nil {
			return err
		}
		if !p.Enabled || p.VerifiedAt == nil || p.Version != request.Provider.Version || p.Model != request.Provider.Model ||
			p.VerifiedFree != request.Free || p.InputPrice != request.Provider.InputPrice || p.OutputPrice != request.Provider.OutputPrice {
			return ai.ErrChanged
		}
		if settings.Strategy == "manual" && (settings.ManualProviderID == nil || *settings.ManualProviderID != p.ID) {
			return ai.ErrChanged
		}
		if settings.Strategy == "free_first" && !request.Free {
			return ai.ErrPolicy
		}
		var count int
		var tokens, spend int64
		if err := tx.QueryRow(ctx, `SELECT count(*),COALESCE(sum(GREATEST(reserved_tokens,COALESCE(input_tokens,0)+COALESCE(output_tokens,0))),0),
   COALESCE(sum(GREATEST(reserved_nanos,COALESCE(estimated_nanos,0))),0)
   FROM ai_attempts WHERE investigation_id=$1`, job.ID).Scan(&count, &tokens, &spend); err != nil {
			return err
		}
		if !request.Free && (!settings.AllowPaid || (count > 0 && !settings.AllowPaidFallback)) {
			return ai.ErrPolicy
		}
		if count >= settings.MaxAttempts || tokens+int64(request.InputTokens+request.OutputTokens) > int64(settings.MaxTokens) ||
			spend+request.CostNanos > settings.MaxSpendMicros*1000 {
			return ai.ErrBudget
		}
		var daily int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM ai_attempts WHERE created_at>=date_trunc('day',now(),'UTC')`).Scan(&daily); err != nil {
			return err
		}
		if daily >= settings.DailyRequests {
			return ai.ErrDaily
		}
		var cooldown bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM ai_attempts WHERE provider_id=$1 AND provider_version=$2
   AND model=$3 AND cooldown_until>now())`, p.ID, p.Version, p.Model).Scan(&cooldown); err != nil {
			return err
		}
		if cooldown {
			return ai.ErrChanged
		}
		if err := tx.QueryRow(ctx, `INSERT INTO ai_attempts
   (investigation_id,provider_id,provider_version,provider_name,kind,model,lease_version,payload_hash,external,fallback,reserved_tokens,reserved_nanos)
   VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) RETURNING id`, job.ID, p.ID, p.Version, p.Name, p.Kind, p.Model,
			job.Version, request.PayloadHash, p.External(), request.Fallback, request.InputTokens+request.OutputTokens, request.CostNanos).Scan(&id); err != nil {
			return err
		}
		if p.External() {
			if _, err := tx.Exec(ctx, `INSERT INTO investigation_privacy_audit (investigation_id,decision,local_only,allow_external)
    VALUES ($1,'external_attempt_authorized',$2,$3)`, job.ID, policy.LocalOnly, policy.AllowExternal); err != nil {
				return err
			}
		}
		return investigationEvent(ctx, tx, job.ID, nil, job.Step, "ai_attempt", "")
	})
	return id, err
}

func (s Store) FinishAI(ctx context.Context, job investigator.Job, attemptID int64, usage ai.Usage,
	estimated *int64, report *ai.Report, outcome string, cooldown *time.Time) error {
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if err := fenceAI(ctx, tx, job); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `UPDATE ai_attempts SET outcome=$4,actual_model=$5,input_tokens=$6,output_tokens=$7,
   estimated_nanos=$8,cooldown_until=$9,finished_at=now()
   WHERE id=$1 AND investigation_id=$2 AND lease_version=$3 AND outcome='reserved'`,
			attemptID, job.ID, job.Version, outcome, usage.ActualModel, usage.InputTokens, usage.OutputTokens, estimated, cooldown)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return investigator.ErrLease
		}
		if report == nil {
			status := investigator.Queued
			if outcome == "safety_refusal" || outcome == "billing_limit_reported" {
				status = investigator.Failed
			}
			return setAIState(ctx, tx, job, status, outcome, nil)
		}
		raw, err := json.Marshal(report)
		if err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, "INSERT INTO investigation_reports (investigation_id,attempt_id,result) VALUES ($1,$2,$3)", job.ID, attemptID, raw); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `INSERT INTO investigation_checkpoints (investigation_id,step,output)
   VALUES ($1,7,'{"summary":"Relatório estruturado validado e persistido."}')`, job.ID); err != nil {
			return err
		}
		status := "Completed"
		if *report.Inconclusive {
			status = investigator.Inconclusive
		}
		return setAIState(ctx, tx, job, status, "", nil)
	})
}

func (s Store) WaitAI(ctx context.Context, job investigator.Job, status, reason string, next *time.Time) error {
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if err := fenceAI(ctx, tx, job); err != nil {
			return err
		}
		return setAIState(ctx, tx, job, status, reason, next)
	})
}

func setAIState(ctx context.Context, tx pgx.Tx, job investigator.Job, status, code string, next *time.Time) error {
	step := job.Step
	if status == "Completed" || status == investigator.Inconclusive {
		step++
	}
	_, err := tx.Exec(ctx, `UPDATE investigations SET status=$2,error_code=$3,step=$4,
  next_run_at=COALESCE($5,now()),attempt=0,version=version+1,worker_id=NULL,lease_until=NULL,updated_at=now() WHERE id=$1`,
		job.ID, status, code, step, next)
	if err != nil {
		return err
	}
	kind := "ai_wait"
	if step == 8 {
		kind = "checkpoint"
	}
	if status == investigator.Failed {
		kind = "failed"
	}
	if status == investigator.Queued && code != "" {
		kind = "retry"
	}
	return investigationEvent(ctx, tx, job.ID, nil, job.Step, kind, code)
}
