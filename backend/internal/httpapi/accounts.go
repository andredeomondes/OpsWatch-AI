package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/andredeomondes/OpsWatch-AI/backend/internal/auth"
)

func (a authentication) accountError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, auth.ErrLastAdministrator):
		fail(w, 409, "last_administrator", "Mantenha pelo menos um administrador ativo.")
	case errors.Is(err, auth.ErrDuplicateEmail):
		fail(w, 409, "email_in_use", "Já existe uma conta com este e-mail.")
	case errors.Is(err, auth.ErrAccountMissing):
		fail(w, 404, "not_found", "Conta não encontrada.")
	case errors.Is(err, auth.ErrForbidden):
		fail(w, 403, "permission_denied", "Esta alteração não é permitida para sua conta.")
	case errors.Is(err, auth.ErrUnauthenticated):
		fail(w, 401, "authentication_required", "Entre novamente para continuar.")
	default:
		unavailable(w, a.logger, "account_security")
	}
}

func (a authentication) createAccount(w http.ResponseWriter, r *http.Request, actor auth.User) {
	var body struct {
		Name     string
		Email    string
		Role     auth.Role
		Password string
	}
	if !boundedInput(w, r, &body, 4096) {
		return
	}
	name := strings.TrimSpace(body.Name)
	email, valid := auth.NormalizeEmail(body.Email)
	if !valid || !auth.ValidName(name) || !body.Role.Valid() || !auth.ValidNewPassword(body.Password) {
		fail(w, 400, "invalid_input", "Revise nome, e-mail, papel e senha de pelo menos 12 caracteres.")
		return
	}
	if !a.acquirePasswordWork(w) {
		return
	}
	hash := auth.HashPassword(body.Password)
	<-a.passwordWork
	account, err := a.store.CreateAccount(r.Context(), actor.ID, a.sessionHash(r),
		auth.Account{User: auth.User{Name: name, Email: email, Role: body.Role}}, hash)
	if err != nil {
		a.accountError(w, err)
		return
	}
	respond(w, 201, account)
}

func (a authentication) updateAccount(w http.ResponseWriter, r *http.Request, actor auth.User) {
	id, ok := resourceID(w, r)
	if !ok {
		return
	}
	var body struct {
		Role           *auth.Role
		Enabled        *bool
		Password       *string
		RevokeSessions bool
	}
	if !boundedInput(w, r, &body, 4096) {
		return
	}
	if (body.Role == nil && body.Enabled == nil && body.Password == nil && !body.RevokeSessions) ||
		(body.Role != nil && !body.Role.Valid()) || (body.Password != nil && !auth.ValidNewPassword(*body.Password)) {
		fail(w, 400, "invalid_input", "Informe uma alteração válida.")
		return
	}
	var hash []byte
	if body.Password != nil {
		if id == actor.ID {
			a.accountError(w, auth.ErrForbidden)
			return
		}
		if !a.acquirePasswordWork(w) {
			return
		}
		hash = auth.HashPassword(*body.Password)
		<-a.passwordWork
	}
	user, err := a.store.UpdateAccount(r.Context(), actor.ID, a.sessionHash(r), id,
		auth.AccountChange{Role: body.Role, Enabled: body.Enabled, PasswordHash: hash, Revoke: body.RevokeSessions})
	if err != nil {
		a.accountError(w, err)
		return
	}
	if id == actor.ID && (user.Role != actor.Role || !user.Enabled || body.RevokeSessions) {
		a.cookie(w, "", time.Unix(1, 0), -1)
	}
	respond(w, 200, user)
}

func (a authentication) changePassword(w http.ResponseWriter, r *http.Request, actor auth.User) {
	var body struct {
		CurrentPassword string
		NewPassword     string
	}
	if !boundedInput(w, r, &body, 4096) {
		return
	}
	if len(body.CurrentPassword) == 0 || len(body.CurrentPassword) > 512 || !auth.ValidNewPassword(body.NewPassword) || body.CurrentPassword == body.NewPassword {
		fail(w, 400, "invalid_input", "Informe a senha atual e uma nova senha diferente de pelo menos 12 caracteres.")
		return
	}
	_, oldHash, _, err := a.store.Credentials(r.Context(), actor.Email)
	if err != nil {
		a.accountError(w, err)
		return
	}
	if !a.acquirePasswordWork(w) {
		return
	}
	valid := auth.VerifyPassword(body.CurrentPassword, oldHash)
	var newHash []byte
	if valid {
		newHash = auth.HashPassword(body.NewPassword)
	}
	<-a.passwordWork
	if !valid {
		fail(w, 403, "invalid_credentials", "A senha atual está incorreta.")
		return
	}
	if err := a.store.ChangePassword(r.Context(), actor.ID, a.sessionHash(r), oldHash, newHash); err != nil {
		a.accountError(w, err)
		return
	}
	a.cookie(w, "", time.Unix(1, 0), -1)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(204)
}
