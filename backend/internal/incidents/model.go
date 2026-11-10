package incidents

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"
)

var (
	ErrNotFound   = errors.New("incident resource not found")
	ErrTransition = errors.New("incident status transition is not allowed")
	ErrAssignee   = errors.New("assignee is unavailable")
	ErrMapping    = errors.New("service mapping is unavailable")
	ErrGroup      = errors.New("another incident is open for this group")
	ErrInvalid    = errors.New("invalid Alertmanager notification")
	ErrLinked     = errors.New("alert is already linked to another service")
)

const (
	Triggered     = "Triggered"
	Investigating = "Investigating"
	Mitigated     = "Mitigated"
	Resolved      = "Resolved"
	Closed        = "Closed"
)

type Mapping struct {
	Value       string `json:"value"`
	Environment string `json:"environment"`
	ServiceID   int64  `json:"serviceId"`
}

type Settings struct {
	ServiceLabel     string    `json:"serviceLabel"`
	EnvironmentLabel string    `json:"environmentLabel"`
	GroupBy          []string  `json:"groupBy"`
	Mappings         []Mapping `json:"mappings"`
}

var labelName = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z_0-9]{0,127}$`)
var fingerprint = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,128}$`)

func (s Settings) Valid() bool {
	if !labelName.MatchString(s.ServiceLabel) || (s.EnvironmentLabel != "" && !labelName.MatchString(s.EnvironmentLabel)) ||
		s.EnvironmentLabel == s.ServiceLabel || len(s.GroupBy) > 8 || len(s.Mappings) > 50 {
		return false
	}
	seen := map[string]bool{}
	for _, key := range s.GroupBy {
		if seen[key] || !labelName.MatchString(key) {
			return false
		}
		seen[key] = true
	}
	pairs := map[[2]string]bool{}
	for _, m := range s.Mappings {
		key := [2]string{m.Value, m.Environment}
		if !textOK(m.Value, 256, false) || !textOK(m.Environment, 256, true) || m.ServiceID <= 0 || pairs[key] ||
			(s.EnvironmentLabel == "" && m.Environment != "") {
			return false
		}
		pairs[key] = true
	}
	return true
}

type Incoming struct {
	Status      string            `json:"status"`
	Fingerprint string            `json:"fingerprint"`
	StartsAt    time.Time         `json:"startsAt"`
	EndsAt      time.Time         `json:"endsAt"`
	Labels      map[string]string `json:"labels"`
	Annotations map[string]string `json:"annotations"`
}

type Notification struct {
	Version   string     `json:"version"`
	Status    string     `json:"status"`
	Truncated int        `json:"truncatedAlerts"`
	Alerts    []Incoming `json:"alerts"`
}

func (n *Notification) Normalize() error {
	if n.Version != "4" || !alertStatus(n.Status) || n.Truncated < 0 || len(n.Alerts) < 1 || len(n.Alerts) > 100 {
		return ErrInvalid
	}
	for i := range n.Alerts {
		a := &n.Alerts[i]
		a.StartsAt = a.StartsAt.UTC().Truncate(time.Microsecond)
		a.EndsAt = a.EndsAt.UTC().Truncate(time.Microsecond)
		if !alertStatus(a.Status) || !fingerprint.MatchString(a.Fingerprint) || a.StartsAt.IsZero() ||
			(a.Status == "resolved" && (a.EndsAt.IsZero() || a.EndsAt.Before(a.StartsAt))) ||
			!textOK(a.Labels["alertname"], 256, false) || !validMap(a.Labels, 256) || !validMap(a.Annotations, 4096) {
			return ErrInvalid
		}
		if a.Annotations == nil {
			a.Annotations = map[string]string{}
		}
	}
	slices.SortStableFunc(n.Alerts, func(a, b Incoming) int {
		if order := a.StartsAt.Compare(b.StartsAt); order != 0 {
			return order
		}
		return strings.Compare(a.Status, b.Status)
	})
	return nil
}

func alertStatus(s string) bool { return s == "firing" || s == "resolved" }

func validMap(values map[string]string, max int) bool {
	if len(values) > 64 {
		return false
	}
	for k, v := range values {
		if !textOK(k, 128, false) || !textOK(v, max, true) {
			return false
		}
	}
	return true
}

func textOK(value string, max int, empty bool) bool {
	return (empty || strings.TrimSpace(value) != "") && len(value) <= max && !strings.ContainsRune(value, 0)
}

func GroupKey(labels map[string]string, groupBy []string) string {
	values := map[string]string{}
	for _, key := range groupBy {
		if value, ok := labels[key]; ok {
			values[key] = value
		}
	}
	encoded, _ := json.Marshal(values)
	digest := sha256.Sum256(encoded)
	return hex.EncodeToString(digest[:])
}

func Severity(label string) int {
	switch strings.ToLower(strings.TrimSpace(label)) {
	case "critical", "fatal", "page":
		return 4
	case "high", "error":
		return 3
	case "warning", "warn", "medium":
		return 2
	case "info", "low":
		return 1
	default:
		return 0
	}
}

func NextStatuses(status string, active int) []string {
	switch status {
	case Triggered, Investigating, Mitigated:
		allowed := []string{}
		for _, target := range []string{Investigating, Mitigated} {
			if target != status {
				allowed = append(allowed, target)
			}
		}
		if active == 0 {
			allowed = append(allowed, Resolved)
		}
		return allowed
	case Resolved:
		return []string{Investigating, Closed}
	case Closed:
		return []string{Investigating}
	default:
		return []string{}
	}
}

type Alert struct {
	ID                int64             `json:"id"`
	Fingerprint       string            `json:"fingerprint"`
	Name              string            `json:"name"`
	Status            string            `json:"status"`
	StartsAt          time.Time         `json:"startsAt"`
	EndsAt            *time.Time        `json:"endsAt"`
	ReceivedAt        time.Time         `json:"receivedAt"`
	Labels            map[string]string `json:"labels"`
	Annotations       map[string]string `json:"annotations"`
	Severity          int               `json:"severity"`
	ServiceID         *int64            `json:"serviceId"`
	ServiceName       string            `json:"serviceName"`
	IncidentID        *int64            `json:"incidentId"`
	IsTest            bool              `json:"isTest"`
	AssociationReason string            `json:"associationReason"`
	Link              *LinkAudit        `json:"link"`
}

type LinkAudit struct {
	Actor     string    `json:"actor"`
	Method    string    `json:"method"`
	CreatedAt time.Time `json:"createdAt"`
}

type Incident struct {
	ID           int64     `json:"id"`
	ServiceID    int64     `json:"serviceId"`
	ServiceName  string    `json:"serviceName"`
	Title        string    `json:"title"`
	Description  string    `json:"description"`
	Severity     int       `json:"severity"`
	Status       string    `json:"status"`
	AssigneeID   *int64    `json:"assigneeId"`
	AssigneeName string    `json:"assigneeName"`
	Active       int       `json:"activeAlerts"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

type Event struct {
	ID        int64     `json:"id"`
	Kind      string    `json:"kind"`
	Detail    string    `json:"detail"`
	Actor     string    `json:"actor"`
	AlertID   *int64    `json:"alertId"`
	CreatedAt time.Time `json:"createdAt"`
}

type Assignee struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type Result struct {
	Applied      int   `json:"applied"`
	Ignored      int   `json:"ignored"`
	Truncated    int   `json:"truncated"`
	FirstAlertID int64 `json:"firstAlertId,omitempty"`
}
