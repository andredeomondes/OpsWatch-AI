package investigator

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/andredeomondes/OpsWatch-AI/backend/internal/telemetry"
)

type incidentContext struct {
	ServiceID int64     `json:"serviceId"`
	Start     time.Time `json:"start"`
	End       time.Time `json:"end"`
}
type sourcePlan struct {
	ID     int64  `json:"id"`
	Kind   string `json:"kind"`
	Name   string `json:"name"`
	Digest string `json:"digest"`
}

func (w Worker) execute(ctx context.Context, job Job) (Output, error) {
	switch job.Step {
	case 0:
		return w.initialize(ctx, job)
	case 1:
		return w.service(ctx, job)
	case 2:
		return w.sources(ctx, job)
	case 3:
		return w.collect(ctx, job, telemetry.Prometheus)
	case 4:
		return w.collect(ctx, job, telemetry.Loki)
	case 5:
		return w.normalize(ctx, job)
	case 6:
		return w.prepare(ctx, job)
	default:
		return Output{}, ErrInvalid
	}
}

func (w Worker) initialize(ctx context.Context, job Job) (Output, error) {
	item, err := w.Store.Incident(ctx, job.IncidentID)
	if err != nil {
		return Output{}, err
	}
	now := time.Now().UTC()
	if item.ServiceID <= 0 || item.CreatedAt.IsZero() || item.CreatedAt.After(now) {
		return Output{}, ErrInvalid
	}
	anchor := item.CreatedAt.UTC()
	window := incidentContext{ServiceID: item.ServiceID, Start: anchor.Add(-30 * time.Minute), End: minTime(now, anchor.Add(5*time.Minute))}
	alerts, err := w.Store.Alerts(ctx, math.MaxInt64, item.ID, false)
	if err != nil {
		return Output{}, err
	}
	out, err := stageOutput(fmt.Sprintf("Contexto do incidente registrado com %d alertas de referência.", min(len(alerts), MaxAlerts)), window)
	if err != nil {
		return Output{}, err
	}
	for _, a := range alerts[:min(len(alerts), MaxAlerts)] {
		snapshot, err := json.Marshal(map[string]string{
			"name": Redact(a.Name, 200), "status": a.Status, "summary": Redact(a.Annotations["summary"], 512),
			"description": Redact(a.Annotations["description"], 512),
		})
		if err != nil {
			return Output{}, ErrInvalid
		}
		start, end := a.StartsAt, a.StartsAt
		// An alert reference has a point-in-time window. Its original timestamps remain in the alert table.
		metadata, err := json.Marshal(map[string]any{"fingerprint": Redact(a.Fingerprint, 128), "severity": a.Severity, "endsAt": a.EndsAt})
		if err != nil {
			return Output{}, ErrInvalid
		}
		id := a.ID
		out.Evidence = append(out.Evidence, Evidence{Kind: "alert", AlertID: &id, SourceName: "Alertmanager", Start: start, End: end, Metadata: metadata, Snapshot: snapshot})
	}
	return out, nil
}

func minTime(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}

func (w Worker) context(ctx context.Context, id int64) (incidentContext, error) {
	var window incidentContext
	if err := w.Store.CheckpointData(ctx, id, 0, &window); err != nil {
		return window, err
	}
	if window.ServiceID <= 0 || window.Start.IsZero() || !window.End.After(window.Start) || window.End.Sub(window.Start) > time.Hour {
		return window, ErrInvalid
	}
	return window, nil
}

func (w Worker) service(ctx context.Context, job Job) (Output, error) {
	window, err := w.context(ctx, job.ID)
	if err != nil {
		return Output{}, err
	}
	service, err := w.Store.Service(ctx, window.ServiceID)
	if err != nil {
		return Output{}, err
	}
	return stageOutput("Serviço identificado: "+Redact(service.Name, 120)+".", service.ID)
}

func (w Worker) linkedService(ctx context.Context, id int64) (telemetry.Service, error) {
	var serviceID int64
	if err := w.Store.CheckpointData(ctx, id, 1, &serviceID); err != nil {
		return telemetry.Service{}, err
	}
	if serviceID <= 0 {
		return telemetry.Service{}, ErrInvalid
	}
	return w.Store.Service(ctx, serviceID)
}

func fingerprintSource(source telemetry.Source, binding telemetry.Binding) string {
	raw, _ := json.Marshal([]any{source.ID, source.Kind, source.Endpoint, source.TimeoutSeconds, binding})
	digest := sha256.Sum256(raw)
	return hex.EncodeToString(digest[:])
}

func (w Worker) sources(ctx context.Context, job Job) (Output, error) {
	service, err := w.linkedService(ctx, job.ID)
	if err != nil {
		return Output{}, err
	}
	items := []sourcePlan{}
	if !service.Archived {
		for _, binding := range service.Bindings {
			source, err := w.Store.Source(ctx, binding.SourceID)
			if err != nil {
				return Output{}, err
			}
			if source.Enabled {
				items = append(items, sourcePlan{ID: source.ID, Kind: source.Kind, Name: Redact(source.Name, 120), Digest: fingerprintSource(source, binding)})
			}
		}
	}
	return stageOutput(fmt.Sprintf("%d fontes ativas identificadas para coleta.", len(items)), items)
}

