package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/andredeomondes/OpsWatch-AI/backend/internal/auth"
	"github.com/andredeomondes/OpsWatch-AI/backend/internal/telemetry"
)

type catalogStore interface {
	IntegrationFailure(context.Context, int64, string) error
	Sources(context.Context) ([]telemetry.Source, error)
	Source(context.Context, int64) (telemetry.Source, error)
	SaveSource(context.Context, telemetry.Source) (telemetry.Source, error)
	Services(context.Context) ([]telemetry.Service, error)
	Service(context.Context, int64) (telemetry.Service, error)
	SaveService(context.Context, telemetry.Service) (telemetry.Service, error)
	ArchiveService(context.Context, int64, bool) error
}

type catalog struct {
	store  catalogStore
	client *telemetry.Client
	logger *slog.Logger
}

func (c catalog) register(mux *http.ServeMux, a authentication) {
	read := func(pattern string, handler http.HandlerFunc) {
		mux.HandleFunc(pattern, a.protected(bounded(handler), auth.Administrator, auth.Member, auth.Viewer))
	}
	write := func(pattern string, handler http.HandlerFunc) {
		mux.HandleFunc(pattern, a.mutation(a.protected(bounded(handler), auth.Administrator), false))
	}
	read("GET /api/sources", c.sources)
	read("GET /api/sources/{id}", c.source)
	write("POST /api/sources", c.saveSource)
	write("PUT /api/sources/{id}", c.saveSource)
	write("POST /api/sources/{id}/test", c.testSource)
	write("POST /api/sources/{id}/preview", c.previewSource)
	read("GET /api/services", c.services)
	read("GET /api/services/{id}", c.service)
	write("POST /api/services", c.saveService)
	write("PUT /api/services/{id}", c.saveService)
	write("PUT /api/services/{id}/archive", c.archive)
	read("GET /api/services/{id}/telemetry", c.telemetry)
}

func bounded(handler http.HandlerFunc) func(http.ResponseWriter, *http.Request, auth.User) {
	return func(w http.ResponseWriter, r *http.Request, _ auth.User) {
		ctx, cancel := context.WithTimeout(r.Context(), 7*time.Second)
		defer cancel()
		handler(w, r.WithContext(ctx))
	}
}

func input(w http.ResponseWriter, r *http.Request, value any) bool {
	return boundedInput(w, r, value, 8192)
}

func boundedInput(w http.ResponseWriter, r *http.Request, value any, limit int64) bool {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		fail(w, 415, "unsupported_media_type", "Envie os dados em JSON.")
		return false
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
	decoder.DisallowUnknownFields()
	if decoder.Decode(value) != nil || decoder.Decode(new(any)) != io.EOF {
		fail(w, 400, "invalid_input", "Revise os dados enviados.")
		return false
	}
	return true
}

func resourceID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		fail(w, 404, "not_found", "Recurso não encontrado.")
		return 0, false
	}
	return id, true
}

func (c catalog) storeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, telemetry.ErrNotFound):
		fail(w, 404, "not_found", "Recurso não encontrado.")
	case errors.Is(err, telemetry.ErrBinding):
		fail(w, 422, "invalid_binding", "Selecione uma fonte existente do tipo indicado.")
	case errors.Is(err, telemetry.ErrConflict):
		fail(w, 409, "already_exists", "Já existe um registro com esses dados.")
	default:
		unavailable(w, c.logger, "observability_catalog")
	}
}

func (c catalog) sources(w http.ResponseWriter, r *http.Request) {
	items, err := c.store.Sources(r.Context())
	if err != nil {
		c.storeError(w, err)
		return
	}
	if items == nil {
		items = []telemetry.Source{}
	}
	respond(w, 200, items)
}

func (c catalog) source(w http.ResponseWriter, r *http.Request) {
	id, ok := resourceID(w, r)
	if !ok {
		return
	}
	item, err := c.store.Source(r.Context(), id)
	if err != nil {
		c.storeError(w, err)
		return
	}
	respond(w, 200, item)
}

func (c catalog) saveSource(w http.ResponseWriter, r *http.Request) {
	var item telemetry.Source
	if !input(w, r, &item) {
		return
	}
	item.ID = 0
	code := 201
	if r.Method == http.MethodPut {
		id, ok := resourceID(w, r)
		if !ok {
			return
		}
		previous, err := c.store.Source(r.Context(), id)
		if err != nil {
			c.storeError(w, err)
			return
		}
		if item.Kind != previous.Kind {
			fail(w, 422, "invalid_kind", "O tipo da fonte é fixo após o cadastro.")
			return
		}
		item.ID, code = id, 200
	}
	item.Name = strings.TrimSpace(item.Name)
	if !requiredText(item.Name, 120) || (item.Kind != telemetry.Prometheus && item.Kind != telemetry.Loki) ||
		item.TimeoutSeconds < 1 || item.TimeoutSeconds > 5 {
		fail(w, 422, "invalid_source", "Informe nome, tipo e timeout entre 1 e 5 segundos.")
		return
	}
	endpoint, err := c.client.Endpoint(strings.TrimSpace(item.Endpoint))
	if err != nil {
		providerError(w, err)
		return
	}
	item.Endpoint = endpoint
	item, err = c.store.SaveSource(r.Context(), item)
	if err != nil {
		c.storeError(w, err)
		return
	}
	respond(w, code, item)
}

