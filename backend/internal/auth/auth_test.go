package auth

import (
	"bytes"
	"testing"
)

func TestPasswordHash(t *testing.T) {
	password := "a long password with spaces"
	first, second := HashPassword(password), HashPassword(password)
	if bytes.Equal(first, second) || !VerifyPassword(password, first) || !VerifyPassword(password, second) {
		t.Fatal("expected salted and verifiable hashes")
	}
	if VerifyPassword("wrong password", first) || VerifyPassword(password, nil) {
		t.Fatal("invalid password or hash accepted")
	}
}
