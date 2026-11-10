#!/bin/sh
# Run inside the disposable PostgreSQL container after tests/e2e/ai.cjs.
set -eu
export PGUSER=opswatch
fixture=$(psql -XAt -v ON_ERROR_STOP=1 -d opswatch -c "SELECT EXISTS (SELECT 1 FROM local_users WHERE email='admin@example.test') AND EXISTS (SELECT 1 FROM investigation_reports) AND EXISTS (SELECT 1 FROM ai_providers WHERE name='Restore fixture provider' AND secret IS NOT NULL)")
test "$fixture" = t || { echo "Expected the isolated AI E2E fixture." >&2; exit 1; }

psql -X -q -v ON_ERROR_STOP=1 -d opswatch <<'SQL'
WITH service AS (
 INSERT INTO services(name,environment,description) VALUES ('Backup load fixture','synthetic','') RETURNING id
), created AS (
 INSERT INTO incidents(service_id,group_key,title,description,severity,status)
 SELECT service.id,'backup-'||n,'Backup synthetic incident',repeat('Synthetic data ',32),2,'Triggered'
 FROM service,generate_series(1,1000) n RETURNING id
), jobs AS (
 INSERT INTO investigations(incident_id,requested_by,status,step,next_run_at)
 SELECT id,(SELECT id FROM local_users WHERE email='admin@example.test'),
 CASE WHEN row_number() OVER (ORDER BY id)<=100 THEN 'Queued' ELSE 'Cancelled' END,
 1,now()+interval '1 day' FROM created RETURNING id,incident_id
), timeline AS (
 INSERT INTO incident_history(incident_id,kind,detail) SELECT id,'opened','Synthetic fixture' FROM created
), events AS (
 INSERT INTO investigation_events(investigation_id,step,kind) SELECT id,0,'checkpoint' FROM jobs
)
INSERT INTO investigation_checkpoints(investigation_id,step,output)
 SELECT id,0,'{"summary":"Synthetic backup fixture"}' FROM jobs;
SQL

target="audit_restore_$(date +%s)_$$"
dump=$(mktemp)
trap 'rm -f "$dump"' EXIT
pg_dump --format=custom --no-owner --no-acl --file="$dump" --dbname=opswatch
createdb --template=template0 "$target"
pg_restore --exit-on-error --single-transaction --no-owner --no-acl --dbname="$target" "$dump"

fingerprint() {
  psql -XAt -v ON_ERROR_STOP=1 -d "$1" <<'SQL'
SELECT 'migrations', count(*), md5(string_agg(version, ',' ORDER BY version)) FROM schema_migrations
UNION ALL SELECT 'users', count(*), md5(string_agg(to_jsonb(u)::text, ',' ORDER BY id)) FROM local_users u
UNION ALL SELECT 'sessions', count(*), md5(string_agg(to_jsonb(s)::text, ',' ORDER BY token_hash)) FROM local_sessions s
UNION ALL SELECT 'security_events', count(*), md5(string_agg(to_jsonb(a)::text, ',' ORDER BY id)) FROM account_security_events a
UNION ALL SELECT 'incidents', count(*), md5(string_agg(to_jsonb(i)::text, ',' ORDER BY id)) FROM incidents i
UNION ALL SELECT 'incident_history', count(*), md5(string_agg(to_jsonb(h)::text, ',' ORDER BY id)) FROM incident_history h
UNION ALL SELECT 'investigations', count(*), md5(string_agg(to_jsonb(j)::text, ',' ORDER BY id)) FROM investigations j
UNION ALL SELECT 'jobs_pending', count(*), md5(string_agg(to_jsonb(j)::text, ',' ORDER BY id)) FROM investigations j WHERE status='Queued'
UNION ALL SELECT 'investigation_events', count(*), md5(string_agg(to_jsonb(e)::text, ',' ORDER BY id)) FROM investigation_events e
UNION ALL SELECT 'providers', count(*), md5(string_agg(to_jsonb(p)::text, ',' ORDER BY id)) FROM ai_providers p
UNION ALL SELECT 'ai_settings', count(*), md5(string_agg(to_jsonb(s)::text, ',' ORDER BY singleton)) FROM ai_settings s
UNION ALL SELECT 'evidence', count(*), md5(string_agg(to_jsonb(e)::text, ',' ORDER BY id)) FROM investigation_evidence e
UNION ALL SELECT 'checkpoints', count(*), md5(string_agg(to_jsonb(c)::text, ',' ORDER BY investigation_id,step)) FROM investigation_checkpoints c
UNION ALL SELECT 'reports', count(*), md5(string_agg(to_jsonb(r)::text, ',' ORDER BY investigation_id)) FROM investigation_reports r
UNION ALL SELECT 'attempts', count(*), md5(string_agg(to_jsonb(a)::text, ',' ORDER BY id)) FROM ai_attempts a
UNION ALL SELECT 'privacy', count(*), md5(string_agg(to_jsonb(p)::text, ',' ORDER BY singleton)) FROM investigation_privacy p
ORDER BY 1;
SQL
}

source_fingerprint=$(fingerprint opswatch)
restored_fingerprint=$(fingerprint "$target")
test "$source_fingerprint" = "$restored_fingerprint"
echo "Backup and restore verified in $target"
printf '%s\n' "$restored_fingerprint" | cut -d '|' -f1,2
printf 'RESTORED_DB=%s\n' "$target"
