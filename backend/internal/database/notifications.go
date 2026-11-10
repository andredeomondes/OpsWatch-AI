package database

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/andredeomondes/OpsWatch-AI/backend/internal/incidents"
	"github.com/andredeomondes/OpsWatch-AI/backend/internal/operations"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type notificationWriter interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}

func notify(ctx context.Context, w notificationWriter, kind, message string, incident, recipient *int64, dedupe *string) error {
	_, err := w.Exec(ctx, `INSERT INTO internal_notifications (kind,message,incident_id,recipient_id,dedupe_key)
  VALUES ($1,$2,$3,$4,$5) ON CONFLICT (dedupe_key) DO NOTHING`, kind, message, incident, recipient, dedupe)
	return err
}

func integrationFailure(ctx context.Context, w notificationWriter, integration, code, message string) error {
	key := fmt.Sprintf("%s:%s:%s", integration, code, time.Now().UTC().Truncate(time.Hour).Format(time.RFC3339))
	return notify(ctx, w, "integration_failed", message, nil, nil, &key)
}

func (s Store) IntegrationFailure(ctx context.Context, sourceID int64, code string) error {
	return integrationFailure(ctx, s, fmt.Sprintf("source:%d", sourceID), code,
		fmt.Sprintf("Falha na fonte de telemetria #%d. Consulte os diagnósticos da fonte.", sourceID))
}

func (s Store) Notifications(ctx context.Context, user, before int64) ([]operations.Notification, error) {
	rows, err := s.Query(ctx, `SELECT n.id,n.kind,n.message,n.incident_id,r.user_id IS NOT NULL,n.created_at
  FROM internal_notifications n LEFT JOIN notification_reads r ON r.notification_id=n.id AND r.user_id=$1
  WHERE (n.recipient_id IS NULL OR n.recipient_id=$1) AND n.id<$2 ORDER BY n.id DESC LIMIT 51`, user, before)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[operations.Notification])
}

func (s Store) MarkNotificationRead(ctx context.Context, user, id int64) error {
	// Lock the visible parent so retention cannot remove it between the check and insert.
	var exists int64
	err := s.QueryRow(ctx, `WITH visible AS (
  SELECT id FROM internal_notifications WHERE id=$2 AND (recipient_id IS NULL OR recipient_id=$1) FOR KEY SHARE
 ), marked AS (
  INSERT INTO notification_reads (notification_id,user_id) SELECT id,$1 FROM visible ON CONFLICT DO NOTHING
 ) SELECT id FROM visible`, user, id).Scan(&exists)
	if errors.Is(err, pgx.ErrNoRows) {
		return incidents.ErrNotFound
	}
	return err
}
