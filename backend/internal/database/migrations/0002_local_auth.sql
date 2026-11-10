CREATE TABLE local_users (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL,
    email text NOT NULL UNIQUE CHECK (email = lower(email)),
    password_hash bytea NOT NULL,
    role text NOT NULL CHECK (role IN ('Administrator', 'Member', 'Viewer')),
    enabled boolean NOT NULL DEFAULT true
);

CREATE TABLE local_sessions (
    token_hash bytea PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES local_users(id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL
);

CREATE INDEX local_sessions_expiry ON local_sessions (expires_at);
