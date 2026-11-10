package httpapi

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"math"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/andredeomondes/OpsWatch-AI/backend/internal/auth"
	"github.com/andredeomondes/OpsWatch-AI/backend/internal/incidents"
	"github.com/andredeomondes/OpsWatch-AI/backend/internal/operations"
)

const alertWebhookPath = "/api/webhooks/alertmanager"

type incidentStore interface {
	AlertSettings(context.Context) (incidents.Settings, error)
	SaveAlertSettings(context.Context, incidents.Settings) error
	IngestAlerts(context.Context, incidents.Notification, bool) (incidents.Result, error)
	Alerts(context.Context, int64, int64, bool) ([]incidents.Alert, error)
	LinkAlert(context.Context, int64, int64, *int64) (incidents.Alert, error)
	WebhookDiagnostics(context.Context) (operations.Diagnostics, error)
	RecordWebhookFailure(context.Context, string) error
	Alert(context.Context, int64) (incidents.Alert, error)
	Incidents(context.Context, int64) ([]incidents.Incident, error)
	Incident(context.Context, int64) (incidents.Incident, error)
	IncidentHistory(context.Context, int64, int64) ([]incidents.Event, error)
	IncidentAssignees(context.Context) ([]incidents.Assignee, error)
	UpdateIncidentStatus(context.Context, int64, int64, string) error
	AssignIncident(context.Context, int64, int64, *int64) error
	AddIncidentNote(context.Context, int64, int64, string) error
}

type incidentAPI struct {
	store  incidentStore
	logger *slog.Logger
	token  string
	slots  chan struct{}
}

func (i incidentAPI) register(mux *http.ServeMux, a authentication) {
	read := func(pattern string, handler http.HandlerFunc) {
		mux.HandleFunc(pattern, a.protected(bounded(handler), auth.Administrator, auth.Member, auth.Viewer))
	}
	write := func(pattern string, handler func(http.ResponseWriter, *http.Request, auth.User), roles ...auth.Role) {
		mux.HandleFunc(pattern, a.mutation(a.protected(handler, roles...), false))
	}
	operators := []auth.Role{auth.Administrator, auth.Member}
	mux.HandleFunc("POST "+alertWebhookPath, i.webhook)
	read("GET /api/alerts", i.alerts)
	read("GET /api/alerts/{id}", i.alert)
	read("GET /api/incidents", i.incidents)
	read("GET /api/incidents/{id}", i.incident)
	read("GET /api/incidents/{id}/history", i.timeline)
	mux.HandleFunc("GET /api/incidents/assignees", a.protected(bounded(i.assignees), operators...))
	mux.HandleFunc("GET /api/alerts/settings", a.protected(bounded(i.settings), auth.Administrator))
	write("PUT /api/alerts/settings", i.saveSettings, auth.Administrator)
	write("POST /api/alerts/test", i.test, auth.Administrator)
	mux.HandleFunc("GET /api/alerts/diagnostics", a.protected(bounded(i.diagnostics), auth.Administrator))
	write("PUT /api/alerts/{id}/association", i.link, operators...)
	write("PUT /api/incidents/{id}/status", i.status, operators...)
	write("PUT /api/incidents/{id}/assignee", i.assign, operators...)
	write("POST /api/incidents/{id}/notes", i.note, operators...)
}

func (i incidentAPI) webhook(w http.ResponseWriter, r *http.Request) {
	if i.token == "" {
		fail(w, 503, "webhook_disabled", "O token do webhook ainda não foi configurado.")
		return
	}
	scheme, provided, _ := strings.Cut(r.Header.Get("Authorization"), " ")
	expected, submitted := sha256.Sum256([]byte(i.token)), sha256.Sum256([]byte(provided))
	if len(r.Header.Values("Authorization")) != 1 || !strings.EqualFold(scheme, "Bearer") ||
		subtle.ConstantTimeCompare(expected[:], submitted[:]) != 1 {
		w.Header().Set("WWW-Authenticate", `Bearer realm="OpsWatch Alertmanager"`)
		fail(w, 401, "invalid_webhook_token", "Credencial do webhook inválida.")
		return
	}
	select {
	case i.slots <- struct{}{}:
		defer func() { <-i.slots }()
	default:
		w.Header().Set("Retry-After", "2")
		fail(w, 503, "webhook_busy", "Ingestão ocupada. Tente novamente.")
		return
	}
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		i.reportFailure(r.Context(), "unsupported_media_type")
		fail(w, 415, "unsupported_media_type", "Envie um payload JSON do Alertmanager.")
		return
	}
	var n incidents.Notification
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256<<10))
	if err = decoder.Decode(&n); err == nil {
		err = decoder.Decode(new(any))
		if err == io.EOF {
			err = nil
		} else if err == nil {
			err = incidents.ErrInvalid
		}
	}
	var size *http.MaxBytesError
	if errors.As(err, &size) {
		i.reportFailure(r.Context(), "payload_too_large")
		fail(w, 413, "payload_too_large", "O webhook aceita até 256 KiB por envio.")
		return
	}
	if err != nil {
		i.reportFailure(r.Context(), "invalid_notification")
		fail(w, 400, "invalid_notification", "Payload Alertmanager inválido.")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 7*time.Second)
	defer cancel()
	i.ingest(w, ctx, n, false)
}

