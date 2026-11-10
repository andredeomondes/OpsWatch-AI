package database

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestMigrationAndSetupStatus(t *testing.T) {
	url := os.Getenv("OPSWATCH_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("requires an empty disposable PostgreSQL database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal("invalid test database configuration")
	}
	defer pool.Close()

	var existing bool
	if err := pool.QueryRow(ctx, "SELECT to_regclass('instance') IS NOT NULL OR to_regclass('schema_migrations') IS NOT NULL").Scan(&existing); err != nil {
		t.Fatal(err)
	}
	if existing {
		t.Fatal("test requires a fresh database")
	}

	results := make(chan error, 2)
	for range 2 {
		go func() { results <- Migrate(ctx, pool) }()
	}
	for range 2 {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	store := Store{Pool: pool}
	initialized, err := store.Initialized(ctx)
	if err != nil || initialized {
		t.Fatalf("new instance: initialized=%v, error=%v", initialized, err)
	}
	if _, err := pool.Exec(ctx, "INSERT INTO instance (initialized_at) VALUES (now())"); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	initialized, err = store.Initialized(ctx)
	if err != nil || !initialized {
		t.Fatalf("existing instance: initialized=%v, error=%v", initialized, err)
	}
}

func TestUpgradeKeepsExistingInvestigation(t *testing.T) {
	url := os.Getenv("OPSWATCH_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("requires a disposable PostgreSQL database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal("invalid test database configuration")
	}
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	schema := fmt.Sprintf("upgrade_test_%d", time.Now().UnixNano())
	if _, err := pool.Exec(ctx, "CREATE SCHEMA "+pgx.Identifier{schema}.Sanitize()); err != nil {
		t.Fatal(err)
	}
	isolatedConfig := config.Copy()
	isolatedConfig.ConnConfig.RuntimeParams["search_path"] = schema
	isolated, err := pgxpool.NewWithConfig(ctx, isolatedConfig)
	if err != nil {
		t.Fatal(err)
	}
	defer isolated.Close()

	if _, err := isolated.Exec(ctx, "CREATE TABLE schema_migrations (version text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())"); err != nil {
		t.Fatal(err)
	}
	files, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		if file >= "migrations/0007" {
			break
		}
		raw, err := migrations.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := isolated.Exec(ctx, string(raw)); err != nil {
			t.Fatal(err)
		}
		if _, err := isolated.Exec(ctx, "INSERT INTO schema_migrations (version) VALUES ($1)", file); err != nil {
			t.Fatal(err)
		}
	}
	var id int64
	if err := isolated.QueryRow(ctx, `WITH
  actor AS (INSERT INTO local_users (name,email,password_hash,role) VALUES ('Fixture','fixture@example.test','fixture','Administrator') RETURNING id),
  service AS (INSERT INTO services (name,environment) VALUES ('Checkout','test') RETURNING id),
  incident AS (INSERT INTO incidents (service_id,group_key,title,description,severity,status)
    SELECT id,'test','Checkout','',0,'Triggered' FROM service RETURNING id)
  INSERT INTO investigations (incident_id,requested_by,status,step)
  SELECT incident.id,actor.id,'Waiting for Provider',7 FROM incident,actor RETURNING id`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if _, err := isolated.Exec(ctx, `INSERT INTO investigation_checkpoints (investigation_id,step,output)
  SELECT $1,step,'{"summary":"previous checkpoint"}' FROM generate_series(0,6) step`, id); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(ctx, isolated); err != nil {
		t.Fatal(err)
	}
	var status string
	var step, saved int
	if err := isolated.QueryRow(ctx, `SELECT status,step,(SELECT count(*) FROM investigation_checkpoints
  WHERE investigation_id=i.id AND output->>'summary'='previous checkpoint') FROM investigations i WHERE id=$1`, id).
		Scan(&status, &step, &saved); err != nil {
		t.Fatal(err)
	}
	if status != "Waiting for Provider" || step != 7 || saved != 7 {
		t.Fatalf("upgrade changed the existing investigation: status=%s step=%d checkpoints=%d", status, step, saved)
	}
}
