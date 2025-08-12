package persistence

import (
	"context"
	"time"

	"tech-mmo/server/internal/ecs"

	"gorm.io/gorm"
)

// StartSnapshotPersister periodically snapshots world state and persists it to the database.
func StartSnapshotPersister(ctx context.Context, world *ecs.World, db *gorm.DB, interval time.Duration) {
	go func() {
		t := time.NewTicker(interval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				players, projects := world.Snapshot()
				_ = PersistSnapshot(ctx, db, players, projects)
			}
		}
	}()
}