func (c catalog) testSource(w http.ResponseWriter, r *http.Request) {
	id, ok := resourceID(w, r)
	if !ok {
		return
	}
	item, err := c.store.Source(r.Context(), id)
	if err != nil {
		c.storeError(w, err)
		return
	}
	started := time.Now()
	if err := c.client.Test(r.Context(), item); err != nil {
		c.reportProvider(r.Context(), item.ID, err)
		providerError(w, err)
		return
	}
	respond(w, 200, map[string]any{"status": "connected", "durationMs": time.Since(started).Milliseconds()})
}

func (c catalog) previewSource(w http.ResponseWriter, r *http.Request) {
	id, ok := resourceID(w, r)
	if !ok {
		return
	}
	var filter struct {
		LabelName  string `json:"labelName"`
		LabelValue string `json:"labelValue"`
	}
	if !input(w, r, &filter) {
		return
	}
	item, err := c.store.Source(r.Context(), id)
	if err != nil {
		c.storeError(w, err)
		return
	}
	if !item.Enabled {
		fail(w, 422, "source_disabled", "Ative a fonte para consultar a prévia.")
		return
	}
	ctx, now := r.Context(), time.Now()
	if filter.LabelName == "" && filter.LabelValue == "" {
		names, err := c.client.PreviewNames(ctx, item, now)
		if err != nil {
			providerError(w, err)
			return
		}
		respond(w, 200, map[string]any{"names": names, "logs": []telemetry.Log{}})
		return
	}
	binding := telemetry.Binding{SourceID: id, Kind: item.Kind, LabelName: filter.LabelName, LabelValue: filter.LabelValue}
	if item.Kind != telemetry.Loki || !telemetry.ValidBinding(binding) {
		fail(w, 422, "invalid_binding", "Para ver logs, informe o nome e o valor exatos de um label do Loki.")
		return
	}
	logs, err := c.client.PreviewLogs(ctx, item, binding, now)
	if err != nil {
		providerError(w, err)
		return
	}
	respond(w, 200, map[string]any{"names": []string{}, "logs": logs})
}

func (c catalog) services(w http.ResponseWriter, r *http.Request) {
	items, err := c.store.Services(r.Context())
	if err != nil {
		c.storeError(w, err)
		return
	}
	if items == nil {
		items = []telemetry.Service{}
	}
	respond(w, 200, items)
}

func (c catalog) service(w http.ResponseWriter, r *http.Request) {
	item, ok := c.getService(w, r)
	if ok {
		respond(w, 200, item)
	}
}

func (c catalog) getService(w http.ResponseWriter, r *http.Request) (telemetry.Service, bool) {
	id, ok := resourceID(w, r)
	if !ok {
		return telemetry.Service{}, false
	}
	item, err := c.store.Service(r.Context(), id)
	if err != nil {
		c.storeError(w, err)
		return item, false
	}
	return item, true
}

func requiredText(value string, maxBytes int) bool {
	return value != "" && len(value) <= maxBytes && !strings.ContainsRune(value, 0)
}

func (c catalog) saveService(w http.ResponseWriter, r *http.Request) {
	var item telemetry.Service
	if !input(w, r, &item) {
		return
	}
	item.ID, item.Archived = 0, false
	code := 201
	if r.Method == http.MethodPut {
		id, ok := resourceID(w, r)
		if !ok {
			return
		}
		item.ID, code = id, 200
	}
	item.Name = strings.TrimSpace(item.Name)
	item.Environment = strings.TrimSpace(item.Environment)
	item.Description = strings.TrimSpace(item.Description)
	if !requiredText(item.Name, 120) || !requiredText(item.Environment, 80) || len(item.Description) > 1000 ||
		strings.ContainsRune(item.Description, 0) || len(item.Bindings) > 2 {
		fail(w, 422, "invalid_service", "Revise o nome, ambiente, descrição e vínculos do serviço.")
		return
	}
	if item.Bindings == nil {
		item.Bindings = []telemetry.Binding{}
	}
	seen := map[string]bool{}
	for _, binding := range item.Bindings {
		if seen[binding.Kind] || !telemetry.ValidBinding(binding) {
			fail(w, 422, "invalid_binding", "Informe um label válido, seu valor e, para Prometheus, o nome da métrica.")
			return
		}
		seen[binding.Kind] = true
	}
	item, err := c.store.SaveService(r.Context(), item)
	if err != nil {
		c.storeError(w, err)
		return
	}
	respond(w, code, item)
}