func (i incidentAPI) ingest(w http.ResponseWriter, ctx context.Context, n incidents.Notification, test bool) {
	if n.Normalize() != nil {
		if !test {
			i.reportFailure(ctx, "invalid_notification")
		}
		fail(w, 400, "invalid_notification", "Envie uma notificação Alertmanager v4 com até 100 alertas válidos.")
		return
	}
	result, err := i.store.IngestAlerts(ctx, n, test)
	if err != nil {
		if !test {
			i.reportFailure(ctx, "database_unavailable")
		}
		i.storeError(w, err)
		return
	}
	respond(w, 200, result)
}

func (i incidentAPI) test(w http.ResponseWriter, r *http.Request, _ auth.User) {
	if i.token == "" {
		fail(w, 503, "webhook_disabled", "Configure OPSWATCH_ALERTMANAGER_TOKEN antes de executar o teste.")
		return
	}
	unique, _ := auth.NewToken()
	now := time.Now()
	i.ingest(w, r.Context(), incidents.Notification{Version: "4", Status: "resolved", Alerts: []incidents.Incoming{{
		Status: "resolved", Fingerprint: unique, StartsAt: now.Add(-time.Second), EndsAt: now,
		Labels:      map[string]string{"alertname": "OpsWatchIngestionTest", "severity": "info"},
		Annotations: map[string]string{"summary": "Evento controlado de teste de ingestão."},
	}}}, true)
}

func (i incidentAPI) storeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, incidents.ErrNotFound):
		fail(w, 404, "not_found", "Recurso não encontrado.")
	case errors.Is(err, incidents.ErrTransition):
		fail(w, 409, "invalid_transition", "A transição não é permitida no estado atual ou ainda existem alertas ativos.")
	case errors.Is(err, incidents.ErrGroup):
		fail(w, 409, "open_group", "Já existe um incidente mais recente aberto neste grupo.")
	case errors.Is(err, incidents.ErrAssignee):
		fail(w, 422, "invalid_assignee", "Escolha um membro ou administrador ativo.")
	case errors.Is(err, incidents.ErrMapping):
		fail(w, 422, "invalid_mapping", "Selecione um serviço ativo para cada mapeamento.")
	case errors.Is(err, incidents.ErrLinked):
		fail(w, 409, "already_linked", "O alerta já está associado a outro serviço.")
	default:
		unavailable(w, i.logger, "incident_engine")
	}
}

