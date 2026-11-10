package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/andredeomondes/OpsWatch-AI/backend/internal/ai"
	"github.com/andredeomondes/OpsWatch-AI/backend/internal/auth"
	"github.com/andredeomondes/OpsWatch-AI/backend/internal/investigator"
)

type investigationStore interface {
	AIAttempts(context.Context, int64, int64) ([]ai.Attempt, error)
	AIReport(context.Context, int64) (json.RawMessage, error)
	CreateInvestigation(context.Context, int64, int64) (int64, bool, error)
	ChangeInvestigation(context.Context, int64, int64, bool) error
	Investigations(context.Context, int64, int64) ([]investigator.Investigation, error)
	Investigation(context.Context, int64) (investigator.Investigation, error)
	InvestigationProgress(context.Context, int64) ([]investigator.Checkpoint, error)
	InvestigationEvents(context.Context, int64, int64) ([]investigator.Event, error)
	InvestigationEvidence(context.Context, int64) ([]investigator.Evidence, error)
	InvestigationPrivacy(context.Context) (investigator.Privacy, error)
	SaveInvestigationPrivacy(context.Context, int64, investigator.Privacy) error
	InvestigationPrivacyEvents(context.Context, int64) ([]investigator.PrivacyEvent, error)
}

type investigationAPI struct {
	store  investigationStore
	logger *slog.Logger
}

func (i investigationAPI) register(mux *http.ServeMux, a authentication) {
	read := func(pattern string, handler http.HandlerFunc) {
		mux.HandleFunc(pattern, a.protected(bounded(handler), auth.Administrator, auth.Member, auth.Viewer))
	}
	write := func(pattern string, handler func(http.ResponseWriter, *http.Request, auth.User), roles ...auth.Role) {
		mux.HandleFunc(pattern, a.mutation(a.protected(handler, roles...), false))
	}
	operators := []auth.Role{auth.Administrator, auth.Member}
	read("GET /api/investigations", i.list)
	read("GET /api/investigations/{id}", i.detail)
	read("GET /api/investigations/{id}/progress", i.progress)
	read("GET /api/investigations/{id}/events", i.events)
	read("GET /api/investigations/{id}/evidence", i.evidence)
	read("GET /api/investigations/{id}/analysis", i.analysis)
	write("POST /api/investigations", i.create, operators...)
	write("POST /api/investigations/{id}/cancel", i.change(false), operators...)
	write("POST /api/investigations/{id}/resume", i.change(true), operators...)
	mux.HandleFunc("GET /api/investigations/privacy", a.protected(bounded(i.privacy), auth.Administrator))
	mux.HandleFunc("GET /api/investigations/privacy/audit", a.protected(bounded(i.privacyAudit), auth.Administrator))
	write("PUT /api/investigations/privacy", i.savePrivacy, auth.Administrator)
}

func (i investigationAPI) analysis(w http.ResponseWriter, r *http.Request) {
	item, ok := i.get(w, r)
	if !ok {
		return
	}
	report, err := i.store.AIReport(r.Context(), item.ID)
	if err != nil {
		i.failure(w, err)
		return
	}
	attempts, err := i.store.AIAttempts(r.Context(), item.ID, 9223372036854775807)
	if err != nil {
		i.failure(w, err)
		return
	}
	if attempts == nil {
		attempts = []ai.Attempt{}
	}
	respond(w, 200, map[string]any{"report": report, "attempts": attempts})
}

func (i investigationAPI) failure(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, investigator.ErrNotFound):
		fail(w, 404, "not_found", "Incidente ou investigação não encontrado.")
	case errors.Is(err, investigator.ErrState):
		fail(w, 409, "invalid_transition", "A ação não é permitida no estado atual ou existe outra investigação ativa.")
	default:
		unavailable(w, i.logger, "investigations")
	}
}

func (i investigationAPI) list(w http.ResponseWriter, r *http.Request) {
	before, ok := cursor(w, r)
	if !ok {
		return
	}
	var incidentID int64
	if value := r.URL.Query().Get("incidentId"); value != "" {
		var err error
		incidentID, err = strconv.ParseInt(value, 10, 64)
		if err != nil || incidentID < 1 {
			fail(w, 400, "invalid_incident", "Identificador do incidente inválido.")
			return
		}
	}
	items, err := i.store.Investigations(r.Context(), before, incidentID)
	if err != nil {
		i.failure(w, err)
		return
	}
	page(w, items, func(item investigator.Investigation) int64 { return item.ID })
}

