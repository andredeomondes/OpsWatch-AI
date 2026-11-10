package main

import (
	"context"
	"log/slog"
	"time"

	"github.com/andredeomondes/OpsWatch-AI/backend/internal/database"
)

func retentionWorker(ctx context.Context, store database.Store, logger *slog.Logger) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		if ctx.Err() != nil {
			return
		}
		attempt, cancel := context.WithTimeout(ctx, 10*time.Second)
		_, ran, err := store.RunRetention(attempt, time.Now())
		cancel()
		if err != nil && ctx.Err() == nil {
			logger.Warn("retention check failed")
			if ran {
				audit, cancel := context.WithTimeout(ctx, 2*time.Second)
				if err := store.RecordRetentionFailure(audit); err != nil {
					logger.Warn("retention audit unavailable")
				}
				cancel()
			}
		}
		diagnostic, cancel := context.WithTimeout(ctx, 2*time.Second)
		if err := store.PruneAccess(diagnostic); err != nil && ctx.Err() == nil {
			logger.Warn("expired access cleanup failed")
		}
		cancel()
		diagnostic, cancel = context.WithTimeout(ctx, 2*time.Second)
		snapshot, err := store.QueueDiagnostics(diagnostic)
		cancel()
		if ctx.Err() == nil {
			if err != nil {
				logger.Warn("queue diagnostics unavailable")
			} else {
				logger.Info("investigation queue",
					"queued", snapshot.Queued, "running", snapshot.Running, "waiting", snapshot.Waiting,
					"rate_limited", snapshot.RateLimited, "expired_leases", snapshot.ExpiredLeases,
					"oldest_ready_seconds", snapshot.OldestReadySeconds, "failed_last_hour", snapshot.FailuresHour,
					"provider_429_last_hour", snapshot.ProviderLimitsHour, "provider_failures_last_hour", snapshot.ProviderFailuresHour,
					"mean_finished_seconds_last_hour", snapshot.MeanFinishedSeconds)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
