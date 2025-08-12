package session

import (
	"context"
	"time"

	"tech-mmo/server/internal/domain/snapshot"
	"tech-mmo/server/internal/ecs"
	pb "tech-mmo/server/proto/proto"
	"tech-mmo/server/socket/transport"
)

// StartSnapshotBroadcaster runs a periodic ticker that pushes ServerSnapshot to all sessions.
func StartSnapshotBroadcaster(ctx context.Context, world *ecs.World, logger transport.Logger) {
	go func() {
		t := time.NewTicker(1 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				sessions := GlobalHub.SnapshotSessions()
				if len(sessions) == 0 && logger != nil {
					logger.Debug("snapshot: no active sessions")
				}
				for id, s := range sessions {
					s.State.Tick++
					snap := snapshot.BuildServerSnapshot(world, s.PlayerID, s.State.Tick)
					s.WriteMu.Lock()
					if err := transport.WritePB(s.Ctx, s.Conn, &pb.Envelope{Payload: &pb.Envelope_ServerSnapshot{ServerSnapshot: snap}}); err != nil {
						if logger != nil {
							logger.Warn("snapshot write error", "session_id", id, "err", err)
						}
					}
					s.WriteMu.Unlock()
				}
			}
		}
	}()
}
