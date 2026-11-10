package database

import (
	"context"
	"errors"

	"github.com/andredeomondes/OpsWatch-AI/backend/internal/auth"
	"github.com/jackc/pgx/v5"
)

func (s Store) accountTx(ctx context.Context, fn func(pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(291396809)"); err != nil {
			return err
		}
		return fn(tx)
	})
}

func accountEvent(ctx context.Context, tx pgx.Tx, id int64, actor *int64, kind string) error {
	_, err := tx.Exec(ctx, "INSERT INTO account_security_events(user_id,actor_id,kind) VALUES ($1,$2,$3)", id, actor, kind)
	return err
}

func checkActor(ctx context.Context, tx pgx.Tx, id int64, session []byte, admin bool) error {
	var role auth.Role
	err := tx.QueryRow(ctx, `SELECT u.role FROM local_users u JOIN local_sessions s ON s.user_id=u.id
 WHERE u.id=$1 AND s.token_hash=$2 AND s.expires_at>now() AND u.enabled`, id, session).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.ErrUnauthenticated
	}
	if err == nil && admin && role != auth.Administrator {
		return auth.ErrForbidden
	}
	return err
}

func (s Store) CreateAccount(ctx context.Context, actor int64, session []byte, user auth.Account, hash []byte) (auth.Account, error) {
	err := s.accountTx(ctx, func(tx pgx.Tx) error {
		if err := checkActor(ctx, tx, actor, session, true); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `INSERT INTO local_users(name,email,role,password_hash) VALUES ($1,$2,$3,$4)
   ON CONFLICT (email) DO NOTHING RETURNING id,enabled`, user.Name, user.Email, user.Role, hash).Scan(&user.ID, &user.Enabled)
		if errors.Is(err, pgx.ErrNoRows) {
			return auth.ErrDuplicateEmail
		}
		if err != nil {
			return err
		}
		return accountEvent(ctx, tx, user.ID, &actor, "account_created")
	})
	return user, err
}

func (s Store) UpdateAccount(ctx context.Context, actor int64, session []byte, id int64, change auth.AccountChange) (auth.Account, error) {
	var user auth.Account
	err := s.accountTx(ctx, func(tx pgx.Tx) error {
		if err := checkActor(ctx, tx, actor, session, true); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, "SELECT id,name,email,role,enabled FROM local_users WHERE id=$1 FOR UPDATE", id).
			Scan(&user.ID, &user.Name, &user.Email, &user.Role, &user.Enabled)
		if errors.Is(err, pgx.ErrNoRows) {
			return auth.ErrAccountMissing
		}
		if err != nil {
			return err
		}
		previous := user
		if change.Role != nil {
			user.Role = *change.Role
		}
		if change.Enabled != nil {
			user.Enabled = *change.Enabled
		}
		if id == actor && len(change.PasswordHash) > 0 {
			return auth.ErrForbidden
		}
		if previous.Enabled && previous.Role == auth.Administrator && (!user.Enabled || user.Role != auth.Administrator) {
			var another bool
			if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM local_users WHERE id<>$1 AND enabled AND role='Administrator')", id).Scan(&another); err != nil {
				return err
			}
			if !another {
				return auth.ErrLastAdministrator
			}
		}
		if user == previous && len(change.PasswordHash) == 0 && !change.Revoke {
			return nil
		}
		if _, err := tx.Exec(ctx, `UPDATE local_users SET role=$2,enabled=$3,password_hash=COALESCE($4,password_hash) WHERE id=$1`,
			id, user.Role, user.Enabled, change.PasswordHash); err != nil {
			return err
		}
		kind := "account_updated"
		if user == previous {
			kind = "sessions_revoked"
			if len(change.PasswordHash) > 0 {
				kind = "password_changed"
			}
		}
		return revokeAccount(ctx, tx, id, &actor, kind)
	})
	return user, err
}

func revokeAccount(ctx context.Context, tx pgx.Tx, id int64, actor *int64, kind string) error {
	if _, err := tx.Exec(ctx, "UPDATE local_users SET session_version=session_version+1 WHERE id=$1", id); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "DELETE FROM local_sessions WHERE user_id=$1", id); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "DELETE FROM admin_recovery_tokens WHERE user_id=$1", id); err != nil {
		return err
	}
	return accountEvent(ctx, tx, id, actor, kind)
}

func (s Store) ChangePassword(ctx context.Context, id int64, session, oldHash, newHash []byte) error {
	return s.accountTx(ctx, func(tx pgx.Tx) error {
		if err := checkActor(ctx, tx, id, session, false); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, "UPDATE local_users SET password_hash=$3 WHERE id=$1 AND password_hash=$2", id, oldHash, newHash)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return auth.ErrUnauthenticated
		}
		return revokeAccount(ctx, tx, id, &id, "password_changed")
	})
}

func (s Store) IssueRecovery(ctx context.Context, email string, digest []byte) error {
	return s.accountTx(ctx, func(tx pgx.Tx) error {
		var id int64
		err := tx.QueryRow(ctx, "SELECT id FROM local_users WHERE email=$1 AND role='Administrator' AND enabled", email).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return auth.ErrRecovery
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO admin_recovery_tokens(user_id,token_hash,expires_at)
   VALUES ($1,$2,now()+interval '15 minutes') ON CONFLICT (user_id) DO UPDATE SET token_hash=excluded.token_hash,expires_at=excluded.expires_at`, id, digest); err != nil {
			return err
		}
		return accountEvent(ctx, tx, id, nil, "recovery_issued")
	})
}

func (s Store) RecoverAccount(ctx context.Context, email string, digest, hash []byte) error {
	return s.accountTx(ctx, func(tx pgx.Tx) error {
		var id int64
		err := tx.QueryRow(ctx, `DELETE FROM admin_recovery_tokens t USING local_users u
   WHERE t.user_id=u.id AND u.email=$1 AND u.enabled AND u.role='Administrator'
   AND t.token_hash=$2 AND t.expires_at>now() RETURNING u.id`, email, digest).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return auth.ErrRecovery
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "UPDATE local_users SET password_hash=$2 WHERE id=$1", id, hash); err != nil {
			return err
		}
		return revokeAccount(ctx, tx, id, nil, "recovery_completed")
	})
}
