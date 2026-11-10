package telemetry

import "errors"

const (
	Prometheus = "prometheus"
	Loki       = "loki"
)

var (
	ErrNotFound = errors.New("resource not found")
	ErrConflict = errors.New("resource conflict")
	ErrBinding  = errors.New("invalid source binding")
)

type Source struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	Kind           string `json:"kind"`
	Endpoint       string `json:"endpoint"`
	TimeoutSeconds int    `json:"timeoutSeconds"`
	Enabled        bool   `json:"enabled"`
}

type Binding struct {
	SourceID   int64  `json:"sourceId"`
	Kind       string `json:"kind"`
	LabelName  string `json:"labelName"`
	LabelValue string `json:"labelValue"`
	MetricName string `json:"metricName"`
}

type Service struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Environment string    `json:"environment"`
	Archived    bool      `json:"archived"`
	Bindings    []Binding `json:"bindings"`
}
