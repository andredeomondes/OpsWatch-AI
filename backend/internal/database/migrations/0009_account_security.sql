CREATE TABLE admin_recovery_tokens (
 user_id bigint PRIMARY KEY REFERENCES local_users(id),
 token_hash bytea NOT NULL CHECK (octet_length(token_hash)=32),
 expires_at timestamptz NOT NULL
);

CREATE TABLE account_security_events (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 user_id bigint NOT NULL REFERENCES local_users(id),
 actor_id bigint REFERENCES local_users(id),
 kind text NOT NULL CHECK (kind IN ('account_created','account_updated','sessions_revoked','password_changed','recovery_issued','recovery_completed')),
 created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX local_sessions_user ON local_sessions (user_id);
ALTER TABLE local_users ADD COLUMN session_version bigint NOT NULL DEFAULT 0;