func (c catalog) archive(w http.ResponseWriter, r *http.Request) {
	id, ok := resourceID(w, r)
	if !ok {
		return
	}
	var state struct {
		Archived *bool `json:"archived"`
	}
	if !input(w, r, &state) {
		return
	}
	if state.Archived == nil {
		fail(w, 422, "invalid_input", "Informe o estado de arquivamento.")
		return
	}
	if err := c.store.ArchiveService(r.Context(), id, *state.Archived); err != nil {
		c.storeError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(204)
}

func (c catalog) telemetry(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	kind := query.Get("kind")
	duration := map[string]time.Duration{"15m": 15 * time.Minute, "1h": time.Hour, "6h": 6 * time.Hour, "24h": 24 * time.Hour}[query.Get("range")]
	if duration == 0 || (kind != telemetry.Prometheus && kind != telemetry.Loki) {
		fail(w, 400, "invalid_range", "Selecione o provedor e um período entre 15 minutos e 24 horas.")
		return
	}
	item, ok := c.getService(w, r)
	if !ok {
		return
	}
	if item.Archived {
		fail(w, 409, "archived", "Reative o serviço para consultar telemetria.")
		return
	}
	for _, binding := range item.Bindings {
		if binding.Kind != kind {
			continue
		}
		source, err := c.store.Source(r.Context(), binding.SourceID)
		if err != nil {
			c.storeError(w, err)
			return
		}
		if !source.Enabled {
			fail(w, 409, "source_disabled", "A fonte vinculada está desativada.")
			return
		}
		end := time.Now()
		start := end.Add(-duration)
		if kind == telemetry.Prometheus {
			points, err := c.client.Metrics(r.Context(), source, binding, start, end)
			if err != nil {
				c.reportProvider(r.Context(), source.ID, err)
				providerError(w, err)
				return
			}
			respond(w, 200, map[string]any{"points": points, "metric": binding.MetricName})
		} else {
			logs, err := c.client.Logs(r.Context(), source, binding, start, end)
			if err != nil {
				c.reportProvider(r.Context(), source.ID, err)
				providerError(w, err)
				return
			}
			respond(w, 200, map[string]any{"logs": logs, "limitReached": len(logs) >= telemetry.LogLimit})
		}
		return
	}
	fail(w, 404, "source_not_linked", "Vincule uma fonte para consultar este tipo de telemetria.")
}

func (c catalog) reportProvider(ctx context.Context, sourceID int64, err error) {
	if ctx.Err() != nil {
		return
	}
	for _, known := range []error{telemetry.ErrCredentials, telemetry.ErrConnection, telemetry.ErrTimeout, telemetry.ErrUpstream, telemetry.ErrResponse} {
		if !errors.Is(err, known) {
			continue
		}
		ctx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
		defer cancel()
		if err := c.store.IntegrationFailure(ctx, sourceID, known.Error()); err != nil {
			c.logger.Warn("integration notification unavailable")
		}
		return
	}
}

func providerError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, telemetry.ErrEndpoint):
		fail(w, 422, "endpoint_not_allowed", "O endereço ou destino de rede não está autorizado. Revise OPSWATCH_SOURCE_TARGETS.")
	case errors.Is(err, telemetry.ErrTimeout):
		fail(w, 504, "source_timeout", "A fonte não respondeu no tempo configurado.")
	case errors.Is(err, telemetry.ErrCredentials):
		fail(w, 502, "source_credentials", "A fonte recusou a autenticação. Revise as credenciais no servidor.")
	case errors.Is(err, telemetry.ErrConnection):
		fail(w, 502, "source_unreachable", "Não foi possível conectar. Revise o endereço, a rede e o certificado TLS.")
	case errors.Is(err, telemetry.ErrLimit):
		fail(w, 502, "source_limit", "A resposta excedeu o limite. Use um período menor ou um label mais específico.")
	case errors.Is(err, telemetry.ErrResponse):
		fail(w, 502, "source_response", "A fonte retornou um formato inesperado. Confira o tipo e a URL base.")
	case errors.Is(err, telemetry.ErrBusy):
		fail(w, 503, "source_busy", "Há consultas demais em andamento. Tente novamente em instantes.")
	default:
		fail(w, 502, "source_rejected", "A fonte recusou a consulta. Confira a URL base e a configuração.")
	}
}
