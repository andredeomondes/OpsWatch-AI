package database

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/andredeomondes/OpsWatch-AI/backend/internal/incidents"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (s Store) incidentTx(ctx context.Context, apply func(pgx.Tx) error) error {
	tx, err := s.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	// Ingestion, configuration and operator changes share the lock across API replicas.
	if _, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(291396805)"); err != nil {
		return err
	}
	if err = apply(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

type incidentQueryer interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func readAlertSettings(ctx context.Context, q incidentQueryer) (incidents.Settings, error) {
	var settings incidents.Settings
	err := q.QueryRow(ctx, `SELECT service_label,environment_label,group_by,
  COALESCE((SELECT jsonb_agg(jsonb_build_object('value',label_value,'environment',environment_value,'serviceId',service_id)
   ORDER BY label_value,environment_value) FROM alert_service_mappings),'[]'::jsonb)
  FROM alert_settings WHERE singleton`).Scan(&settings.ServiceLabel, &settings.EnvironmentLabel, &settings.GroupBy, &settings.Mappings)
	return settings, err
}

func (s Store) AlertSettings(ctx context.Context) (incidents.Settings, error) {
	return readAlertSettings(ctx, s)
}

func (s Store) SaveAlertSettings(ctx context.Context, settings incidents.Settings) error {
	return s.incidentTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "UPDATE alert_settings SET service_label=$1,environment_label=$2,group_by=$3 WHERE singleton",
			settings.ServiceLabel, settings.EnvironmentLabel, settings.GroupBy); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "DELETE FROM alert_service_mappings"); err != nil {
			return err
		}
		for _, mapping := range settings.Mappings {
			tag, err := tx.Exec(ctx, `INSERT INTO alert_service_mappings (label_value,environment_value,service_id)
    SELECT $1,$2,id FROM services WHERE id=$3 AND NOT archived`, mapping.Value, mapping.Environment, mapping.ServiceID)
			if err != nil {
				return err
			}
			if tag.RowsAffected() != 1 {
				return incidents.ErrMapping
			}
		}
		return nil
	})
}

func resolveService(ctx context.Context, tx pgx.Tx, settings incidents.Settings, labels map[string]string) (*int64, string, error) {
	name, env := labels[settings.ServiceLabel], labels[settings.EnvironmentLabel]
	if name == "" {
		return nil, "missing_service_label", nil
	}
	for _, environment := range []string{env, ""} {
		for _, mapping := range settings.Mappings {
			if mapping.Value != name || mapping.Environment != environment {
				continue
			}
			var id int64
			err := tx.QueryRow(ctx, "SELECT id FROM services WHERE id=$1 AND NOT archived", mapping.ServiceID).Scan(&id)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, "mapped_service_unavailable", nil
			}
			return &id, "", err
		}
		if environment == "" {
			break
		}
	}
	var id *int64
	var count int
	err := tx.QueryRow(ctx, `SELECT min(id),count(*) FROM services
  WHERE name=$1 AND ($2='' OR environment=$2) AND NOT archived`, name, env).Scan(&id, &count)
	switch count {
	case 0:
		return nil, "service_not_found", err
	case 1:
		return id, "", err
	default:
		return nil, "ambiguous_service", err
	}
}

type incidentIngestion struct {
	tx          pgx.Tx
	settings    incidents.Settings
	dirty       map[int64]bool
	test        bool
	replayFloor *time.Time
}

type occurrence struct {
	id         int64
	incidentID *int64
	status     string
	startsAt   time.Time
}

func (s Store) IngestAlerts(ctx context.Context, n incidents.Notification, test bool) (incidents.Result, error) {
	result := incidents.Result{Truncated: n.Truncated}
	err := s.incidentTx(ctx, func(tx pgx.Tx) error {
		settings, err := readAlertSettings(ctx, tx)
		if err != nil {
			return err
		}
		ingestion := incidentIngestion{tx: tx, settings: settings, dirty: map[int64]bool{}, test: test}
		if !test {
			if err := tx.QueryRow(ctx, "SELECT alert_replay_floor FROM retention_policy WHERE singleton").Scan(&ingestion.replayFloor); err != nil {
				return err
			}
		}
		for _, alert := range n.Alerts {
			id, err := ingestion.apply(ctx, alert)
			if err != nil {
				return err
			}
			if id == 0 {
				result.Ignored++
				continue
			}
			result.Applied++
			if result.FirstAlertID == 0 {
				result.FirstAlertID = id
			}
		}
		for id := range ingestion.dirty {
			if err := resolveIfQuiet(ctx, tx, id); err != nil {
				return err
			}
		}
		if test {
			return nil
		}
		return recordDelivery(ctx, tx, result)
	})
	return result, err
}