func (i investigationAPI) get(w http.ResponseWriter, r *http.Request) (investigator.Investigation, bool) {
	id, ok := resourceID(w, r)
	if !ok {
		return investigator.Investigation{}, false
	}
	item, err := i.store.Investigation(r.Context(), id)
	if err != nil {
		i.failure(w, err)
		return item, false
	}
	return item, true
}

func (i investigationAPI) detail(w http.ResponseWriter, r *http.Request) {
	item, ok := i.get(w, r)
	if ok {
		respond(w, 200, item)
	}
}

func (i investigationAPI) progress(w http.ResponseWriter, r *http.Request) {
	item, ok := i.get(w, r)
	if !ok {
		return
	}
	checkpoints, err := i.store.InvestigationProgress(r.Context(), item.ID)
	if err != nil {
		i.failure(w, err)
		return
	}
	if checkpoints == nil {
		checkpoints = []investigator.Checkpoint{}
	}
	respond(w, 200, checkpoints)
}

func (i investigationAPI) evidence(w http.ResponseWriter, r *http.Request) {
	item, ok := i.get(w, r)
	if !ok {
		return
	}
	evidence, err := i.store.InvestigationEvidence(r.Context(), item.ID)
	if err != nil {
		i.failure(w, err)
		return
	}
	if evidence == nil {
		evidence = []investigator.Evidence{}
	}
	respond(w, 200, evidence)
}

func (i investigationAPI) events(w http.ResponseWriter, r *http.Request) {
	item, ok := i.get(w, r)
	if !ok {
		return
	}
	before, ok := cursor(w, r)
	if !ok {
		return
	}
	events, err := i.store.InvestigationEvents(r.Context(), item.ID, before)
	if err != nil {
		i.failure(w, err)
		return
	}
	page(w, events, func(event investigator.Event) int64 { return event.ID })
}

func (i investigationAPI) create(w http.ResponseWriter, r *http.Request, user auth.User) {
	var body struct {
		IncidentID int64 `json:"incidentId"`
	}
	if !input(w, r, &body) {
		return
	}
	if body.IncidentID < 1 {
		fail(w, 422, "invalid_incident", "Selecione um incidente.")
		return
	}
	id, created, err := i.store.CreateInvestigation(r.Context(), body.IncidentID, user.ID)
	if err != nil {
		i.failure(w, err)
		return
	}
	status := 200
	if created {
		status = 201
	}
	respond(w, status, map[string]int64{"id": id})
}

func (i investigationAPI) change(resume bool) func(http.ResponseWriter, *http.Request, auth.User) {
	return func(w http.ResponseWriter, r *http.Request, user auth.User) {
		id, ok := resourceID(w, r)
		if !ok {
			return
		}
		if err := i.store.ChangeInvestigation(r.Context(), id, user.ID, resume); err != nil {
			i.failure(w, err)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(204)
	}
}

func (i investigationAPI) privacy(w http.ResponseWriter, r *http.Request) {
	policy, err := i.store.InvestigationPrivacy(r.Context())
	if err != nil {
		i.failure(w, err)
		return
	}
	respond(w, 200, policy)
}

func (i investigationAPI) savePrivacy(w http.ResponseWriter, r *http.Request, user auth.User) {
	var body struct {
		LocalOnly     *bool `json:"localOnly"`
		AllowExternal *bool `json:"allowExternal"`
	}
	if !input(w, r, &body) {
		return
	}
	if body.LocalOnly == nil || body.AllowExternal == nil || (*body.LocalOnly && *body.AllowExternal) {
		fail(w, 422, "invalid_privacy_policy", "Selecione uma política de compartilhamento válida.")
		return
	}
	policy := investigator.Privacy{LocalOnly: *body.LocalOnly, AllowExternal: *body.AllowExternal}
	if err := i.store.SaveInvestigationPrivacy(r.Context(), user.ID, policy); err != nil {
		i.failure(w, err)
		return
	}
	respond(w, 200, policy)
}

func (i investigationAPI) privacyAudit(w http.ResponseWriter, r *http.Request) {
	before, ok := cursor(w, r)
	if !ok {
		return
	}
	items, err := i.store.InvestigationPrivacyEvents(r.Context(), before)
	if err != nil {
		i.failure(w, err)
		return
	}
	page(w, items, func(item investigator.PrivacyEvent) int64 { return item.ID })
}
