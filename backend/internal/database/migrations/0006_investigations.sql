CREATE TABLE investigations (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    incident_id bigint NOT NULL REFERENCES incidents(id),
    requested_by bigint NOT NULL REFERENCES local_users(id),
    status text NOT NULL DEFAULT 'Queued' CHECK (status IN
        ('Queued','Running','Waiting for Provider','Rate Limited','Completed','Inconclusive','Failed','Cancelled')),
    step integer NOT NULL DEFAULT 0 CHECK (step BETWEEN 0 AND 7),
    version bigint NOT NULL DEFAULT 0,
    attempt integer NOT NULL DEFAULT 0 CHECK (attempt BETWEEN 0 AND 3),
    total_attempts integer NOT NULL DEFAULT 0,
    next_run_at timestamptz NOT NULL DEFAULT now(),
    worker_id text,
    lease_until timestamptz,
    error_code text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK ((status = 'Running') = (worker_id IS NOT NULL AND lease_until IS NOT NULL))
);
CREATE UNIQUE INDEX investigations_live_incident ON investigations (incident_id)
    WHERE status IN ('Queued','Running','Waiting for Provider','Rate Limited');
CREATE INDEX investigations_schedule ON investigations (next_run_at,id) WHERE status='Queued';
CREATE INDEX investigations_leases ON investigations (lease_until,id) WHERE status='Running';
CREATE INDEX investigations_incident ON investigations (incident_id,id DESC);

CREATE TABLE investigation_checkpoints (
    investigation_id bigint NOT NULL REFERENCES investigations(id),
    step integer NOT NULL CHECK (step BETWEEN 0 AND 6),
    schema_version integer NOT NULL DEFAULT 1,
    output jsonb NOT NULL CHECK (octet_length(output::text) <= 16384),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (investigation_id,step)
);

CREATE TABLE investigation_evidence (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    investigation_id bigint NOT NULL REFERENCES investigations(id),
    kind text NOT NULL CHECK (kind IN ('alert','metric','log')),
    alert_id bigint REFERENCES alert_occurrences(id),
    source_id bigint REFERENCES data_sources(id),
    source_name text NOT NULL,
    window_start timestamptz NOT NULL,
    window_end timestamptz NOT NULL CHECK (window_end >= window_start),
    metadata jsonb NOT NULL CHECK (octet_length(metadata::text) <= 4096),
    snapshot jsonb NOT NULL CHECK (octet_length(snapshot::text) <= 16384),
    captured_at timestamptz NOT NULL DEFAULT now(),
    CHECK ((kind='alert' AND alert_id IS NOT NULL AND source_id IS NULL)
        OR (kind IN ('metric','log') AND source_id IS NOT NULL AND alert_id IS NULL))
);
CREATE UNIQUE INDEX investigation_evidence_alert ON investigation_evidence (investigation_id,alert_id) WHERE kind='alert';
CREATE UNIQUE INDEX investigation_evidence_source ON investigation_evidence (investigation_id,kind) WHERE kind<>'alert';
CREATE INDEX investigation_evidence_alert_reference ON investigation_evidence (alert_id) WHERE alert_id IS NOT NULL;

CREATE TABLE investigation_events (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    investigation_id bigint NOT NULL REFERENCES investigations(id),
    actor_id bigint REFERENCES local_users(id),
    step integer NOT NULL,
    kind text NOT NULL,
    code text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX investigation_events_timeline ON investigation_events (investigation_id,id DESC);

CREATE TABLE investigation_privacy (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    local_only boolean NOT NULL DEFAULT true,
    allow_external boolean NOT NULL DEFAULT false,
    CHECK (NOT (local_only AND allow_external))
);
INSERT INTO investigation_privacy DEFAULT VALUES;

CREATE TABLE investigation_privacy_audit (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    investigation_id bigint REFERENCES investigations(id),
    actor_id bigint REFERENCES local_users(id),
    decision text NOT NULL,
    local_only boolean NOT NULL,
    allow_external boolean NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
