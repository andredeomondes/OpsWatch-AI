package database

import (
	"context"
	"time"

	"github.com/andredeomondes/OpsWatch-AI/backend/internal/operations"
	"github.com/jackc/pgx/v5"
)

const retentionBatch = 250
const retentionInterval = time.Hour

func (s Store) RetentionPolicy(ctx context.Context) (operations.Policy, error) {
	return readRetentionPolicy(ctx, s)
}

func readRetentionPolicy(ctx context.Context, q incidentQueryer) (operations.Policy, error) {
	var p operations.Policy
	err := q.QueryRow(ctx, "SELECT enabled,alert_days,delivery_days,notification_days FROM retention_policy WHERE singleton").
		Scan(&p.Enabled, &p.AlertDays, &p.DeliveryDays, &p.NotificationDays)
	return p, err
}

func (s Store) SaveRetentionPolicy(ctx context.Context, actor int64, policy operations.Policy) error {
	return s.incidentTx(ctx, func(tx pgx.Tx) error {
		prior, err := readRetentionPolicy(ctx, tx)
		if err != nil || prior == policy {
			return err
		}
		if _, err = tx.Exec(ctx, `UPDATE retention_policy SET enabled=$1,alert_days=$2,delivery_days=$3,notification_days=$4
   WHERE singleton`, policy.Enabled, policy.AlertDays, policy.DeliveryDays, policy.NotificationDays); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "INSERT INTO retention_audit (actor_id,kind,details) VALUES ($1,'policy_changed',$2)",
			actor, map[string]operations.Policy{"before": prior, "after": policy})
		return err
	})
}

func (s Store) RetentionAudit(ctx context.Context, before int64) ([]operations.Audit, error) {
	rows, err := s.Query(ctx, `SELECT r.id,COALESCE(u.name,''),r.kind,r.details,r.created_at FROM retention_audit r
  LEFT JOIN local_users u ON u.id=r.actor_id WHERE r.id<$1 ORDER BY r.id DESC LIMIT 51`, before)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[operations.Audit])
}

// RunRetention commits the deletions, replay floor, schedule and audit row together.
func (s Store) RunRetention(ctx context.Context, now time.Time) (operations.Cleanup, bool, error) {
	var result operations.Cleanup
	ran := false
	now = now.UTC()
	err := s.incidentTx(ctx, func(tx pgx.Tx) error {
		policy, err := readRetentionPolicy(ctx, tx)
		if err != nil || !policy.Enabled {
			return err
		}
		var last *time.Time
		if err = tx.QueryRow(ctx, "SELECT last_run_at FROM retention_policy WHERE singleton").Scan(&last); err != nil {
			return err
		}
		if last != nil && now.Before(last.Add(retentionInterval)) {
			return nil
		}
		ran = true

		if policy.AlertDays > 0 {
			var floor *time.Time
			err = tx.QueryRow(ctx, `WITH candidates AS (
    SELECT a.id FROM alert_occurrences a
    WHERE a.service_id IS NULL AND a.incident_id IS NULL AND a.status='resolved' AND NOT a.retention_protected
      AND a.received_at < $1 AND a.ends_at < $1
      AND NOT EXISTS (SELECT 1 FROM incident_history h WHERE h.alert_id=a.id)
      AND NOT EXISTS (SELECT 1 FROM alert_link_history l WHERE l.alert_id=a.id)
      AND NOT EXISTS (SELECT 1 FROM investigation_evidence e WHERE e.alert_id=a.id)
    ORDER BY a.received_at,a.id LIMIT $2
   ), deleted AS (
    DELETE FROM alert_occurrences WHERE id IN (SELECT id FROM candidates)
    RETURNING starts_at,is_test
   ) SELECT count(*),max(starts_at) FILTER (WHERE NOT is_test) FROM deleted`, now.AddDate(0, 0, -policy.AlertDays), retentionBatch).Scan(&result.Alerts, &floor)
			if err != nil {
				return err
			}
			if floor != nil {
				if _, err = tx.Exec(ctx, "UPDATE retention_policy SET alert_replay_floor=GREATEST(alert_replay_floor,$1) WHERE singleton", floor); err != nil {
					return err
				}
			}
		}
		if policy.DeliveryDays > 0 {
			tag, err := tx.Exec(ctx, `DELETE FROM webhook_deliveries WHERE id IN (
    SELECT id FROM webhook_deliveries WHERE created_at<$1 ORDER BY created_at,id LIMIT $2
   )`, now.AddDate(0, 0, -policy.DeliveryDays), retentionBatch)
			if err != nil {
				return err
			}
			result.Deliveries = tag.RowsAffected()
		}
		if policy.NotificationDays > 0 {
			tag, err := tx.Exec(ctx, `DELETE FROM internal_notifications WHERE id IN (
    SELECT id FROM internal_notifications WHERE created_at<$1 ORDER BY created_at,id LIMIT $2
   )`, now.AddDate(0, 0, -policy.NotificationDays), retentionBatch)
			if err != nil {
				return err
			}
			result.Notifications = tag.RowsAffected()
		}
		if _, err = tx.Exec(ctx, "UPDATE retention_policy SET last_run_at=$1 WHERE singleton", now); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "INSERT INTO retention_audit (kind,details) VALUES ('completed',$1)", result)
		return err
	})
	return result, ran, err
}

func (s Store) RecordRetentionFailure(ctx context.Context) error {
	_, err := s.Exec(ctx, `INSERT INTO retention_audit (kind,details) VALUES ('failed','{"code":"cleanup_failed"}')`)
	return err
}
