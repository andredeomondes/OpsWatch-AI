package main

import (
	"bufio"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/andredeomondes/OpsWatch-AI/backend/internal/auth"
	"github.com/andredeomondes/OpsWatch-AI/backend/internal/database"
	"github.com/jackc/pgx/v5/pgxpool"
)

func recoverAdmin(args []string, input io.Reader, output io.Writer) error {
	if len(args) != 2 || (args[0] != "issue" && args[0] != "reset") {
		return errors.New("uso: opswatch recover issue|reset EMAIL")
	}
	email, ok := auth.NormalizeEmail(args[1])
	if !ok {
		return errors.New("e-mail inválido")
	}
	var token, password string
	if args[0] == "reset" {
		// The operator supplies two bounded lines via stdin, never via arguments or environment.
		scanner := bufio.NewScanner(input)
		scanner.Buffer(make([]byte, 1024), 1024)
		if scanner.Scan() {
			token = scanner.Text()
		}
		if scanner.Scan() {
			password = scanner.Text()
		}
		raw, err := base64.RawURLEncoding.DecodeString(token)
		if err != nil || len(raw) != 32 || !auth.ValidNewPassword(password) || scanner.Scan() || scanner.Err() != nil {
			return errors.New("envie por stdin o token e uma nova senha válida, um por linha")
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return errors.New("configuração do PostgreSQL inválida")
	}
	defer pool.Close()
	store := database.Store{Pool: pool}
	if args[0] == "issue" {
		value, digest := auth.NewToken()
		if err := store.IssueRecovery(ctx, email, digest); err != nil {
			return recoveryError(err)
		}
		_, err = fmt.Fprintln(output, value)
		return err
	}
	if err := store.RecoverAccount(ctx, email, auth.TokenHash(token), auth.HashPassword(password)); err != nil {
		return recoveryError(err)
	}
	_, err = fmt.Fprintln(output, "Senha redefinida. As sessões anteriores foram revogadas.")
	return err
}

func recoveryError(err error) error {
	if errors.Is(err, auth.ErrRecovery) {
		return errors.New("recuperação inválida, indisponível ou expirada")
	}
	return errors.New("recuperação indisponível: confira a conexão e as migrations da instalação")
}
