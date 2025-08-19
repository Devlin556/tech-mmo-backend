package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"time"

	"tech-mmo/server/internal/bootstrap"
	"tech-mmo/server/internal/config"
	"tech-mmo/server/internal/content"
	"tech-mmo/server/internal/ecs"
	"tech-mmo/server/internal/logging"
	"tech-mmo/server/internal/persistence"
	"tech-mmo/server/internal/server/httpserver"
	"tech-mmo/server/internal/sim"
	session "tech-mmo/server/socket/handlers/session"
	"tech-mmo/server/socket/transport"

	"gorm.io/gorm"
)

// main is responsible only for wiring config, storage, world/engine, routes and lifecycle.

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// Load config
	cfg, err := config.Load()
	if err != nil {
		logger := logging.New(logging.Config{Level: "info", Format: "pretty"})
		logger.Error("config load failed", "err", err)
		os.Exit(1)
	}
	logger := logging.New(logging.Config{Level: cfg.Log.Level, Format: cfg.Log.Format})

	// Optional DB
	var dbHandle *gorm.DB
	if cfg.PostgresDSN != "" {
		db, err := persistence.ConnectDSN(cfg.PostgresDSN)
		if err != nil {
			logger.Error("db connect", "err", err)
			os.Exit(1)
		}
		if err := persistence.AutoMigrate(db); err != nil {
			logger.Error("db migrate", "err", err)
			os.Exit(1)
		}
		logger.Info("db connected and migrated")
		dbHandle = db
	}

	// Load content store
	contentStore, err := content.LoadFromDir(cfg.ContentDir)
	if err != nil {
		logger.Error("content load", "err", err)
		os.Exit(1)
	}

	// ECS world and engine
	world := ecs.NewWorld()
	// Bootstrap world from DB snapshot (players, projects)
	if err := bootstrap.BootstrapWorldFromDB(ctx, world, dbHandle); err != nil {
		logger.Error("bootstrap world", "err", err)
		os.Exit(1)
	}
	// Player factory now handled in socket handlers
	engine := sim.NewEngine(world, contentStore)
	// start global sim loop
	go sim.RunLoop(ctx, engine, 250*time.Millisecond)

	mux := httpserver.NewMux(world, engine, transport.Services{World: world, Content: contentStore, Logger: logger})
	// Background snapshot persister
	persistence.StartSnapshotPersister(ctx, world, dbHandle, 2*time.Second)

	// Start periodic server-snapshot broadcaster for all sessions
	session.StartSnapshotBroadcaster(ctx, world, logger)

	srv := &http.Server{Addr: cfg.HTTPAddr, Handler: mux}
	go func() {
		logger.Info("listening", "addr", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}
