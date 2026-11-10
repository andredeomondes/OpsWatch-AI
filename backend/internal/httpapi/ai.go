package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/andredeomondes/OpsWatch-AI/backend/internal/ai"
	"github.com/andredeomondes/OpsWatch-AI/backend/internal/auth"
	"github.com/andredeomondes/OpsWatch-AI/backend/internal/investigator"
)

type aiStore interface {
	AIProviders(context.Context) ([]ai.Provider, error)
	AIProvider(context.Context, int64) (ai.Provider, error)
	SaveAIProvider(context.Context, ai.Provider, bool) (ai.Provider, error)
	VerifyAIProvider(context.Context, ai.Provider, ai.Model) error
	AISettings(context.Context) (ai.Settings, error)
	SaveAISettings(context.Context, ai.Settings) error
	AIAttempts(context.Context, int64, int64) ([]ai.Attempt, error)
	AIReport(context.Context, int64) (json.RawMessage, error)
}

type aiAPI struct {
	store   aiStore
	privacy interface {
		InvestigationPrivacy(context.Context) (investigator.Privacy, error)
	}
	client *ai.Client
	logger *slog.Logger
}

func (a aiAPI) register(mux *http.ServeMux, access authentication) {
	read := func(pattern string, handler http.HandlerFunc) {
		mux.HandleFunc(pattern, access.protected(bounded(handler), auth.Administrator))
	}
	write := func(pattern string, handler http.HandlerFunc) {
		mux.HandleFunc(pattern, access.mutation(access.protected(bounded(handler), auth.Administrator), false))
	}
	read("GET /api/ai/providers", a.providers)
	read("GET /api/ai/settings", a.settings)
	read("GET /api/ai/attempts", a.attempts)
	write("POST /api/ai/providers", a.saveProvider)
	write("PUT /api/ai/providers/{id}", a.saveProvider)
	write("PUT /api/ai/settings", a.saveSettings)
	write("POST /api/ai/providers/{id}/models", a.verify(false))
	write("POST /api/ai/providers/{id}/test", a.verify(true))
}

func (a aiAPI) failure(w http.ResponseWriter, err error) {
	var failure ai.Failure
	switch {
	case errors.As(err, &failure):
		status, message := 422, "O provedor ou modelo não oferece a compatibilidade necessária. Revise a configuração."
		switch failure.Code {
		case "rate_limited":
			status, message = 429, "O provedor atingiu um limite ou cota. Aguarde e tente novamente."
		case "invalid_key":
			message = "O provedor recusou a credencial. Revise a chave."
		case "timeout", "network", "upstream_unavailable":
			status, message = 502, "O provedor está indisponível ou não respondeu a tempo."
		case "key_unavailable":
			message = "A chave de criptografia do servidor está ausente ou foi alterada."
		}
		fail(w, status, failure.Code, message)
	case errors.Is(err, ai.ErrInvalid):
		fail(w, 422, "invalid_ai_settings", "Revise os dados, o destino permitido e se a rota já existe.")
	case errors.Is(err, ai.ErrKey):
		fail(w, 422, "key_unavailable", "Configure OPSWATCH_AI_KEY ou informe a chave para o novo endpoint.")
	case errors.Is(err, ai.ErrMissing):
		fail(w, 404, "not_found", "Provedor não encontrado.")
	case errors.Is(err, ai.ErrChanged):
		fail(w, 409, "configuration_changed", "A configuração mudou. Atualize a página e tente novamente.")
	case errors.Is(err, ai.ErrPolicy):
		fail(w, 403, "privacy_or_cost_policy", "A política local bloqueia conexões com provedores externos.")
	default:
		unavailable(w, a.logger, "ai_settings")
	}
}

func (a aiAPI) providers(w http.ResponseWriter, r *http.Request) {
	items, err := a.store.AIProviders(r.Context())
	if err != nil {
		a.failure(w, err)
		return
	}
	if items == nil {
		items = []ai.Provider{}
	}
	respond(w, 200, items)
}

func (a aiAPI) settings(w http.ResponseWriter, r *http.Request) {
	item, err := a.store.AISettings(r.Context())
	if err != nil {
		a.failure(w, err)
		return
	}
	respond(w, 200, item)
}

