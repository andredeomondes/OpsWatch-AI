CREATE TABLE data_sources (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL UNIQUE,
    kind text NOT NULL CHECK (kind IN ('prometheus', 'loki')),
    endpoint text NOT NULL,
    timeout_seconds integer NOT NULL CHECK (timeout_seconds BETWEEN 1 AND 5),
    enabled boolean NOT NULL DEFAULT true,
    UNIQUE (id, kind)
);

CREATE TABLE services (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL,
    description text NOT NULL DEFAULT '',
    environment text NOT NULL,
    archived boolean NOT NULL DEFAULT false,
    UNIQUE (name, environment)
);

CREATE TABLE service_sources (
    service_id bigint NOT NULL REFERENCES services(id),
    source_id bigint NOT NULL,
    kind text NOT NULL,
    label_name text NOT NULL,
    label_value text NOT NULL,
    metric_name text NOT NULL,
    PRIMARY KEY (service_id, kind),
    FOREIGN KEY (source_id, kind) REFERENCES data_sources(id, kind)
);
