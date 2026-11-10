package investigator

import (
	"encoding/json"
	"errors"
	"time"
)

const (
	Queued           = "Queued"
	Running          = "Running"
	Waiting          = "Waiting for Provider"
	Inconclusive     = "Inconclusive"
	Failed           = "Failed"
	Cancelled        = "Cancelled"
	MaxAttempts      = 3
	Stages           = 7
	MaxAlerts        = 10
	MaxPoints        = 80
	MaxLogs          = 20
	MaxSnapshotBytes = 16 << 10
)

var (
	ErrNotFound = errors.New("investigation not found")
	ErrState    = errors.New("invalid investigation transition")
	ErrLease    = errors.New("investigation lease lost")
	ErrInvalid  = errors.New("invalid investigation checkpoint")
)

type Investigation struct {
	ID            int64     `json:"id"`
	IncidentID    int64     `json:"incidentId"`
	IncidentTitle string    `json:"incidentTitle"`
	RequestedBy   string    `json:"requestedBy"`
	Status        string    `json:"status"`
	Step          int       `json:"step"`
	Attempt       int       `json:"attempt"`
	TotalAttempts int       `json:"totalAttempts"`
	ErrorCode     string    `json:"errorCode"`
	NextRunAt     time.Time `json:"nextRunAt"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

type Job struct {
	ID         int64
	IncidentID int64
	Step       int
	Attempt    int
	Version    int64
	Worker     string
}

type Event struct {
	ID        int64     `json:"id"`
	Step      int       `json:"step"`
	Kind      string    `json:"kind"`
	Code      string    `json:"code"`
	Actor     string    `json:"actor"`
	CreatedAt time.Time `json:"createdAt"`
}

type Checkpoint struct {
	Step          int       `json:"step"`
	SchemaVersion int       `json:"schemaVersion"`
	Summary       string    `json:"summary"`
	CreatedAt     time.Time `json:"createdAt"`
}

type Evidence struct {
	ID         int64           `json:"id"`
	Kind       string          `json:"kind"`
	AlertID    *int64          `json:"alertId"`
	SourceID   *int64          `json:"sourceId"`
	SourceName string          `json:"sourceName"`
	Start      time.Time       `json:"start"`
	End        time.Time       `json:"end"`
	Metadata   json.RawMessage `json:"metadata"`
	Snapshot   json.RawMessage `json:"snapshot"`
	CapturedAt time.Time       `json:"capturedAt"`
}

func (e Evidence) Valid() bool {
	if e.Start.IsZero() || e.End.Before(e.Start) || e.End.Sub(e.Start) > time.Hour ||
		len(e.SourceName) > 256 || len(e.Metadata) > 4096 || len(e.Snapshot) > MaxSnapshotBytes ||
		!json.Valid(e.Metadata) || !json.Valid(e.Snapshot) {
		return false
	}
	switch e.Kind {
	case "alert":
		return e.AlertID != nil && e.SourceID == nil
	case "metric", "log":
		return e.SourceID != nil && e.AlertID == nil
	default:
		return false
	}
}

type Output struct {
	Summary     string          `json:"summary"`
	Data        json.RawMessage `json:"data,omitempty"`
	Evidence    []Evidence      `json:"-"`
	HasEvidence bool            `json:"-"`
}

type Privacy struct {
	LocalOnly     bool `json:"localOnly"`
	AllowExternal bool `json:"allowExternal"`
}

type PrivacyEvent struct {
	ID              int64     `json:"id"`
	InvestigationID *int64    `json:"investigationId"`
	Actor           string    `json:"actor"`
	Decision        string    `json:"decision"`
	LocalOnly       bool      `json:"localOnly"`
	AllowExternal   bool      `json:"allowExternal"`
	CreatedAt       time.Time `json:"createdAt"`
}

type Failure struct {
	Code  string
	Retry bool
}

func (f Failure) Error() string { return f.Code }
