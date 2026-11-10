package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/andredeomondes/OpsWatch-AI/backend/internal/auth"
	"github.com/andredeomondes/OpsWatch-AI/backend/internal/incidents"
	"github.com/andredeomondes/OpsWatch-AI/backend/internal/operations"
)

type operationsStore interface {
	RetentionPolicy(context.Context) (operations.Policy, error)
	SaveRetentionPolicy(context.Context, int64, operations.Policy) error
	RetentionAudit(context.Context, int64) ([]operations.Audit, error)
	Notifications(context.Context, int64, int64) ([]operations.Notification, error)
	MarkNotificationRead(context.Context, int64, int64) error
}

type operationsAPI struct {
	store  operationsStore
	logger *slog.Logger
}

func (o operationsAPI) register(mux *http.ServeMux, a authentication) {
	mux.HandleFunc("GET /api/settings/retention", a.protected(bounded(o.policy), auth.Administrator))
	mux.HandleFunc("GET /api/settings/retention/audit", a.protected(bounded(o.audit), auth.Administrator))
	mux.HandleFunc("PUT /api/settings/retention", a.mutation(a.protected(o.save, auth.Administrator), false))
	readers := []auth.Role{auth.Administrator, auth.Member, auth.Viewer}
	mux.HandleFunc("GET /api/notifications", a.protected(o.notifications, readers...))
	mux.HandleFunc("PUT /api/notifications/{id}/read", a.mutation(a.protected(o.read, readers...), false))
}

func (o operationsAPI) policy(w http.ResponseWriter, r *http.Request) {
	p, err := o.store.RetentionPolicy(r.Context())
	if err != nil {
		unavailable(w, o.logger, "retention_policy")
		return
	}
	respond(w, 200, p)
}

func (o operationsAPI) save(w http.ResponseWriter, r *http.Request, user auth.User) {
	var patch struct {
		Enabled          *bool `json:"enabled"`
		AlertDays        *int  `json:"alertDays"`
		DeliveryDays     *int  `json:"deliveryDays"`
		NotificationDays *int  `json:"notificationDays"`
	}
	if !input(w, r, &patch) {
		return
	}
	if patch.Enabled == nil || patch.AlertDays == nil || patch.DeliveryDays == nil || patch.NotificationDays == nil {
		fail(w, 422, "invalid_policy", "Informe todos os campos da política de retenção.")
		return
	}
	policy := operations.Policy{Enabled: *patch.Enabled, AlertDays: *patch.AlertDays, DeliveryDays: *patch.DeliveryDays, NotificationDays: *patch.NotificationDays}
	if !policy.Valid() {
		fail(w, 422, "invalid_policy", "Use 0 para preservar ou um prazo entre 7 e 3650 dias.")
		return
	}
	if err := o.store.SaveRetentionPolicy(r.Context(), user.ID, policy); err != nil {
		unavailable(w, o.logger, "retention_policy")
		return
	}
	respond(w, 200, policy)
}

func (o operationsAPI) audit(w http.ResponseWriter, r *http.Request) {
	before, ok := cursor(w, r)
	if !ok {
		return
	}
	items, err := o.store.RetentionAudit(r.Context(), before)
	if err != nil {
		unavailable(w, o.logger, "retention_audit")
		return
	}
	page(w, items, func(item operations.Audit) int64 { return item.ID })
}

func (o operationsAPI) notifications(w http.ResponseWriter, r *http.Request, user auth.User) {
	before, ok := cursor(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	items, err := o.store.Notifications(ctx, user.ID, before)
	if err != nil {
		unavailable(w, o.logger, "notifications")
		return
	}
	page(w, items, func(item operations.Notification) int64 { return item.ID })
}

func (o operationsAPI) read(w http.ResponseWriter, r *http.Request, user auth.User) {
	id, ok := resourceID(w, r)
	if !ok {
		return
	}
	err := o.store.MarkNotificationRead(r.Context(), user.ID, id)
	if errors.Is(err, incidents.ErrNotFound) {
		fail(w, 404, "not_found", "Notificação não encontrada.")
		return
	}
	if err != nil {
		unavailable(w, o.logger, "notification_read")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(204)
}
