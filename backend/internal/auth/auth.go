package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"

	"golang.org/x/crypto/argon2"
)

type Role string

const (
	Administrator Role = "Administrator"
	Member        Role = "Member"
	Viewer        Role = "Viewer"
)

var (
	ErrInitialized     = errors.New("instance already initialized")
	ErrUnauthenticated = errors.New("authentication required")
)

type User struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  Role   `json:"role"`
}

const saltLength = 16
const digestLength = 32

func HashPassword(password string) []byte {
	salt := make([]byte, saltLength)
	rand.Read(salt)
	return append(salt, derive(password, salt)...)
}

func VerifyPassword(password string, hash []byte) bool {
	valid := len(hash) == saltLength+digestLength
	if !valid {
		// Do comparable work when the email does not exist.
		hash = make([]byte, saltLength+digestLength)
	}
	match := subtle.ConstantTimeCompare(derive(password, hash[:saltLength]), hash[saltLength:])
	return valid && match == 1
}

func derive(password string, salt []byte) []byte {
	return argon2.IDKey([]byte(password), salt, 2, 19*1024, 1, digestLength)
}

func NewToken() (string, []byte) {
	var random [32]byte
	rand.Read(random[:])
	token := base64.RawURLEncoding.EncodeToString(random[:])
	return token, TokenHash(token)
}

func TokenHash(token string) []byte {
	digest := sha256.Sum256([]byte(token))
	return digest[:]
}

func ValidBootstrapToken(expected, submitted string) bool {
	match := subtle.ConstantTimeCompare(TokenHash(expected), TokenHash(submitted))
	return len(expected) >= 32 && match == 1
}
