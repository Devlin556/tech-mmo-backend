package handlers

import (
	"context"
	"time"

	"log"
	"tech-mmo/server/internal/domain/snapshot"
	"tech-mmo/server/internal/ecs"
	pb "tech-mmo/server/proto/proto"
)

// StartSnapshotBroadcaster runs a periodic ticker that pushes ServerSnapshot to all sessions.
func StartSnapshotBroadcaster(ctx context.Context, world *ecs.World) {
	go func() {
		t := time.NewTicker(1 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				sessions := GlobalHub.SnapshotSessions()
				// Debug: log number of sessions
				if len(sessions) == 0 {
					log.Printf("snapshot: no active sessions")
				}
				for id, s := range sessions {
					s.State.Tick++
					snap := snapshot.BuildServerSnapshot(world, s.PlayerID, s.State.Tick)
					s.WriteMu.Lock()
					if err := WritePB(s.Ctx, s.Conn, &pb.Envelope{Payload: &pb.Envelope_ServerSnapshot{ServerSnapshot: snap}}); err != nil {
						log.Printf("snapshot: write error for session %s: %v", id, err)
					}
					s.WriteMu.Unlock()
				}
			}
		}
	}()
}
