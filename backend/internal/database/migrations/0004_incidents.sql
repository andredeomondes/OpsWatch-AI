CREATE TABLE alert_settings (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    service_label text NOT NULL DEFAULT 'service',
    environment_label text NOT NULL DEFAULT 'environment',
    group_by text[] NOT NULL DEFAULT ARRAY['alertname']
);
INSERT INTO alert_settings DEFAULT VALUES;

CREATE TABLE alert_service_mappings (
    label_value text NOT NULL,
    environment_value text NOT NULL,
    service_id bigint NOT NULL REFERENCES services(id),
    PRIMARY KEY (label_value, environment_value)
);

CREATE TABLE incidents (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    service_id bigint NOT NULL REFERENCES services(id),
    group_key text NOT NULL,
    title text NOT NULL,
    description text NOT NULL,
    severity integer NOT NULL CHECK (severity BETWEEN 0 AND 4),
    status text NOT NULL CHECK (status IN ('Triggered','Investigating','Mitigated','Resolved','Closed')),
    assignee_id bigint REFERENCES local_users(id),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX incidents_open_group ON incidents (service_id, group_key) WHERE status <> 'Closed';

CREATE TABLE alert_occurrences (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    fingerprint text NOT NULL,
    starts_at timestamptz NOT NULL,
    ends_at timestamptz,
    status text NOT NULL CHECK (status IN ('firing','resolved')),
    name text NOT NULL,
    labels jsonb NOT NULL,
    annotations jsonb NOT NULL,
    severity integer NOT NULL CHECK (severity BETWEEN 0 AND 4),
    service_id bigint REFERENCES services(id),
    incident_id bigint REFERENCES incidents(id),
    is_test boolean NOT NULL DEFAULT false,
    received_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (is_test, fingerprint, starts_at),
    CHECK ((status = 'resolved') = (ends_at IS NOT NULL))
);
CREATE INDEX alert_occurrences_incident ON alert_occurrences (incident_id, id DESC);
CREATE INDEX alert_occurrences_active ON alert_occurrences (incident_id) WHERE status = 'firing';

CREATE TABLE incident_history (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    incident_id bigint NOT NULL REFERENCES incidents(id),
    actor_id bigint REFERENCES local_users(id),
    alert_id bigint REFERENCES alert_occurrences(id),
    kind text NOT NULL,
    detail text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX incident_history_timeline ON incident_history (incident_id, id DESC);
