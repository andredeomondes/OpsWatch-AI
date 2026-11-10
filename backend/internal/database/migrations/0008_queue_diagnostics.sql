CREATE INDEX investigations_updated_at ON investigations (updated_at);
CREATE INDEX investigations_rate_limit_schedule ON investigations (next_run_at,id) WHERE status='Rate Limited';
