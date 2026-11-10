package database

import (
	"context"
	"errors"

	"github.com/andredeomondes/OpsWatch-AI/backend/internal/ai"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const providerFields = `id,name,kind,endpoint,model,enabled,priority,json_confirmed,free_confirmed,
 input_price,output_price,verified_at,verified_free,version,secret IS NOT NULL,secret`

func (s Store) AIProviders(ctx context.Context) ([]ai.Provider, error) {
	rows, err := s.Query(ctx, "SELECT "+providerFields+" FROM ai_providers ORDER BY priority,id")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[ai.Provider])
}

func getAIProvider(ctx context.Context, q incidentQueryer, id int64, lock string) (ai.Provider, error) {
	var p ai.Provider
	err := q.QueryRow(ctx, "SELECT "+providerFields+" FROM ai_providers WHERE id=$1"+lock, id).Scan(
		&p.ID, &p.Name, &p.Kind, &p.Endpoint, &p.Model, &p.Enabled, &p.Priority, &p.JSONConfirmed, &p.FreeConfirmed,
		&p.InputPrice, &p.OutputPrice, &p.VerifiedAt, &p.VerifiedFree, &p.Version, &p.HasKey, &p.Secret)
	return p, aiError(err)
}

func (s Store) AIProvider(ctx context.Context, id int64) (ai.Provider, error) {
	return getAIProvider(ctx, s, id, "")
}

func (s Store) SaveAIProvider(ctx context.Context, p ai.Provider, replaceKey bool) (ai.Provider, error) {
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if p.ID == 0 {
			var count int
			if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(291396808)"); err != nil {
				return err
			}
			if err := tx.QueryRow(ctx, "SELECT count(*) FROM ai_providers").Scan(&count); err != nil {
				return err
			}
			if count >= 12 {
				return ai.ErrInvalid
			}
			return aiError(tx.QueryRow(ctx, `INSERT INTO ai_providers
     (name,kind,endpoint,secret,model,enabled,priority,json_confirmed,free_confirmed,input_price,output_price)
     VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING id`,
				p.Name, p.Kind, p.Endpoint, p.Secret, p.Model, p.Enabled, p.Priority, p.JSONConfirmed, p.FreeConfirmed, p.InputPrice, p.OutputPrice).Scan(&p.ID))
		}
		old, err := getAIProvider(ctx, tx, p.ID, " FOR UPDATE")
		if err != nil {
			return err
		}
		if p.Version != old.Version {
			return ai.ErrChanged
		}
		if p.Kind != old.Kind {
			return ai.ErrInvalid
		}
		if !replaceKey {
			if old.HasKey && old.Endpoint != p.Endpoint {
				return ai.ErrKey
			}
			p.Secret = old.Secret
		}
		changed := replaceKey || old.Endpoint != p.Endpoint || old.Model != p.Model || old.JSONConfirmed != p.JSONConfirmed ||
			old.FreeConfirmed != p.FreeConfirmed || old.InputPrice != p.InputPrice || old.OutputPrice != p.OutputPrice
		_, err = tx.Exec(ctx, `UPDATE ai_providers SET name=$2,endpoint=$3,secret=$4,model=$5,enabled=$6,priority=$7,
   json_confirmed=$8,free_confirmed=$9,input_price=$10,output_price=$11,
   verified_at=CASE WHEN $12 THEN NULL ELSE verified_at END,
   verified_free=CASE WHEN $12 THEN false ELSE verified_free END,version=version+1 WHERE id=$1`,
			p.ID, p.Name, p.Endpoint, p.Secret, p.Model, p.Enabled, p.Priority, p.JSONConfirmed, p.FreeConfirmed, p.InputPrice, p.OutputPrice, changed)
		return aiError(err)
	})
	if err != nil {
		return p, err
	}
	return s.AIProvider(ctx, p.ID)
}

func (s Store) VerifyAIProvider(ctx context.Context, p ai.Provider, model ai.Model) error {
	if p.Model == "" || model.ID != p.Model || !model.Structured || !model.PriceKnown {
		return ai.ErrInvalid
	}
	tag, err := s.Exec(ctx, `UPDATE ai_providers SET verified_at=now(),verified_free=$3,input_price=$4,output_price=$5
  WHERE id=$1 AND version=$2`, p.ID, p.Version, model.Free, model.InputPrice, model.OutputPrice)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return ai.ErrChanged
	}
	return nil
}

func (s Store) AISettings(ctx context.Context) (ai.Settings, error) {
	return readAISettings(ctx, s, "")
}

func readAISettings(ctx context.Context, q incidentQueryer, lock string) (ai.Settings, error) {
	var settings ai.Settings
	err := q.QueryRow(ctx, `SELECT strategy,manual_provider_id,allow_paid,allow_paid_fallback,max_tokens,max_output_tokens,
  max_attempts,max_concurrent,max_spend_micros,daily_requests FROM ai_settings WHERE singleton`+lock).Scan(
		&settings.Strategy, &settings.ManualProviderID, &settings.AllowPaid, &settings.AllowPaidFallback, &settings.MaxTokens,
		&settings.MaxOutputTokens, &settings.MaxAttempts, &settings.MaxConcurrent, &settings.MaxSpendMicros, &settings.DailyRequests)
	return settings, err
}

func (s Store) SaveAISettings(ctx context.Context, v ai.Settings) error {
	_, err := s.Exec(ctx, `UPDATE ai_settings SET strategy=$1,manual_provider_id=$2,allow_paid=$3,allow_paid_fallback=$4,
  max_tokens=$5,max_output_tokens=$6,max_attempts=$7,max_concurrent=$8,max_spend_micros=$9,daily_requests=$10 WHERE singleton`,
		v.Strategy, v.ManualProviderID, v.AllowPaid, v.AllowPaidFallback, v.MaxTokens, v.MaxOutputTokens,
		v.MaxAttempts, v.MaxConcurrent, v.MaxSpendMicros, v.DailyRequests)
	return aiError(err)
}

func aiError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ai.ErrMissing
	}
	var e *pgconn.PgError
	if errors.As(err, &e) {
		switch e.Code {
		case "23505", "23503", "23514":
			return ai.ErrInvalid
		}
	}
	return err
}
