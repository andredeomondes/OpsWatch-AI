package database

import "context"

type QueueDiagnostics struct {
	Queued, Running, Waiting, RateLimited, ExpiredLeases   int64
	FailuresHour, ProviderLimitsHour, ProviderFailuresHour int64
	OldestReadySeconds, MeanFinishedSeconds                int64
}

func (s Store) QueueDiagnostics(ctx context.Context) (QueueDiagnostics, error) {
	var data QueueDiagnostics
	err := s.QueryRow(ctx, `SELECT
 count(*) FILTER (WHERE status='Queued'), count(*) FILTER (WHERE status='Running'),
 count(*) FILTER (WHERE status='Waiting for Provider'), count(*) FILTER (WHERE status='Rate Limited'),
 count(*) FILTER (WHERE status='Running' AND lease_until<=now()),
 count(*) FILTER (WHERE status='Failed' AND updated_at>=now()-interval '1 hour'),
 (SELECT count(*) FROM ai_attempts WHERE created_at>=now()-interval '1 hour' AND outcome='rate_limited'),
 (SELECT count(*) FROM ai_attempts WHERE created_at>=now()-interval '1 hour' AND outcome NOT IN ('completed','reserved','rate_limited')),
 COALESCE(extract(epoch FROM now()-min(next_run_at) FILTER (WHERE status IN ('Queued','Rate Limited') AND next_run_at<=now())),0)::bigint,
 COALESCE(avg(extract(epoch FROM updated_at-created_at)) FILTER (WHERE status IN ('Completed','Inconclusive') AND updated_at>=now()-interval '1 hour'),0)::bigint
 FROM investigations WHERE status IN ('Queued','Running','Waiting for Provider','Rate Limited') OR updated_at>=now()-interval '1 hour'`).
		Scan(&data.Queued, &data.Running, &data.Waiting, &data.RateLimited, &data.ExpiredLeases,
			&data.FailuresHour, &data.ProviderLimitsHour, &data.ProviderFailuresHour, &data.OldestReadySeconds, &data.MeanFinishedSeconds)
	return data, err
}