func (a aiAPI) saveSettings(w http.ResponseWriter, r *http.Request) {
	var item ai.Settings
	if !input(w, r, &item) {
		return
	}
	if !item.Valid() {
		a.failure(w, ai.ErrInvalid)
		return
	}
	if item.Strategy != "manual" {
		item.ManualProviderID = nil
	}
	if err := a.store.SaveAISettings(r.Context(), item); err != nil {
		a.failure(w, err)
		return
	}
	respond(w, 200, item)
}

func (a aiAPI) saveProvider(w http.ResponseWriter, r *http.Request) {
	var draft struct {
		Name          string `json:"name"`
		Kind          string `json:"kind"`
		Endpoint      string `json:"endpoint"`
		Model         string `json:"model"`
		APIKey        string `json:"apiKey"`
		Enabled       bool   `json:"enabled"`
		Priority      int    `json:"priority"`
		JSONConfirmed bool   `json:"jsonConfirmed"`
		FreeConfirmed bool   `json:"freeConfirmed"`
		InputPrice    int64  `json:"inputPrice"`
		OutputPrice   int64  `json:"outputPrice"`
		Version       int64  `json:"version"`
	}
	if !input(w, r, &draft) {
		return
	}
	name := strings.TrimSpace(draft.Name)
	endpoint, err := a.client.Endpoint(draft.Kind, draft.Endpoint)
	if err != nil || !requiredText(name, 120) || (draft.Model != "" && !ai.ValidModel(draft.Model)) ||
		draft.Priority < 0 || draft.Priority > 1000 || draft.InputPrice < 0 || draft.OutputPrice < 0 ||
		draft.InputPrice > 100000000 || draft.OutputPrice > 100000000 ||
		(draft.FreeConfirmed && (draft.InputPrice > 0 || draft.OutputPrice > 0) && (draft.Kind == ai.Gemini || draft.Kind == ai.Compatible)) {
		a.failure(w, ai.ErrInvalid)
		return
	}
	p := ai.Provider{Name: name, Kind: draft.Kind, Endpoint: endpoint, Model: draft.Model, Enabled: draft.Enabled, Priority: draft.Priority,
		JSONConfirmed: draft.JSONConfirmed, FreeConfirmed: draft.FreeConfirmed, InputPrice: draft.InputPrice, OutputPrice: draft.OutputPrice, Version: draft.Version}
	code := 201
	if r.Method == "PUT" {
		id, ok := resourceID(w, r)
		if !ok {
			return
		}
		p.ID, code = id, 200
	}
	p.Secret, err = a.client.Seal(p, draft.APIKey)
	if err != nil {
		a.failure(w, err)
		return
	}
	p, err = a.store.SaveAIProvider(r.Context(), p, draft.APIKey != "")
	if err != nil {
		a.failure(w, err)
		return
	}
	respond(w, code, p)
}

func (a aiAPI) verify(selected bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := resourceID(w, r)
		if !ok {
			return
		}
		p, err := a.store.AIProvider(r.Context(), id)
		if err != nil {
			a.failure(w, err)
			return
		}
		if p.External() {
			policy, err := a.privacy.InvestigationPrivacy(r.Context())
			if err != nil {
				a.failure(w, err)
				return
			}
			if policy.LocalOnly || !policy.AllowExternal {
				a.failure(w, ai.ErrPolicy)
				return
			}
		}
		ctx, cancel := context.WithTimeout(r.Context(), 7*time.Second)
		defer cancel()
		if !selected {
			models, err := a.client.Discover(ctx, p)
			if err != nil {
				a.failure(w, err)
				return
			}
			respond(w, 200, models)
			return
		}
		_, model, err := a.client.Verify(ctx, p)
		if err != nil {
			a.failure(w, err)
			return
		}
		if err = a.store.VerifyAIProvider(ctx, p, model); err != nil {
			a.failure(w, err)
			return
		}
		item, err := a.store.AIProvider(ctx, id)
		if err != nil {
			a.failure(w, err)
			return
		}
		respond(w, 200, item)
	}
}

func (a aiAPI) attempts(w http.ResponseWriter, r *http.Request) {
	before, ok := cursor(w, r)
	if !ok {
		return
	}
	items, err := a.store.AIAttempts(r.Context(), 0, before)
	if err != nil {
		a.failure(w, err)
		return
	}
	page(w, items, func(attempt ai.Attempt) int64 { return attempt.ID })
}
