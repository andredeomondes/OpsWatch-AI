package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"

	"github.com/andredeomondes/OpsWatch-AI/backend/internal/ai"
	"github.com/andredeomondes/OpsWatch-AI/backend/internal/auth"
	"github.com/andredeomondes/OpsWatch-AI/backend/internal/telemetry"
)

type authStore interface {
	Bootstrap(context.Context, string, string, []byte, []byte, time.Time) (auth.User, error)
	Credentials(context.Context, string) (auth.User, []byte, int64, error)
	CreateSession(context.Context, int64, []byte, time.Time, int64) error
	SessionUser(context.Context, []byte) (auth.User, error)
	DeleteSession(context.Context, []byte) error
	Users(context.Context) ([]auth.Account, error)
	CreateAccount(context.Context, int64, []byte, auth.Account, []byte) (auth.Account, error)
	UpdateAccount(context.Context, int64, []byte, int64, auth.AccountChange) (auth.Account, error)
	ChangePassword(context.Context, int64, []byte, []byte, []byte) error
}

type Config struct {
	TrustedProxies    []netip.Addr
	AI                *ai.Client
	AlertmanagerToken string
	Telemetry         *telemetry.Client
	Origin            string
	BootstrapToken    string
	StaticDir         string
}

func (c Config) Validate() error {
	u, err := url.Parse(c.Origin)
	if err != nil || u.Host == "" || u.User != nil || c.Origin != u.Scheme+"://"+u.Host {
		return errors.New("OPSWATCH_ORIGIN must be an origin without path")
	}
	if u.Scheme != "https" && (u.Scheme != "http" || (u.Hostname() != "127.0.0.1" && u.Hostname() != "localhost" && u.Hostname() != "::1")) {
		return errors.New("OPSWATCH_ORIGIN requires HTTPS except on loopback")
	}
	if c.BootstrapToken != "" && len(c.BootstrapToken) < 32 {
		return errors.New("OPSWATCH_BOOTSTRAP_TOKEN must have at least 32 characters")
	}
	if c.AlertmanagerToken != "" && (len(c.AlertmanagerToken) < 32 || len(c.AlertmanagerToken) > 256 ||
		strings.IndexFunc(c.AlertmanagerToken, func(r rune) bool { return r < 33 || r > 126 }) >= 0) {
		return errors.New("OPSWATCH_ALERTMANAGER_TOKEN must have 32–256 printable ASCII characters without spaces")
	}
	return nil
}

type authentication struct {
	store        authStore
	logger       *slog.Logger
	config       Config
	attempts     *credentialLimiter
	passwordWork chan struct{}
}

const sessionLifetime = 8 * time.Hour

type credentials struct {
	Name           string `json:"name"`
	Email          string `json:"email"`
	Password       string `json:"password"`
	BootstrapToken string `json:"bootstrapToken"`
}

func (a authentication) register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/setup/bootstrap", a.mutation(a.bootstrap, true))
	mux.HandleFunc("POST /api/auth/login", a.mutation(a.login, true))
	mux.HandleFunc("POST /api/auth/logout", a.mutation(a.logout, false))
	mux.HandleFunc("GET /api/auth/session", a.protected(func(w http.ResponseWriter, _ *http.Request, user auth.User) {
		respond(w, http.StatusOK, user)
	}, auth.Administrator, auth.Member, auth.Viewer))
	mux.HandleFunc("GET /api/admin/users", a.protected(a.users, auth.Administrator))
	mux.HandleFunc("POST /api/admin/users", a.mutation(a.protected(a.createAccount, auth.Administrator), false))
	mux.HandleFunc("PATCH /api/admin/users/{id}", a.mutation(a.protected(a.updateAccount, auth.Administrator), false))
	mux.HandleFunc("POST /api/auth/password", a.mutation(a.protected(a.changePassword, auth.Administrator, auth.Member, auth.Viewer), true))
}

func (a authentication) mutation(next http.HandlerFunc, limit bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") != a.config.Origin || a.config.Origin == "" {
			fail(w, http.StatusForbidden, "origin_forbidden", "Origem não autorizada.")
			return
		}
		if limit && !a.attempts.allow(a.config.credentialPeer(r), r.URL.Path, time.Now()) {
			credentialBusy(w)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		next(w, r.WithContext(ctx))
	}
}

func readCredentials(w http.ResponseWriter, r *http.Request) (credentials, bool) {
	var input credentials
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		fail(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "Envie os dados em JSON.")
		return input, false
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil || decoder.Decode(new(any)) != io.EOF {
		fail(w, http.StatusBadRequest, "invalid_input", "Revise os dados enviados.")
		return input, false
	}
	input.Name = strings.TrimSpace(input.Name)
	email, valid := auth.NormalizeEmail(input.Email)
	input.Email = email
	if !valid || len(input.Password) == 0 || len(input.Password) > 512 {
		fail(w, http.StatusBadRequest, "invalid_input", "Informe um e-mail e uma senha válidos.")
		return input, false
	}
	return input, true
}

