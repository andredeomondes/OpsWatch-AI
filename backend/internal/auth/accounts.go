package auth

import (
	"errors"
	"net/mail"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	ErrLastAdministrator = errors.New("last active administrator")
	ErrDuplicateEmail    = errors.New("email already exists")
	ErrAccountMissing    = errors.New("account not found")
	ErrForbidden         = errors.New("forbidden")
	ErrRecovery          = errors.New("recovery unavailable")
)

type Account struct {
	User
	Enabled bool `json:"enabled"`
}

type AccountChange struct {
	Role         *Role
	Enabled      *bool
	PasswordHash []byte
	Revoke       bool
}

func (r Role) Valid() bool {
	return r == Administrator || r == Member || r == Viewer
}

func NormalizeEmail(raw string) (string, bool) {
	email := strings.ToLower(strings.TrimSpace(raw))
	parsed, err := mail.ParseAddress(email)
	return email, err == nil && parsed.Address == email && len(email) <= 254 &&
		strings.IndexFunc(email, func(r rune) bool { return r < 33 || r > 126 }) < 0
}

func ValidNewPassword(value string) bool {
	return len(value) <= 512 && utf8.ValidString(value) && utf8.RuneCountInString(value) >= 12 &&
		!strings.ContainsAny(value, "\r\n\x00")
}

func ValidName(name string) bool {
	return name != "" && len(name) <= 120 && strings.IndexFunc(name, unicode.IsControl) < 0
}
