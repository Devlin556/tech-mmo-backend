package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"tech-mmo/server/internal/bootstrap"
	"tech-mmo/server/internal/config"
	"tech-mmo/server/internal/content"
	"tech-mmo/server/internal/ecs"
	"tech-mmo/server/internal/persistence"
	"tech-mmo/server/internal/server/httpserver"
	"tech-mmo/server/internal/sim"
	"tech-mmo/server/socket/handlers"

	"gorm.io/gorm"
)

// main is responsible only for wiring config, storage, world/engine, routes and lifecycle.

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// Load config
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	// Optional DB
	var dbHandle *gorm.DB
	if cfg.PostgresDSN != "" {
		db, err := persistence.ConnectDSN(cfg.PostgresDSN)
		if err != nil {
			log.Fatalf("db connect: %v", err)
		}
		if err := persistence.AutoMigrate(db); err != nil {
			log.Fatalf("db migrate: %v", err)
		}
		log.Println("db connected and migrated")
		dbHandle = db
	}

	// Load content store
	contentStore, err := content.LoadFromDir(cfg.ContentDir)
	if err != nil {
		log.Fatalf("content load: %v", err)
	}

	// ECS world and engine
	world := ecs.NewWorld()
	// Bootstrap world from DB snapshot (players, projects)
	if err := bootstrap.BootstrapWorldFromDB(ctx, world, dbHandle); err != nil {
		log.Fatalf("bootstrap world: %v", err)
	}
	// Player factory now handled in socket handlers
	engine := sim.NewEngine(world)
	// start global sim loop
	go sim.RunLoop(ctx, engine, 250*time.Millisecond)

	mux := httpserver.NewMux(world, engine, handlers.Services{World: world, Content: contentStore})
	// Background snapshot persister
	persistence.StartSnapshotPersister(ctx, world, dbHandle, 2*time.Second)

	// Start periodic server-snapshot broadcaster for all sessions
	handlers.StartSnapshotBroadcaster(ctx, world)

	srv := &http.Server{Addr: cfg.HTTPAddr, Handler: mux}
	go func() {
		log.Println("listening on :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}
