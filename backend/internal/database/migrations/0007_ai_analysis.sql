ALTER TABLE investigations DROP CONSTRAINT investigations_step_check;
ALTER TABLE investigations ADD CHECK (step BETWEEN 0 AND 8);
ALTER TABLE investigation_checkpoints DROP CONSTRAINT investigation_checkpoints_step_check;
ALTER TABLE investigation_checkpoints ADD CHECK (step BETWEEN 0 AND 7);

CREATE TABLE ai_providers (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 name text NOT NULL UNIQUE,
 kind text NOT NULL CHECK (kind IN ('openrouter','gemini','ollama','compatible')),
 endpoint text NOT NULL,
 secret bytea,
 model text NOT NULL,
 enabled boolean NOT NULL DEFAULT false,
 priority integer NOT NULL CHECK (priority BETWEEN 0 AND 1000),
 json_confirmed boolean NOT NULL,
 free_confirmed boolean NOT NULL,
 input_price bigint NOT NULL CHECK (input_price BETWEEN 0 AND 100000000),
 output_price bigint NOT NULL CHECK (output_price BETWEEN 0 AND 100000000),
 verified_at timestamptz,
 verified_free boolean NOT NULL DEFAULT false,
 version bigint NOT NULL DEFAULT 1
);
CREATE UNIQUE INDEX ai_providers_distinct_route ON ai_providers (kind,endpoint,model) WHERE model<>'';

CREATE TABLE ai_settings (
 singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
 strategy text NOT NULL DEFAULT 'local_first' CHECK (strategy IN ('manual','free_first','local_first','custom_priority')),
 manual_provider_id bigint REFERENCES ai_providers(id),
 allow_paid boolean NOT NULL DEFAULT false,
 allow_paid_fallback boolean NOT NULL DEFAULT false CHECK (NOT allow_paid_fallback OR allow_paid),
 max_tokens integer NOT NULL DEFAULT 40000 CHECK (max_tokens BETWEEN 1024 AND 500000),
 max_output_tokens integer NOT NULL DEFAULT 2048 CHECK (max_output_tokens BETWEEN 256 AND 4096),
 max_attempts integer NOT NULL DEFAULT 4 CHECK (max_attempts BETWEEN 1 AND 10),
 max_concurrent integer NOT NULL DEFAULT 2 CHECK (max_concurrent BETWEEN 1 AND 2),
 max_spend_micros bigint NOT NULL DEFAULT 0 CHECK (max_spend_micros BETWEEN 0 AND 100000000),
 daily_requests integer NOT NULL DEFAULT 50 CHECK (daily_requests BETWEEN 1 AND 10000),
 CHECK (strategy <> 'manual' OR manual_provider_id IS NOT NULL)
);
INSERT INTO ai_settings DEFAULT VALUES;

CREATE TABLE ai_attempts (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 investigation_id bigint NOT NULL REFERENCES investigations(id),
 provider_id bigint NOT NULL REFERENCES ai_providers(id),
 provider_version bigint NOT NULL,
 provider_name text NOT NULL,
 kind text NOT NULL,
 model text NOT NULL,
 actual_model text NOT NULL DEFAULT '',
 lease_version bigint NOT NULL,
 payload_hash text NOT NULL,
 external boolean NOT NULL,
 fallback boolean NOT NULL,
 reserved_tokens integer NOT NULL,
 reserved_nanos bigint NOT NULL,
 input_tokens integer,
 output_tokens integer,
 estimated_nanos bigint,
 outcome text NOT NULL DEFAULT 'reserved',
 cooldown_until timestamptz,
 created_at timestamptz NOT NULL DEFAULT now(),
 finished_at timestamptz,
 UNIQUE (investigation_id,lease_version)
);
CREATE INDEX ai_attempts_daily ON ai_attempts(created_at);
CREATE INDEX ai_attempts_investigation ON ai_attempts(investigation_id,id DESC);
CREATE INDEX ai_attempts_route ON ai_attempts(provider_id,provider_version,model,cooldown_until);

CREATE TABLE investigation_reports (
 investigation_id bigint PRIMARY KEY REFERENCES investigations(id),
 attempt_id bigint NOT NULL UNIQUE REFERENCES ai_attempts(id),
 schema_version integer NOT NULL DEFAULT 1,
 result jsonb NOT NULL CHECK (octet_length(result::text)<=16384),
 created_at timestamptz NOT NULL DEFAULT now()
);
