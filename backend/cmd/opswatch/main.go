package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/andredeomondes/OpsWatch-AI/backend/internal/ai"
	"github.com/andredeomondes/OpsWatch-AI/backend/internal/auth"
	"github.com/andredeomondes/OpsWatch-AI/backend/internal/database"
	"github.com/andredeomondes/OpsWatch-AI/backend/internal/httpapi"
	"github.com/andredeomondes/OpsWatch-AI/backend/internal/investigator"
	"github.com/andredeomondes/OpsWatch-AI/backend/internal/telemetry"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	if len(os.Args) > 1 {
		if os.Args[1] != "recover" {
			fmt.Fprintln(os.Stderr, "Comando desconhecido.")
			os.Exit(2)
		}
		if err := recoverAdmin(os.Args[2:], os.Stdin, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if err := run(logger); err != nil {
		logger.Error("opswatch stopped", "error", err.Error())
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	client, err := telemetry.NewClient(os.Getenv("OPSWATCH_SOURCE_TARGETS"))
	if err != nil {
		return err
	}
	aiClient, err := ai.NewClient(os.Getenv("OPSWATCH_AI_TARGETS"), os.Getenv("OPSWATCH_AI_KEY"))
	if err != nil {
		return err
	}
	proxies, err := httpapi.ParseTrustedProxies(os.Getenv("OPSWATCH_TRUSTED_PROXIES"))
	if err != nil {
		return err
	}
	config := httpapi.Config{
		TrustedProxies:    proxies,
		AI:                aiClient,
		AlertmanagerToken: os.Getenv("OPSWATCH_ALERTMANAGER_TOKEN"),
		Telemetry:         client,
		Origin:            os.Getenv("OPSWATCH_ORIGIN"),
		BootstrapToken:    os.Getenv("OPSWATCH_BOOTSTRAP_TOKEN"),
		StaticDir:         os.Getenv("OPSWATCH_STATIC_DIR"),
	}
	if config.Origin == "" {
		config.Origin = "http://127.0.0.1:8080"
	}
	if err := config.Validate(); err != nil {
		return err
	}
	if config.StaticDir != "" {
		if _, err := os.Stat(config.StaticDir + "/index.html"); err != nil {
			return errors.New("frontend index.html is unavailable")
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	startup, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	pool, err := pgxpool.New(startup, os.Getenv("DATABASE_URL"))
	if err != nil {
		return errors.New("invalid PostgreSQL connection configuration")
	}
	defer pool.Close()
	if err := database.Migrate(startup, pool); err != nil {
		return fmt.Errorf("PostgreSQL startup failed (%T)", err)
	}
	store := database.Store{Pool: pool}
	workerContext, cancelWorkers := context.WithCancel(ctx)
	maintenanceDone := make(chan struct{})
	go func() {
		defer close(maintenanceDone)
		retentionWorker(workerContext, store, logger)
	}()
	workersDone := make(chan struct{})
	workerID, _ := auth.NewToken()
	go func() {
		defer close(workersDone)
		investigator.Worker{Store: store, Client: client, Logger: logger,
			Analysis: &investigator.Analyzer{Store: store, Client: aiClient}}.Run(workerContext, workerID)
	}()
	defer func() {
		cancelWorkers()
		<-workersDone
		<-maintenanceDone
	}()

	addr := os.Getenv("OPSWATCH_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	server := &http.Server{
		Addr:              addr,
		Handler:           httpapi.New(store, logger, config),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	done := make(chan error, 1)
	go func() {
		logger.Info("starting HTTP server", "address", addr)
		done <- server.ListenAndServe()
	}()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdown)
	}
}
