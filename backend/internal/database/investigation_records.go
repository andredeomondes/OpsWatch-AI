package database

import (
	"context"
	"encoding/json"

	"github.com/andredeomondes/OpsWatch-AI/backend/internal/investigator"
	"github.com/jackc/pgx/v5"
)

const investigationSelect = `SELECT j.id,j.incident_id,i.title,u.name,j.status,j.step,j.attempt,j.total_attempts,
 j.error_code,j.next_run_at,j.created_at,j.updated_at
 FROM investigations j JOIN incidents i ON i.id=j.incident_id JOIN local_users u ON u.id=j.requested_by`

func (s Store) Investigations(ctx context.Context, before, incidentID int64) ([]investigator.Investigation, error) {
	rows, err := s.Query(ctx, investigationSelect+` WHERE j.id<$1 AND ($2=0 OR j.incident_id=$2)
  ORDER BY j.id DESC LIMIT 51`, before, incidentID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[investigator.Investigation])
}

func (s Store) Investigation(ctx context.Context, id int64) (investigator.Investigation, error) {
	rows, err := s.Query(ctx, investigationSelect+" WHERE j.id=$1", id)
	if err != nil {
		return investigator.Investigation{}, err
	}
	item, err := pgx.CollectOneRow(rows, pgx.RowToStructByPos[investigator.Investigation])
	return item, investigationError(err)
}

func (s Store) InvestigationProgress(ctx context.Context, id int64) ([]investigator.Checkpoint, error) {
	rows, err := s.Query(ctx, `SELECT step,schema_version,output->>'summary',created_at FROM investigation_checkpoints
  WHERE investigation_id=$1 ORDER BY step`, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[investigator.Checkpoint])
}

func (s Store) CheckpointData(ctx context.Context, id int64, step int, dest any) error {
	var data json.RawMessage
	if err := s.QueryRow(ctx, `SELECT output->'data' FROM investigation_checkpoints WHERE investigation_id=$1 AND step=$2 AND schema_version=1`,
		id, step).Scan(&data); err != nil {
		return err
	}
	if len(data) == 0 || string(data) == "null" || json.Unmarshal(data, dest) != nil {
		return investigator.ErrInvalid
	}
	return nil
}

func (s Store) InvestigationEvents(ctx context.Context, id, before int64) ([]investigator.Event, error) {
	rows, err := s.Query(ctx, `SELECT e.id,e.step,e.kind,e.code,COALESCE(u.name,''),e.created_at FROM investigation_events e
  LEFT JOIN local_users u ON u.id=e.actor_id WHERE e.investigation_id=$1 AND e.id<$2 ORDER BY e.id DESC LIMIT 51`, id, before)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[investigator.Event])
}

func (s Store) InvestigationEvidence(ctx context.Context, id int64) ([]investigator.Evidence, error) {
	rows, err := s.Query(ctx, `SELECT id,kind,alert_id,source_id,source_name,window_start,window_end,metadata,snapshot,captured_at
  FROM investigation_evidence WHERE investigation_id=$1 ORDER BY id LIMIT 12`, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[investigator.Evidence])
}

func (s Store) InvestigationPrivacy(ctx context.Context) (investigator.Privacy, error) {
	return readPrivacy(ctx, s)
}

func readPrivacy(ctx context.Context, q incidentQueryer) (investigator.Privacy, error) {
	var policy investigator.Privacy
	err := q.QueryRow(ctx, "SELECT local_only,allow_external FROM investigation_privacy WHERE singleton FOR SHARE").
		Scan(&policy.LocalOnly, &policy.AllowExternal)
	return policy, err
}

func (s Store) SaveInvestigationPrivacy(ctx context.Context, actor int64, policy investigator.Privacy) error {
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE investigation_privacy SET local_only=$1,allow_external=$2 WHERE singleton
   AND (local_only IS DISTINCT FROM $1 OR allow_external IS DISTINCT FROM $2)`, policy.LocalOnly, policy.AllowExternal)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO investigation_privacy_audit (actor_id,decision,local_only,allow_external)
   VALUES ($1,'policy_changed',$2,$3)`, actor, policy.LocalOnly, policy.AllowExternal)
		return err
	})
}

func recordPreparation(ctx context.Context, tx pgx.Tx, id int64) error {
	policy, err := readPrivacy(ctx, tx)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO investigation_privacy_audit (investigation_id,decision,local_only,allow_external)
  VALUES ($1,$2,$3,$4)`, id, policy.Decision(), policy.LocalOnly, policy.AllowExternal)
	return err
}

func (s Store) InvestigationPrivacyEvents(ctx context.Context, before int64) ([]investigator.PrivacyEvent, error) {
	rows, err := s.Query(ctx, `SELECT a.id,a.investigation_id,COALESCE(u.name,''),a.decision,a.local_only,a.allow_external,a.created_at
  FROM investigation_privacy_audit a LEFT JOIN local_users u ON u.id=a.actor_id
  WHERE a.id<$1 ORDER BY a.id DESC LIMIT 51`, before)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[investigator.PrivacyEvent])
}
