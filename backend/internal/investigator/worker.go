package investigator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/andredeomondes/OpsWatch-AI/backend/internal/incidents"
	"github.com/andredeomondes/OpsWatch-AI/backend/internal/telemetry"
)

type Store interface {
	ClaimInvestigation(context.Context, string) (*Job, error)
	AdvanceInvestigation(context.Context, Job, Output) error
	FailInvestigation(context.Context, Job, Failure) error
	ReleaseInvestigation(context.Context, Job) error
	CheckpointData(context.Context, int64, int, any) error
	InvestigationEvidence(context.Context, int64) ([]Evidence, error)
	Incident(context.Context, int64) (incidents.Incident, error)
	Alerts(context.Context, int64, int64, bool) ([]incidents.Alert, error)
	Service(context.Context, int64) (telemetry.Service, error)
	Source(context.Context, int64) (telemetry.Source, error)
}

type Worker struct {
	Store    Store
	Client   *telemetry.Client
	Logger   *slog.Logger
	Analysis *Analyzer
}

func (w Worker) Run(ctx context.Context, instance string) {
	var workers sync.WaitGroup
	for index := range 2 {
		workers.Go(func() { w.loop(ctx, fmt.Sprintf("%s/%d", instance, index)) })
	}
	workers.Wait()
}

func (w Worker) loop(ctx context.Context, id string) {
	for ctx.Err() == nil {
		claim, cancel := context.WithTimeout(ctx, 3*time.Second)
		job, err := w.Store.ClaimInvestigation(claim, id)
		cancel()
		if err != nil && ctx.Err() == nil {
			w.Logger.Warn("investigation claim failed")
		}
		if err == nil && job != nil {
			w.process(ctx, *job)
			continue
		}
		timer := time.NewTimer(500 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
		case <-timer.C:
		}
	}
}

func (w Worker) process(ctx context.Context, job Job) {
	if job.Step == AnalysisStep {
		stage, cancel := context.WithTimeout(ctx, 60*time.Second)
		err := w.analyze(stage, job)
		cancel()
		if ctx.Err() != nil {
			w.release(job)
			return
		}
		if err != nil && !errors.Is(err, ErrLease) {
			w.Logger.Warn("analysis stage interrupted", "investigation", job.ID)
		}
		return
	}
	stage, cancel := context.WithTimeout(ctx, 12*time.Second)
	output, err := w.execute(stage, job)
	cancel()
	if ctx.Err() != nil {
		w.release(job)
		return
	}
	commit, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	if err == nil {
		err = w.Store.AdvanceInvestigation(commit, job, output)
		if !errors.Is(err, ErrInvalid) {
			if err != nil && !errors.Is(err, ErrLease) && ctx.Err() == nil {
				w.Logger.Warn("investigation checkpoint commit failed", "investigation", job.ID, "step", job.Step)
			}
			return
		}
	}
	var failure Failure
	if !errors.As(err, &failure) {
		failure = Failure{Code: "checkpoint_invalid"}
		if !errors.Is(err, ErrInvalid) {
			failure = Failure{Code: "temporary_storage_error", Retry: true}
		}
	}
	if err := w.Store.FailInvestigation(commit, job, failure); err != nil && !errors.Is(err, ErrLease) && ctx.Err() == nil {
		w.Logger.Warn("investigation failure could not be committed", "investigation", job.ID, "step", job.Step)
	}
}

func (w Worker) release(job Job) {
	cleanup, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := w.Store.ReleaseInvestigation(cleanup, job); err != nil && !errors.Is(err, ErrLease) {
		w.Logger.Warn("investigation lease release failed", "investigation", job.ID)
	}
}

func stageOutput(summary string, data any) (Output, error) {
	result := Output{Summary: summary}
	if data == nil {
		return result, nil
	}
	encoded, err := json.Marshal(data)
	if err != nil || len(encoded) > MaxSnapshotBytes {
		return Output{}, ErrInvalid
	}
	result.Data = encoded
	return result, nil
}
