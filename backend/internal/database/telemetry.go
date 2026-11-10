package database

import (
	"context"
	"errors"

	"github.com/andredeomondes/OpsWatch-AI/backend/internal/telemetry"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const sourceFields = "id, name, kind, endpoint, timeout_seconds, enabled"

func scanSource(row pgx.Row) (telemetry.Source, error) {
	var item telemetry.Source
	err := row.Scan(&item.ID, &item.Name, &item.Kind, &item.Endpoint, &item.TimeoutSeconds, &item.Enabled)
	return item, resourceError(err)
}

func (s Store) Sources(ctx context.Context) ([]telemetry.Source, error) {
	rows, err := s.Query(ctx, "SELECT "+sourceFields+" FROM data_sources ORDER BY name")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[telemetry.Source])
}

func (s Store) Source(ctx context.Context, id int64) (telemetry.Source, error) {
	return scanSource(s.QueryRow(ctx, "SELECT "+sourceFields+" FROM data_sources WHERE id=$1", id))
}

func (s Store) SaveSource(ctx context.Context, source telemetry.Source) (telemetry.Source, error) {
	if source.ID == 0 {
		return scanSource(s.QueryRow(ctx, `INSERT INTO data_sources (name, kind, endpoint, timeout_seconds, enabled)
   VALUES ($1,$2,$3,$4,$5) RETURNING `+sourceFields, source.Name, source.Kind, source.Endpoint, source.TimeoutSeconds, source.Enabled))
	}
	return scanSource(s.QueryRow(ctx, `UPDATE data_sources SET name=$1, endpoint=$2, timeout_seconds=$3, enabled=$4
  WHERE id=$5 AND kind=$6 RETURNING `+sourceFields, source.Name, source.Endpoint, source.TimeoutSeconds, source.Enabled, source.ID, source.Kind))
}

const serviceFields = `id,name,description,environment,archived,
 COALESCE((SELECT jsonb_agg(jsonb_build_object('sourceId',source_id,'kind',kind,
 'labelName',label_name,'labelValue',label_value,'metricName',metric_name) ORDER BY kind)
 FROM service_sources WHERE service_id=services.id),'[]'::jsonb)`

func scanService(row pgx.Row) (telemetry.Service, error) {
	var item telemetry.Service
	err := row.Scan(&item.ID, &item.Name, &item.Description, &item.Environment, &item.Archived, &item.Bindings)
	return item, resourceError(err)
}

func (s Store) Services(ctx context.Context) ([]telemetry.Service, error) {
	rows, err := s.Query(ctx, "SELECT "+serviceFields+" FROM services ORDER BY archived,name,environment")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[telemetry.Service])
}

func (s Store) Service(ctx context.Context, id int64) (telemetry.Service, error) {
	return scanService(s.QueryRow(ctx, "SELECT "+serviceFields+" FROM services WHERE id=$1", id))
}

func (s Store) SaveService(ctx context.Context, item telemetry.Service) (telemetry.Service, error) {
	tx, err := s.Begin(ctx)
	if err != nil {
		return item, err
	}
	defer tx.Rollback(context.Background())
	if item.ID == 0 {
		err = tx.QueryRow(ctx, "INSERT INTO services (name,description,environment) VALUES ($1,$2,$3) RETURNING id",
			item.Name, item.Description, item.Environment).Scan(&item.ID)
	} else {
		err = tx.QueryRow(ctx, "UPDATE services SET name=$1,description=$2,environment=$3 WHERE id=$4 RETURNING archived",
			item.Name, item.Description, item.Environment, item.ID).Scan(&item.Archived)
	}
	if err != nil {
		return item, resourceError(err)
	}
	if _, err := tx.Exec(ctx, "DELETE FROM service_sources WHERE service_id=$1", item.ID); err != nil {
		return item, err
	}
	for _, binding := range item.Bindings {
		if _, err := tx.Exec(ctx, `INSERT INTO service_sources
    (service_id, source_id, kind, label_name, label_value, metric_name) VALUES ($1,$2,$3,$4,$5,$6)`,
			item.ID, binding.SourceID, binding.Kind, binding.LabelName, binding.LabelValue, binding.MetricName); err != nil {
			return item, resourceError(err)
		}
	}
	return item, tx.Commit(ctx)
}

func (s Store) ArchiveService(ctx context.Context, id int64, archived bool) error {
	tag, err := s.Exec(ctx, "UPDATE services SET archived=$2 WHERE id=$1", id, archived)
	if err == nil && tag.RowsAffected() == 0 {
		return telemetry.ErrNotFound
	}
	return err
}

func resourceError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return telemetry.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return telemetry.ErrConflict
		case "23503":
			return telemetry.ErrBinding
		}
	}
	return err
}
