package database

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"

	"github.com/andredeomondes/OpsWatch-AI/backend/internal/incidents"
	"github.com/jackc/pgx/v5"
)

const alertSelect = `SELECT a.id,a.fingerprint,a.name,a.status,a.starts_at,a.ends_at,a.received_at,a.labels,a.annotations,a.severity,
 a.service_id,COALESCE(s.name,''),a.incident_id,a.is_test,a.association_reason,
 CASE WHEN l.alert_id IS NOT NULL THEN jsonb_build_object('actor',u.name,'method',l.method,'createdAt',l.created_at) END
 FROM alert_occurrences a LEFT JOIN services s ON s.id=a.service_id
 LEFT JOIN alert_link_history l ON l.alert_id=a.id LEFT JOIN local_users u ON u.id=l.actor_id`

func (s Store) Alerts(ctx context.Context, before, incidentID int64, unlinked bool) ([]incidents.Alert, error) {
	rows, err := s.Query(ctx, alertSelect+` WHERE a.id<$1 AND ($2=0 OR a.incident_id=$2)
 AND (NOT $3 OR (a.service_id IS NULL AND NOT a.is_test)) ORDER BY a.id DESC LIMIT 51`, before, incidentID, unlinked)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[incidents.Alert])
}

func (s Store) Alert(ctx context.Context, id int64) (incidents.Alert, error) {
	rows, err := s.Query(ctx, alertSelect+" WHERE a.id=$1", id)
	if err != nil {
		return incidents.Alert{}, err
	}
	item, err := pgx.CollectOneRow(rows, pgx.RowToStructByPos[incidents.Alert])
	return item, incidentError(err)
}

const incidentSelect = `SELECT i.id,i.service_id,s.name,i.title,i.description,i.severity,i.status,
 i.assignee_id,COALESCE(u.name,''),(SELECT count(*) FROM alert_occurrences WHERE incident_id=i.id AND status='firing'),
 i.created_at,i.updated_at FROM incidents i JOIN services s ON s.id=i.service_id LEFT JOIN local_users u ON u.id=i.assignee_id`

func (s Store) Incidents(ctx context.Context, before int64) ([]incidents.Incident, error) {
	rows, err := s.Query(ctx, incidentSelect+" WHERE i.id<$1 ORDER BY i.id DESC LIMIT 51", before)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[incidents.Incident])
}

func (s Store) Incident(ctx context.Context, id int64) (incidents.Incident, error) {
	rows, err := s.Query(ctx, incidentSelect+" WHERE i.id=$1", id)
	if err != nil {
		return incidents.Incident{}, err
	}
	item, err := pgx.CollectOneRow(rows, pgx.RowToStructByPos[incidents.Incident])
	return item, incidentError(err)
}

func (s Store) IncidentHistory(ctx context.Context, id, before int64) ([]incidents.Event, error) {
	var exists bool
	if err := s.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM incidents WHERE id=$1)", id).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, incidents.ErrNotFound
	}
	rows, err := s.Query(ctx, `SELECT h.id,h.kind,h.detail,COALESCE(u.name,''),h.alert_id,h.created_at FROM incident_history h
 LEFT JOIN local_users u ON u.id=h.actor_id WHERE h.incident_id=$1 AND h.id<$2 ORDER BY h.id DESC LIMIT 51`, id, before)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[incidents.Event])
}

func (s Store) IncidentAssignees(ctx context.Context) ([]incidents.Assignee, error) {
	rows, err := s.Query(ctx, "SELECT id,name FROM local_users WHERE enabled AND role IN ('Administrator','Member') ORDER BY name,id")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[incidents.Assignee])
}

func (s Store) UpdateIncidentStatus(ctx context.Context, id, actor int64, target string) error {
	return s.incidentTx(ctx, func(tx pgx.Tx) error {
		var status string
		var active int
		err := tx.QueryRow(ctx, `SELECT status,(SELECT count(*) FROM alert_occurrences WHERE incident_id=$1 AND status='firing')
   FROM incidents WHERE id=$1`, id).Scan(&status, &active)
		if err != nil {
			return incidentError(err)
		}
		if status == target {
			return nil
		}
		if !slices.Contains(incidents.NextStatuses(status, active), target) {
			return incidents.ErrTransition
		}
		return setIncidentStatus(ctx, tx, id, status, target, &actor)
	})
}

func (s Store) AssignIncident(ctx context.Context, id, actor int64, assignee *int64) error {
	return s.incidentTx(ctx, func(tx pgx.Tx) error {
		var old *int64
		var oldName string
		err := tx.QueryRow(ctx, `SELECT i.assignee_id,COALESCE(u.name,'') FROM incidents i
   LEFT JOIN local_users u ON u.id=i.assignee_id WHERE i.id=$1`, id).Scan(&old, &oldName)
		if err != nil {
			return incidentError(err)
		}
		if (old == nil && assignee == nil) || (old != nil && assignee != nil && *old == *assignee) {
			return nil
		}
		label := func(id *int64, name string) string {
			if id == nil {
				return "Sem responsável"
			}
			return name + " (#" + strconv.FormatInt(*id, 10) + ")"
		}
		var name string
		if assignee != nil {
			err := tx.QueryRow(ctx, "SELECT name FROM local_users WHERE id=$1 AND enabled AND role IN ('Administrator','Member')", *assignee).Scan(&name)
			if errors.Is(err, pgx.ErrNoRows) {
				return incidents.ErrAssignee
			}
			if err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, "UPDATE incidents SET assignee_id=$2,updated_at=now() WHERE id=$1", id, assignee); err != nil {
			return err
		}
		if err := history(ctx, tx, id, &actor, nil, "assignment", label(old, oldName)+" → "+label(assignee, name)); err != nil {
			return err
		}
		if assignee == nil {
			return nil
		}
		return notify(ctx, tx, "incident_assigned", fmt.Sprintf("O incidente #%d foi atribuído a você.", id), &id, assignee, nil)
	})
}

func (s Store) AddIncidentNote(ctx context.Context, id, actor int64, note string) error {
	return s.incidentTx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, "UPDATE incidents SET updated_at=now() WHERE id=$1", id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return incidents.ErrNotFound
		}
		return history(ctx, tx, id, &actor, nil, "note", note)
	})
}

func incidentError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return incidents.ErrNotFound
	}
	return err
}