func (w Worker) collect(ctx context.Context, job Job, kind string) (Output, error) {
	var plans []sourcePlan
	if err := w.Store.CheckpointData(ctx, job.ID, 2, &plans); err != nil {
		return Output{}, err
	}
	if len(plans) > 2 {
		return Output{}, ErrInvalid
	}
	for _, plan := range plans {
		if plan.Kind == kind {
			return w.querySource(ctx, job, plan)
		}
	}
	return stageOutput("Nenhuma fonte ativa deste tipo estava vinculada ao serviço.", nil)
}

func (w Worker) querySource(ctx context.Context, job Job, plan sourcePlan) (Output, error) {
	window, err := w.context(ctx, job.ID)
	if err != nil {
		return Output{}, err
	}
	service, err := w.linkedService(ctx, job.ID)
	if err != nil {
		return Output{}, err
	}
	var binding telemetry.Binding
	for _, item := range service.Bindings {
		if item.Kind == plan.Kind {
			binding = item
			break
		}
	}
	if service.Archived || binding.SourceID != plan.ID || !telemetry.ValidBinding(binding) {
		return Output{}, Failure{Code: "source_changed"}
	}
	source, err := w.Store.Source(ctx, plan.ID)
	if err != nil {
		return Output{}, err
	}
	if !source.Enabled || fingerprintSource(source, binding) != plan.Digest {
		return Output{}, Failure{Code: "source_changed"}
	}
	meta, err := json.Marshal(map[string]string{"provider": plan.Kind, "labelName": Redact(binding.LabelName, 128),
		"labelValue": Redact(binding.LabelValue, 256), "metric": Redact(binding.MetricName, 128)})
	if err != nil {
		return Output{}, ErrInvalid
	}
	item := Evidence{SourceID: &source.ID, SourceName: plan.Name, Start: window.Start, End: window.End, Metadata: meta}
	count := 0
	if plan.Kind == telemetry.Prometheus {
		points, err := w.Client.Metrics(ctx, source, binding, window.Start, window.End)
		if err != nil {
			return Output{}, providerFailure(plan.Kind, err)
		}
		item.Kind = "metric"
		if len(points) > MaxPoints {
			sampled := make([]telemetry.Point, 0, MaxPoints)
			for i := range MaxPoints {
				sampled = append(sampled, points[i*(len(points)-1)/(MaxPoints-1)])
			}
			points = sampled
		}
		item.Snapshot, err = json.Marshal(points)
		if err != nil {
			return Output{}, ErrInvalid
		}
		count = len(points)
	} else {
		logs, err := w.Client.Logs(ctx, source, binding, window.Start, window.End)
		if err != nil {
			return Output{}, providerFailure(plan.Kind, err)
		}
		logs = logs[:min(len(logs), MaxLogs)]
		for i := range logs {
			logs[i].Line = Redact(logs[i].Line, 512)
		}
		item.Kind = "log"
		for {
			item.Snapshot, err = json.Marshal(logs)
			if err != nil {
				return Output{}, ErrInvalid
			}
			if len(item.Snapshot) <= 12<<10 {
				break
			}
			logs = logs[:len(logs)-1]
		}
		count = len(logs)
	}
	if count == 0 {
		return stageOutput("A fonte respondeu, sem amostras na janela da investigação.", nil)
	}
	out, err := stageOutput(fmt.Sprintf("%d amostras de %s registradas.", count, plan.Name), nil)
	out.Evidence = []Evidence{item}
	return out, err
}

func providerFailure(kind string, err error) Failure {
	for _, transient := range []error{telemetry.ErrTimeout, telemetry.ErrConnection, telemetry.ErrBusy, telemetry.ErrUpstream, context.DeadlineExceeded} {
		if errors.Is(err, transient) {
			return Failure{Code: kind + "_temporary", Retry: true}
		}
	}
	return Failure{Code: kind + "_rejected"}
}

func (w Worker) normalize(ctx context.Context, job Job) (Output, error) {
	items, err := w.Store.InvestigationEvidence(ctx, job.ID)
	if err != nil {
		return Output{}, err
	}
	ids := make([]int64, 0, len(items))
	for _, item := range items {
		if item.ID <= 0 || !item.Valid() {
			return Output{}, ErrInvalid
		}
		ids = append(ids, item.ID)
	}
	return stageOutput(fmt.Sprintf("%d referências validadas. A redação foi aplicada às amostras de texto.", len(ids)), ids)
}

func (w Worker) prepare(ctx context.Context, job Job) (Output, error) {
	var ids []int64
	if err := w.Store.CheckpointData(ctx, job.ID, 5, &ids); err != nil {
		return Output{}, err
	}
	if len(ids) > MaxAlerts+2 {
		return Output{}, ErrInvalid
	}
	summary := "Contexto preparado com referências. A análise por IA aguarda um provedor."
	if len(ids) == 0 {
		summary = "A coleta terminou sem evidências disponíveis para análise."
	}
	out, err := stageOutput(summary, map[string]any{"evidenceIds": ids, "providerPayloadLimitBytes": MaxSnapshotBytes})
	if err == nil && len(ids) > 0 {
		service, readErr := w.linkedService(ctx, job.ID)
		if readErr != nil {
			return Output{}, readErr
		}
		out, err = stageOutput(summary, analysisContext{EvidenceIDs: ids, ServiceName: Redact(service.Name, 120)})
	}
	out.HasEvidence = len(ids) > 0
	return out, err
}