func cursor(w http.ResponseWriter, r *http.Request) (int64, bool) {
	raw := r.URL.Query().Get("before")
	if raw == "" {
		return math.MaxInt64, true
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value < 1 {
		fail(w, 400, "invalid_cursor", "Cursor de paginação inválido.")
		return 0, false
	}
	return value, true
}

func page[T any](w http.ResponseWriter, items []T, id func(T) int64) {
	if items == nil {
		items = []T{}
	}
	var next *int64
	if len(items) > 50 {
		items = items[:50]
		last := id(items[49])
		next = &last
	}
	respond(w, 200, map[string]any{"items": items, "nextBefore": next})
}

func (i incidentAPI) alerts(w http.ResponseWriter, r *http.Request) {
	before, ok := cursor(w, r)
	if !ok {
		return
	}
	var incident int64
	if raw := r.URL.Query().Get("incidentId"); raw != "" {
		var err error
		incident, err = strconv.ParseInt(raw, 10, 64)
		if err != nil || incident <= 0 {
			fail(w, 400, "invalid_incident", "Identificador do incidente inválido.")
			return
		}
	}
	items, err := i.store.Alerts(r.Context(), before, incident, r.URL.Query().Get("unlinked") == "true")
	if err != nil {
		i.storeError(w, err)
		return
	}
	page(w, items, func(item incidents.Alert) int64 { return item.ID })
}

func (i incidentAPI) alert(w http.ResponseWriter, r *http.Request) {
	id, ok := resourceID(w, r)
	if !ok {
		return
	}
	item, err := i.store.Alert(r.Context(), id)
	if err != nil {
		i.storeError(w, err)
		return
	}
	respond(w, 200, item)
}

func (i incidentAPI) incidents(w http.ResponseWriter, r *http.Request) {
	before, ok := cursor(w, r)
	if !ok {
		return
	}
	items, err := i.store.Incidents(r.Context(), before)
	if err != nil {
		i.storeError(w, err)
		return
	}
	page(w, items, func(item incidents.Incident) int64 { return item.ID })
}

func (i incidentAPI) incident(w http.ResponseWriter, r *http.Request) {
	id, ok := resourceID(w, r)
	if !ok {
		return
	}
	item, err := i.store.Incident(r.Context(), id)
	if err != nil {
		i.storeError(w, err)
		return
	}
	respond(w, 200, struct {
		incidents.Incident
		Allowed []string `json:"allowedStatuses"`
	}{item, incidents.NextStatuses(item.Status, item.Active)})
}

func (i incidentAPI) timeline(w http.ResponseWriter, r *http.Request) {
	id, ok := resourceID(w, r)
	if !ok {
		return
	}
	before, ok := cursor(w, r)
	if !ok {
		return
	}
	items, err := i.store.IncidentHistory(r.Context(), id, before)
	if err != nil {
		i.storeError(w, err)
		return
	}
	page(w, items, func(item incidents.Event) int64 { return item.ID })
}

func (i incidentAPI) assignees(w http.ResponseWriter, r *http.Request) {
	items, err := i.store.IncidentAssignees(r.Context())
	if err != nil {
		i.storeError(w, err)
		return
	}
	if items == nil {
		items = []incidents.Assignee{}
	}
	respond(w, 200, items)
}

func (i incidentAPI) settings(w http.ResponseWriter, r *http.Request) {
	settings, err := i.store.AlertSettings(r.Context())
	if err != nil {
		i.storeError(w, err)
		return
	}
	respond(w, 200, struct {
		incidents.Settings
		Enabled bool   `json:"enabled"`
		URL     string `json:"url"`
	}{settings, i.token != "", alertWebhookPath})
}

func (i incidentAPI) saveSettings(w http.ResponseWriter, r *http.Request, _ auth.User) {
	var settings incidents.Settings
	if !boundedInput(w, r, &settings, 64<<10) {
		return
	}
	if !settings.Valid() {
		fail(w, 422, "invalid_settings", "Revise os nomes dos labels, o agrupamento e os mapeamentos.")
		return
	}
	if settings.GroupBy == nil {
		settings.GroupBy = []string{}
	}
	i.changed(w, i.store.SaveAlertSettings(r.Context(), settings))
}

func (i incidentAPI) status(w http.ResponseWriter, r *http.Request, user auth.User) {
	id, ok := resourceID(w, r)
	if !ok {
		return
	}
	var change struct {
		Status string `json:"status"`
	}
	if !input(w, r, &change) {
		return
	}
	switch change.Status {
	case incidents.Triggered, incidents.Investigating, incidents.Mitigated, incidents.Resolved, incidents.Closed:
	default:
		fail(w, 422, "invalid_status", "Selecione um status válido.")
		return
	}
	i.changed(w, i.store.UpdateIncidentStatus(r.Context(), id, user.ID, change.Status))
}

func (i incidentAPI) assign(w http.ResponseWriter, r *http.Request, user auth.User) {
	id, ok := resourceID(w, r)
	if !ok {
		return
	}
	var change struct {
		Assignee json.RawMessage `json:"assigneeId"`
	}
	if !input(w, r, &change) {
		return
	}
	var assignee *int64
	if len(change.Assignee) == 0 || json.Unmarshal(change.Assignee, &assignee) != nil || (assignee != nil && *assignee <= 0) {
		fail(w, 422, "invalid_assignee", "Informe um responsável ou selecione Sem responsável.")
		return
	}
	i.changed(w, i.store.AssignIncident(r.Context(), id, user.ID, assignee))
}

func (i incidentAPI) note(w http.ResponseWriter, r *http.Request, user auth.User) {
	id, ok := resourceID(w, r)
	if !ok {
		return
	}
	var change struct {
		Note string `json:"note"`
	}
	if !input(w, r, &change) {
		return
	}
	note := strings.TrimSpace(change.Note)
	if !requiredText(note, 4000) {
		fail(w, 422, "invalid_note", "Informe uma nota de até 4000 bytes.")
		return
	}
	i.changed(w, i.store.AddIncidentNote(r.Context(), id, user.ID, note))
}

func (i incidentAPI) changed(w http.ResponseWriter, err error) {
	if err != nil {
		i.storeError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(204)
}

func (i incidentAPI) reportFailure(ctx context.Context, code string) {
	ctx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()
	if err := i.store.RecordWebhookFailure(ctx, code); err != nil {
		i.logger.Warn("webhook diagnostics unavailable", "code", code)
	}
}

func (i incidentAPI) diagnostics(w http.ResponseWriter, r *http.Request) {
	d, err := i.store.WebhookDiagnostics(r.Context())
	if err != nil {
		i.storeError(w, err)
		return
	}
	respond(w, 200, d)
}

func (i incidentAPI) link(w http.ResponseWriter, r *http.Request, user auth.User) {
	id, ok := resourceID(w, r)
	if !ok {
		return
	}
	var choice struct {
		ServiceID *int64 `json:"serviceId"`
	}
	if !input(w, r, &choice) {
		return
	}
	if choice.ServiceID != nil && *choice.ServiceID <= 0 {
		fail(w, 422, "invalid_mapping", "Selecione um serviço ativo.")
		return
	}
	alert, err := i.store.LinkAlert(r.Context(), id, user.ID, choice.ServiceID)
	if err != nil {
		i.storeError(w, err)
		return
	}
	respond(w, 200, alert)
}
