package main

import (
	"context"
	"database/sql"
	"errors"
	"io"
	stdlog "log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/pressly/goose/v3"
	_ "github.com/jackc/pgx/v5/stdlib"
	"gorm.io/gorm"

	"org-structure-api/dbmigrations"
	"org-structure-api/internal/config"
	"org-structure-api/internal/httpserver"
	"org-structure-api/internal/service"
	"org-structure-api/internal/store"
)

func main() {
	ctx := context.Background()
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfg, err := config.Load()
	if err != nil {
		log.Error("config", "err", err)
		os.Exit(1)
	}

	var db *gorm.DB
	var openErr error
	for attempt := 1; attempt <= 30; attempt++ {
		db, openErr = store.OpenPostgres(ctx, cfg.DatabaseURL)
		if openErr == nil {
			break
		}
		log.Warn("db_retry", "attempt", attempt, "err", openErr.Error())
		time.Sleep(time.Second)
	}
	if openErr != nil {
		log.Error("db_open", "err", openErr)
		os.Exit(1)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Error("sql_db", "err", err)
		os.Exit(1)
	}
	if err := runGooseMigrations(ctx, sqlDB); err != nil {
		log.Error("migrate", "err", err)
		os.Exit(1)
	}

	repo := &store.DepartmentRepository{DB: db}
	svc := &service.DepartmentService{Repo: repo}
	h := &httpserver.Handlers{Log: log, Service: svc}
	mux := httpserver.NewMux(h)

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Info("server_listen", "addr", cfg.HTTPAddr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Error("server_exit", "err", err)
		os.Exit(1)
	}
}

func runGooseMigrations(ctx context.Context, sqlDB *sql.DB) error {
	goose.SetBaseFS(dbmigrations.FS)
	defer goose.SetBaseFS(nil)
	goose.SetLogger(stdlog.New(io.Discard, "", 0))
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	return goose.UpContext(ctx, sqlDB, ".")
}
