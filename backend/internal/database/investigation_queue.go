package database

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/andredeomondes/OpsWatch-AI/backend/internal/investigator"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (s Store) CreateInvestigation(ctx context.Context, incidentID, actor int64) (int64, bool, error) {
	var id int64
	created := false
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		var found int64
		if err := tx.QueryRow(ctx, "SELECT id FROM incidents WHERE id=$1 FOR UPDATE", incidentID).Scan(&found); err != nil {
			return investigationError(err)
		}
		err := tx.QueryRow(ctx, `SELECT id FROM investigations WHERE incident_id=$1
   AND status IN ('Queued','Running','Waiting for Provider','Rate Limited')`, incidentID).Scan(&id)
		if err == nil {
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if err = tx.QueryRow(ctx, "INSERT INTO investigations (incident_id,requested_by) VALUES ($1,$2) RETURNING id", incidentID, actor).Scan(&id); err != nil {
			return investigationError(err)
		}
		created = true
		return investigationEvent(ctx, tx, id, &actor, 0, "queued", "")
	})
	return id, created, err
}

func (s Store) ChangeInvestigation(ctx context.Context, id, actor int64, resume bool) error {
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		var status string
		var errorCode string
		var step int
		if err := tx.QueryRow(ctx, "SELECT status,step,error_code FROM investigations WHERE id=$1 FOR UPDATE", id).Scan(&status, &step, &errorCode); err != nil {
			return investigationError(err)
		}
		target, kind := investigator.Cancelled, "cancelled"
		if resume {
			if errorCode == "safety_refusal" || errorCode == "billing_limit_reported" {
				return investigator.ErrState
			}
			if step > investigator.AnalysisStep || (status != investigator.Cancelled && status != investigator.Failed &&
				status != investigator.Waiting && status != "Rate Limited") {
				return investigator.ErrState
			}
			if step == investigator.AnalysisStep {
				var available bool
				if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM ai_providers WHERE enabled AND verified_at IS NOT NULL)").Scan(&available); err != nil {
					return err
				}
				if !available {
					return investigator.ErrState
				}
			}
			target, kind = investigator.Queued, "resumed"
		} else {
			if status == investigator.Cancelled {
				return nil
			}
			if status != investigator.Queued && status != investigator.Running && status != investigator.Waiting && status != "Rate Limited" {
				return investigator.ErrState
			}
		}
		if !resume && step == investigator.AnalysisStep {
			if _, err := tx.Exec(ctx, "UPDATE ai_attempts SET outcome='interrupted',finished_at=now() WHERE investigation_id=$1 AND outcome='reserved'", id); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE investigations SET status=$2,version=version+1,attempt=0,worker_id=NULL,lease_until=NULL,
   error_code='',next_run_at=now(),updated_at=now() WHERE id=$1`, id, target); err != nil {
			return investigationError(err)
		}
		return investigationEvent(ctx, tx, id, &actor, step, kind, "")
	})
}

func (s Store) ClaimInvestigation(ctx context.Context, worker string) (*investigator.Job, error) {
	var result *investigator.Job
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		var locked bool
		if err := tx.QueryRow(ctx, "SELECT pg_try_advisory_xact_lock(291396806)").Scan(&locked); err != nil || !locked {
			return err
		}
		if _, err := tx.Exec(ctx, `WITH expired AS (
    UPDATE investigations SET status='Failed',error_code='lease_exhausted',version=version+1,
     worker_id=NULL,lease_until=NULL,updated_at=now()
    WHERE status='Running' AND lease_until<=now() AND attempt>=$1 RETURNING id,step
   ) INSERT INTO investigation_events (investigation_id,step,kind,code)
    SELECT id,step,'failed','lease_exhausted' FROM expired`, investigator.MaxAttempts); err != nil {
			return err
		}
		var count int
		var limit int
		if err := tx.QueryRow(ctx, "SELECT max_concurrent FROM ai_settings WHERE singleton").Scan(&limit); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM investigations WHERE status='Running' AND lease_until>now()").Scan(&count); err != nil || count >= limit {
			return err
		}
		var job investigator.Job
		var former string
		err := tx.QueryRow(ctx, `SELECT id,incident_id,step,status FROM investigations
    WHERE (status IN ('Queued','Rate Limited') AND next_run_at<=now()) OR (status='Running' AND lease_until<=now() AND attempt<$1)
    ORDER BY CASE WHEN status='Running' THEN 0 ELSE 1 END,next_run_at,id LIMIT 1 FOR UPDATE SKIP LOCKED`, investigator.MaxAttempts).
			Scan(&job.ID, &job.IncidentID, &job.Step, &former)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		err = tx.QueryRow(ctx, `UPDATE investigations SET status='Running',worker_id=$2,
   lease_until=now()+CASE WHEN step=7 THEN interval '75 seconds' ELSE interval '30 seconds' END,
   version=version+1,attempt=attempt+1,total_attempts=total_attempts+1,updated_at=now()
   WHERE id=$1 RETURNING version,attempt`, job.ID, worker).Scan(&job.Version, &job.Attempt)
		if err != nil {
			return err
		}
		job.Worker = worker
		kind := "started"
		if former == investigator.Running {
			kind = "recovered"
		}
		if err = investigationEvent(ctx, tx, job.ID, nil, job.Step, kind, ""); err != nil {
			return err
		}
		result = &job
		return nil
	})
	return result, err
}

const ownedJob = ` WHERE id=$1 AND version=$2 AND worker_id=$3 AND status='Running' AND lease_until>now()`

func (s Store) AdvanceInvestigation(ctx context.Context, job investigator.Job, output investigator.Output) error {
	encoded, err := json.Marshal(output)
	if err != nil || len(encoded) > investigator.MaxSnapshotBytes || output.Summary == "" ||
		job.Step < 0 || job.Step >= investigator.Stages || len(output.Evidence) > investigator.MaxAlerts {
		return investigator.ErrInvalid
	}
	if (job.Step != 0 && job.Step != 3 && job.Step != 4) && len(output.Evidence) > 0 {
		return investigator.ErrInvalid
	}
	if job.Step != 0 && len(output.Evidence) > 1 {
		return investigator.ErrInvalid
	}
	for _, e := range output.Evidence {
		expected := map[int]string{0: "alert", 3: "metric", 4: "log"}[job.Step]
		if !e.Valid() || e.Kind != expected {
			return investigator.ErrInvalid
		}
	}
	status := investigator.Queued
	if job.Step == investigator.Stages-1 {
		status = investigator.Waiting
		if !output.HasEvidence {
			status = investigator.Inconclusive
		}
	}
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if status == investigator.Waiting {
			var available bool
			if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM ai_providers WHERE enabled AND verified_at IS NOT NULL)").Scan(&available); err != nil {
				return err
			}
			if available {
				status = investigator.Queued
			}
		}
		tag, err := tx.Exec(ctx, `UPDATE investigations SET status=$4,step=step+1,version=version+1,attempt=0,
   worker_id=NULL,lease_until=NULL,error_code='',next_run_at=now(),updated_at=now()`+ownedJob, job.ID, job.Version, job.Worker, status)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return investigator.ErrLease
		}
		for _, item := range output.Evidence {
			if item.AlertID != nil {
				if _, err := tx.Exec(ctx, "UPDATE alert_occurrences SET retention_protected=true WHERE id=$1", *item.AlertID); err != nil {
					return err
				}
			}
			if _, err := tx.Exec(ctx, `INSERT INTO investigation_evidence
    (investigation_id,kind,alert_id,source_id,source_name,window_start,window_end,metadata,snapshot)
    VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`, job.ID, item.Kind, item.AlertID, item.SourceID, item.SourceName, item.Start, item.End, item.Metadata, item.Snapshot); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, "INSERT INTO investigation_checkpoints (investigation_id,step,output) VALUES ($1,$2,$3)", job.ID, job.Step, encoded); err != nil {
			return err
		}
		if job.Step == investigator.Stages-1 {
			if err := recordPreparation(ctx, tx, job.ID); err != nil {
				return err
			}
		}
		return investigationEvent(ctx, tx, job.ID, nil, job.Step, "checkpoint", "")
	})
}

func (s Store) FailInvestigation(ctx context.Context, job investigator.Job, failure investigator.Failure) error {
	status, kind := investigator.Failed, "failed"
	delay := time.Duration(0)
	if failure.Retry && job.Attempt < investigator.MaxAttempts {
		status, kind = investigator.Queued, "retry"
		delay = 3 * time.Second * time.Duration(1<<uint(job.Attempt-1))
	}
	return s.finishInvestigationAttempt(ctx, job, status, kind, failure.Code, delay, false)
}

func (s Store) ReleaseInvestigation(ctx context.Context, job investigator.Job) error {
	return s.finishInvestigationAttempt(ctx, job, investigator.Queued, "interrupted", "", 0, true)
}

func (s Store) finishInvestigationAttempt(ctx context.Context, job investigator.Job, status, kind, code string, delay time.Duration, refund bool) error {
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE investigations SET status=$4,error_code=$5,
   next_run_at=now()+make_interval(secs=>$6),worker_id=NULL,lease_until=NULL,
   attempt=attempt-CASE WHEN $7 THEN 1 ELSE 0 END,version=version+1,updated_at=now()`+ownedJob,
			job.ID, job.Version, job.Worker, status, code, delay.Seconds(), refund)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return investigator.ErrLease
		}
		return investigationEvent(ctx, tx, job.ID, nil, job.Step, kind, code)
	})
}

func investigationEvent(ctx context.Context, tx pgx.Tx, id int64, actor *int64, step int, kind, code string) error {
	_, err := tx.Exec(ctx, `INSERT INTO investigation_events (investigation_id,actor_id,step,kind,code)
  VALUES ($1,$2,$3,$4,$5)`, id, actor, step, kind, code)
	return err
}

func investigationError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return investigator.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.ConstraintName == "investigations_live_incident" {
		return investigator.ErrState
	}
	return err
}
