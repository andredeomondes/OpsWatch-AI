package database

import (
	"context"
	"errors"
	"time"

	"github.com/andredeomondes/OpsWatch-AI/backend/internal/auth"
	"github.com/jackc/pgx/v5"
)

func (s Store) Bootstrap(ctx context.Context, name, email string, passwordHash, tokenHash []byte, expires time.Time) (auth.User, error) {
	tx, err := s.Begin(ctx)
	if err != nil {
		return auth.User{}, err
	}
	defer tx.Rollback(context.Background())
	tag, err := tx.Exec(ctx, "INSERT INTO instance (initialized_at) VALUES (now()) ON CONFLICT DO NOTHING")
	if err != nil {
		return auth.User{}, err
	}
	if tag.RowsAffected() == 0 {
		return auth.User{}, auth.ErrInitialized
	}

	user := auth.User{Name: name, Email: email, Role: auth.Administrator}
	err = tx.QueryRow(ctx, `INSERT INTO local_users (name, email, password_hash, role)
  VALUES ($1, $2, $3, $4) RETURNING id`, name, email, passwordHash, user.Role).Scan(&user.ID)
	if err != nil {
		return auth.User{}, err
	}
	if _, err := tx.Exec(ctx, "INSERT INTO local_sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)", tokenHash, user.ID, expires); err != nil {
		return auth.User{}, err
	}
	return user, tx.Commit(ctx)
}

func (s Store) Credentials(ctx context.Context, email string) (auth.User, []byte, int64, error) {
	var user auth.User
	var hash []byte
	var version int64
	err := s.QueryRow(ctx, "SELECT id, name, email, role, password_hash, session_version FROM local_users WHERE email = $1 AND enabled", email).
		Scan(&user.ID, &user.Name, &user.Email, &user.Role, &hash, &version)
	if errors.Is(err, pgx.ErrNoRows) {
		err = auth.ErrUnauthenticated
	}
	return user, hash, version, err
}

func (s Store) CreateSession(ctx context.Context, userID int64, tokenHash []byte, expires time.Time, version int64) error {
	tag, err := s.Exec(ctx, `INSERT INTO local_sessions (token_hash, user_id, expires_at)
  SELECT $1, id, $3 FROM local_users WHERE id = $2 AND enabled AND session_version=$4 FOR SHARE`, tokenHash, userID, expires, version)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return auth.ErrUnauthenticated
	}
	return nil
}

func (s Store) PruneAccess(ctx context.Context) error {
	_, err := s.Exec(ctx, `WITH expired AS (DELETE FROM local_sessions WHERE expires_at<=now())
 DELETE FROM admin_recovery_tokens WHERE expires_at<=now()`)
	return err
}

func (s Store) SessionUser(ctx context.Context, tokenHash []byte) (auth.User, error) {
	var user auth.User
	err := s.QueryRow(ctx, `SELECT u.id, u.name, u.email, u.role
  FROM local_sessions s JOIN local_users u ON u.id = s.user_id
  WHERE s.token_hash = $1 AND s.expires_at > now() AND u.enabled`, tokenHash).
		Scan(&user.ID, &user.Name, &user.Email, &user.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		err = auth.ErrUnauthenticated
	}
	return user, err
}

func (s Store) DeleteSession(ctx context.Context, tokenHash []byte) error {
	_, err := s.Exec(ctx, "DELETE FROM local_sessions WHERE token_hash = $1", tokenHash)
	return err
}

func (s Store) Users(ctx context.Context) ([]auth.Account, error) {
	rows, err := s.Query(ctx, "SELECT id, name, email, role, enabled FROM local_users ORDER BY id")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[auth.Account])
}
