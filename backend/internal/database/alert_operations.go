package database

import (
	"context"
	"errors"

	"github.com/andredeomondes/OpsWatch-AI/backend/internal/incidents"
	"github.com/andredeomondes/OpsWatch-AI/backend/internal/operations"
	"github.com/jackc/pgx/v5"
)

func (s Store) LinkAlert(ctx context.Context, id, actor int64, selected *int64) (incidents.Alert, error) {
	err := s.incidentTx(ctx, func(tx pgx.Tx) error {
		var service *int64
		var test bool
		var alert incidents.Incoming
		err := tx.QueryRow(ctx, `SELECT service_id,is_test,status,labels,annotations
   FROM alert_occurrences WHERE id=$1`, id).Scan(&service, &test, &alert.Status, &alert.Labels, &alert.Annotations)
		if err != nil {
			return incidentError(err)
		}
		if test {
			return incidents.ErrNotFound
		}
		if service != nil {
			if selected == nil || *selected == *service {
				return nil
			}
			return incidents.ErrLinked
		}
		settings, err := readAlertSettings(ctx, tx)
		if err != nil {
			return err
		}
		method := "manual"
		if selected == nil {
			method = "mapping"
			var reason string
			service, reason, err = resolveService(ctx, tx, settings, alert.Labels)
			if err != nil {
				return err
			}
			if service == nil {
				_, err = tx.Exec(ctx, "UPDATE alert_occurrences SET association_reason=$2 WHERE id=$1", id, reason)
				return err
			}
		} else {
			var activeID int64
			err := tx.QueryRow(ctx, "SELECT id FROM services WHERE id=$1 AND NOT archived", *selected).Scan(&activeID)
			if errors.Is(err, pgx.ErrNoRows) {
				return incidents.ErrMapping
			}
			if err != nil {
				return err
			}
			service = &activeID
		}
		var incidentID *int64
		if alert.Status == "firing" {
			ingestion := incidentIngestion{tx: tx, settings: settings}
			opened, err := ingestion.open(ctx, *service, alert)
			if err != nil {
				return err
			}
			incidentID = &opened
		}
		if _, err := tx.Exec(ctx, "UPDATE alert_occurrences SET service_id=$2,incident_id=$3,association_reason='' WHERE id=$1",
			id, service, incidentID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO alert_link_history (alert_id,service_id,incident_id,actor_id,method)
   VALUES ($1,$2,$3,$4,$5)`, id, service, incidentID, actor, method); err != nil {
			return err
		}
		if incidentID != nil {
			return history(ctx, tx, *incidentID, &actor, &id, "alert_linked", alert.Labels["alertname"])
		}
		return nil
	})
	if err != nil {
		return incidents.Alert{}, err
	}
	return s.Alert(ctx, id)
}

func recordDelivery(ctx context.Context, tx pgx.Tx, result incidents.Result) error {
	if _, err := tx.Exec(ctx, `UPDATE webhook_totals SET last_delivery_at=now(),last_success_at=now(),
   received=received+$1,applied=applied+$2,ignored=ignored+$3,truncated=truncated+$4 WHERE singleton`,
		result.Applied+result.Ignored, result.Applied, result.Ignored, result.Truncated); err != nil {
		return err
	}
	code := "accepted"
	if result.Truncated > 0 {
		code = "truncated"
	}
	if _, err := tx.Exec(ctx, "INSERT INTO webhook_deliveries (code) VALUES ($1)", code); err != nil {
		return err
	}
	if result.Truncated > 0 {
		return integrationFailure(ctx, tx, "alertmanager", code, "O Alertmanager omitiu alertas de uma entrega. Revise o agrupamento do remetente.")
	}
	return nil
}

func (s Store) RecordWebhookFailure(ctx context.Context, code string) error {
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "UPDATE webhook_totals SET last_delivery_at=now() WHERE singleton"); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "INSERT INTO webhook_deliveries (code) VALUES ($1)", code); err != nil {
			return err
		}
		return integrationFailure(ctx, tx, "alertmanager", code, "Uma entrega autenticada do Alertmanager falhou. Consulte o diagnóstico de ingestão.")
	})
}

func (s Store) WebhookDiagnostics(ctx context.Context) (operations.Diagnostics, error) {
	var d operations.Diagnostics
	err := s.QueryRow(ctx, `SELECT last_delivery_at,last_success_at,received,applied,ignored,truncated,
  (SELECT count(*) FROM alert_occurrences WHERE service_id IS NULL AND NOT is_test),
  COALESCE((SELECT jsonb_agg(jsonb_build_object('code',code,'count',total) ORDER BY code)
   FROM (SELECT code,count(*) total FROM webhook_deliveries
    WHERE code<>'accepted' AND created_at>=now()-interval '24 hours' GROUP BY code) errors),'[]'::jsonb)
  FROM webhook_totals WHERE singleton`).Scan(&d.LastDeliveryAt, &d.LastSuccessAt, &d.Received, &d.Applied, &d.Ignored, &d.Truncated, &d.Unlinked, &d.Errors)
	return d, err
}