func (i incidentIngestion) apply(ctx context.Context, a incidents.Incoming) (int64, error) {
	var existing occurrence
	err := i.tx.QueryRow(ctx, `SELECT id,incident_id,status,starts_at FROM alert_occurrences
  WHERE is_test=$1 AND fingerprint=$2 AND starts_at=$3`, i.test, a.Fingerprint, a.StartsAt).
		Scan(&existing.id, &existing.incidentID, &existing.status, &existing.startsAt)
	if err == nil {
		if existing.status == "resolved" || a.Status == "firing" {
			return 0, nil
		}
		return existing.id, i.end(ctx, existing, a.EndsAt, "alert_resolved", a.Labels["alertname"])
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}
	if i.replayFloor != nil && !a.StartsAt.After(*i.replayFloor) {
		return 0, nil
	}
	var latest occurrence
	err = i.tx.QueryRow(ctx, `SELECT id,incident_id,status,starts_at FROM alert_occurrences
  WHERE is_test=$1 AND fingerprint=$2 ORDER BY starts_at DESC LIMIT 1`, i.test, a.Fingerprint).
		Scan(&latest.id, &latest.incidentID, &latest.status, &latest.startsAt)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}
	if err == nil && latest.startsAt.After(a.StartsAt) {
		return 0, nil
	}
	if err == nil && latest.status == "firing" {
		if err := i.end(ctx, latest, a.StartsAt, "alert_superseded", a.Labels["alertname"]); err != nil {
			return 0, err
		}
	}

	var serviceID, incidentID *int64
	var reason string
	if !i.test {
		serviceID, reason, err = resolveService(ctx, i.tx, i.settings, a.Labels)
		if err != nil {
			return 0, err
		}
		if serviceID != nil && a.Status == "firing" {
			id, err := i.open(ctx, *serviceID, a)
			if err != nil {
				return 0, err
			}
			incidentID = &id
		}
	}
	var ends *time.Time
	if a.Status == "resolved" {
		ends = &a.EndsAt
	}
	name := a.Labels["alertname"]
	var id int64
	err = i.tx.QueryRow(ctx, `INSERT INTO alert_occurrences (fingerprint,starts_at,ends_at,status,name,labels,annotations,severity,service_id,incident_id,is_test,association_reason)
  VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) RETURNING id`, a.Fingerprint, a.StartsAt, ends, a.Status, name, a.Labels, a.Annotations,
		incidents.Severity(a.Labels["severity"]), serviceID, incidentID, i.test, reason).Scan(&id)
	if err != nil {
		return 0, err
	}
	if incidentID != nil {
		if err := history(ctx, i.tx, *incidentID, nil, &id, "alert_firing", name); err != nil {
			return 0, err
		}
	}
	return id, nil
}

func (i incidentIngestion) end(ctx context.Context, a occurrence, ends time.Time, event, name string) error {
	if _, err := i.tx.Exec(ctx, "UPDATE alert_occurrences SET status='resolved',ends_at=$2 WHERE id=$1", a.id, ends); err != nil {
		return err
	}
	if a.incidentID == nil {
		return nil
	}
	i.dirty[*a.incidentID] = true
	return history(ctx, i.tx, *a.incidentID, nil, &a.id, event, name)
}

func (i incidentIngestion) open(ctx context.Context, service int64, a incidents.Incoming) (int64, error) {
	key := incidents.GroupKey(a.Labels, i.settings.GroupBy)
	var id int64
	var status string
	err := i.tx.QueryRow(ctx, `SELECT id,status FROM incidents WHERE service_id=$1 AND group_key=$2 AND status<>'Closed'`,
		service, key).Scan(&id, &status)
	severity := incidents.Severity(a.Labels["severity"])
	if errors.Is(err, pgx.ErrNoRows) {
		description := a.Annotations["summary"]
		if description == "" {
			description = a.Annotations["description"]
		}
		err = i.tx.QueryRow(ctx, `INSERT INTO incidents (service_id,group_key,title,description,severity,status)
   VALUES ($1,$2,$3,$4,$5,'Triggered') RETURNING id`, service, key, a.Labels["alertname"], description, severity).Scan(&id)
		if err != nil {
			return 0, err
		}
		if err := history(ctx, i.tx, id, nil, nil, "opened", "Triggered"); err != nil {
			return 0, err
		}
		return id, notify(ctx, i.tx, "incident_opened", fmt.Sprintf("Novo incidente #%d.", id), &id, nil, nil)
	}
	if err != nil {
		return 0, err
	}
	if _, err = i.tx.Exec(ctx, "UPDATE incidents SET severity=GREATEST(severity,$2),updated_at=now() WHERE id=$1", id, severity); err != nil {
		return 0, err
	}
	if status == incidents.Resolved {
		if err := setIncidentStatus(ctx, i.tx, id, status, incidents.Triggered, nil); err != nil {
			return 0, err
		}
	}
	return id, nil
}

func resolveIfQuiet(ctx context.Context, tx pgx.Tx, id int64) error {
	var status string
	var active bool
	err := tx.QueryRow(ctx, `SELECT status,EXISTS (SELECT 1 FROM alert_occurrences WHERE incident_id=$1 AND status='firing')
  FROM incidents WHERE id=$1`, id).Scan(&status, &active)
	if err != nil {
		return err
	}
	if !active && status != incidents.Resolved && status != incidents.Closed {
		return setIncidentStatus(ctx, tx, id, status, incidents.Resolved, nil)
	}
	_, err = tx.Exec(ctx, "UPDATE incidents SET updated_at=now() WHERE id=$1", id)
	return err
}

func history(ctx context.Context, tx pgx.Tx, id int64, actor, alert *int64, kind, detail string) error {
	_, err := tx.Exec(ctx, `INSERT INTO incident_history (incident_id,actor_id,alert_id,kind,detail) VALUES ($1,$2,$3,$4,$5)`,
		id, actor, alert, kind, detail)
	return err
}

func setIncidentStatus(ctx context.Context, tx pgx.Tx, id int64, from, to string, actor *int64) error {
	if _, err := tx.Exec(ctx, "UPDATE incidents SET status=$2,updated_at=now() WHERE id=$1", id, to); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.ConstraintName == "incidents_open_group" {
			return incidents.ErrGroup
		}
		return err
	}
	if err := history(ctx, tx, id, actor, nil, "status", from+" → "+to); err != nil {
		return err
	}
	return notify(ctx, tx, "incident_status", fmt.Sprintf("O incidente #%d mudou de status.", id), &id, nil, nil)
}