func (a authentication) bootstrap(w http.ResponseWriter, r *http.Request) {
	input, ok := readCredentials(w, r)
	if !ok {
		return
	}
	if !auth.ValidBootstrapToken(a.config.BootstrapToken, input.BootstrapToken) {
		fail(w, http.StatusForbidden, "bootstrap_forbidden", "Código de instalação inválido ou indisponível.")
		return
	}
	if !auth.ValidName(input.Name) || !auth.ValidNewPassword(input.Password) {
		fail(w, http.StatusBadRequest, "invalid_input", "Informe um nome e use pelo menos 12 caracteres na senha.")
		return
	}
	token, tokenHash := auth.NewToken()
	expires := time.Now().Add(sessionLifetime)
	if !a.acquirePasswordWork(w) {
		return
	}
	hash := auth.HashPassword(input.Password)
	<-a.passwordWork
	user, err := a.store.Bootstrap(r.Context(), input.Name, input.Email, hash, tokenHash, expires)
	if errors.Is(err, auth.ErrInitialized) {
		fail(w, http.StatusConflict, "already_initialized", "A instância já foi configurada. Entre com sua conta.")
		return
	}
	if err != nil {
		unavailable(w, a.logger, "bootstrap")
		return
	}
	a.cookie(w, token, expires, int(sessionLifetime.Seconds()))
	respond(w, http.StatusCreated, user)
}

func (a authentication) login(w http.ResponseWriter, r *http.Request) {
	input, ok := readCredentials(w, r)
	if !ok {
		return
	}
	user, hash, version, err := a.store.Credentials(r.Context(), input.Email)
	if err != nil && !errors.Is(err, auth.ErrUnauthenticated) {
		unavailable(w, a.logger, "credentials")
		return
	}
	if !a.acquirePasswordWork(w) {
		return
	}
	valid := auth.VerifyPassword(input.Password, hash)
	<-a.passwordWork
	if !valid || err != nil {
		fail(w, http.StatusUnauthorized, "invalid_credentials", "E-mail ou senha incorretos.")
		return
	}
	token, tokenHash := auth.NewToken()
	expires := time.Now().Add(sessionLifetime)
	err = a.store.CreateSession(r.Context(), user.ID, tokenHash, expires, version)
	if errors.Is(err, auth.ErrUnauthenticated) {
		fail(w, http.StatusUnauthorized, "invalid_credentials", "E-mail ou senha incorretos.")
		return
	}
	if err != nil {
		unavailable(w, a.logger, "create_session")
		return
	}
	a.cookie(w, token, expires, int(sessionLifetime.Seconds()))
	respond(w, http.StatusOK, user)
}

func (a authentication) logout(w http.ResponseWriter, r *http.Request) {
	if digest := a.sessionHash(r); digest != nil {
		if err := a.store.DeleteSession(r.Context(), digest); err != nil {
			unavailable(w, a.logger, "logout")
			return
		}
	}
	a.cookie(w, "", time.Unix(1, 0), -1)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

func (a authentication) protected(next func(http.ResponseWriter, *http.Request, auth.User), allowed ...auth.Role) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		digest := a.sessionHash(r)
		if digest == nil {
			fail(w, http.StatusUnauthorized, "authentication_required", "Entre para continuar.")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		user, err := a.store.SessionUser(ctx, digest)
		cancel()
		if errors.Is(err, auth.ErrUnauthenticated) {
			fail(w, http.StatusUnauthorized, "authentication_required", "Entre para continuar.")
			return
		}
		if err != nil {
			unavailable(w, a.logger, "session")
			return
		}
		for _, role := range allowed {
			if user.Role == role {
				next(w, r, user)
				return
			}
		}
		fail(w, http.StatusForbidden, "permission_denied", "Sua conta não tem permissão para esta ação.")
	}
}

func (a authentication) users(w http.ResponseWriter, r *http.Request, _ auth.User) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	users, err := a.store.Users(ctx)
	if err != nil {
		unavailable(w, a.logger, "users")
		return
	}
	if users == nil {
		users = []auth.Account{}
	}
	respond(w, http.StatusOK, users)
}

func (a authentication) cookieName() string {
	if strings.HasPrefix(a.config.Origin, "https://") {
		return "__Host-opswatch_session"
	}
	return "opswatch_session"
}

func (a authentication) sessionHash(r *http.Request) []byte {
	cookie, err := r.Cookie(a.cookieName())
	if err != nil || len(cookie.Value) != 43 {
		return nil
	}
	return auth.TokenHash(cookie.Value)
}

func (a authentication) cookie(w http.ResponseWriter, token string, expires time.Time, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name: a.cookieName(), Value: token, Path: "/", Expires: expires, MaxAge: maxAge,
		HttpOnly: true, Secure: strings.HasPrefix(a.config.Origin, "https://"), SameSite: http.SameSiteStrictMode,
	})
}

func fail(w http.ResponseWriter, status int, code, message string) {
	respond(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}
