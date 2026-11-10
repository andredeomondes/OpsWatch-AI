ALTER TABLE alert_occurrences
    ADD COLUMN association_reason text NOT NULL DEFAULT '',
    ADD COLUMN retention_protected boolean NOT NULL DEFAULT false;
UPDATE alert_occurrences SET association_reason = 'legacy_unlinked'
    WHERE service_id IS NULL AND NOT is_test;

CREATE INDEX alert_unlinked_list ON alert_occurrences (id DESC) WHERE service_id IS NULL AND NOT is_test;
CREATE INDEX alert_operational_retention ON alert_occurrences (received_at, id)
    WHERE service_id IS NULL AND incident_id IS NULL AND status = 'resolved' AND NOT retention_protected;
CREATE INDEX incident_history_alert_reference ON incident_history (alert_id) WHERE alert_id IS NOT NULL;

CREATE TABLE alert_link_history (
    alert_id bigint PRIMARY KEY REFERENCES alert_occurrences(id),
    service_id bigint NOT NULL REFERENCES services(id),
    incident_id bigint REFERENCES incidents(id),
    actor_id bigint NOT NULL REFERENCES local_users(id),
    method text NOT NULL CHECK (method IN ('manual', 'mapping')),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE webhook_totals (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    last_delivery_at timestamptz,
    last_success_at timestamptz,
    received bigint NOT NULL DEFAULT 0,
    applied bigint NOT NULL DEFAULT 0,
    ignored bigint NOT NULL DEFAULT 0,
    truncated bigint NOT NULL DEFAULT 0
);
INSERT INTO webhook_totals DEFAULT VALUES;

CREATE TABLE webhook_deliveries (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX webhook_delivery_time ON webhook_deliveries (created_at, id);

CREATE TABLE internal_notifications (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    kind text NOT NULL,
    message text NOT NULL,
    incident_id bigint REFERENCES incidents(id),
    recipient_id bigint REFERENCES local_users(id),
    dedupe_key text UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX notifications_time ON internal_notifications (created_at, id);
CREATE INDEX notifications_recipient ON internal_notifications (recipient_id, id DESC);
CREATE TABLE notification_reads (
    notification_id bigint NOT NULL REFERENCES internal_notifications(id) ON DELETE CASCADE,
    user_id bigint NOT NULL REFERENCES local_users(id),
    read_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (notification_id, user_id)
);

CREATE TABLE retention_policy (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    enabled boolean NOT NULL DEFAULT false,
    alert_days integer NOT NULL DEFAULT 180 CHECK (alert_days = 0 OR alert_days BETWEEN 7 AND 3650),
    delivery_days integer NOT NULL DEFAULT 30 CHECK (delivery_days = 0 OR delivery_days BETWEEN 7 AND 3650),
    notification_days integer NOT NULL DEFAULT 90 CHECK (notification_days = 0 OR notification_days BETWEEN 7 AND 3650),
    alert_replay_floor timestamptz,
    last_run_at timestamptz
);
INSERT INTO retention_policy DEFAULT VALUES;

CREATE TABLE retention_audit (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    actor_id bigint REFERENCES local_users(id),
    kind text NOT NULL CHECK (kind IN ('policy_changed','completed','failed')),
    details jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
