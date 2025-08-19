package session

import (
	"context"
	"fmt"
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
					// Check if connection is still valid
					if s.Conn == nil || s.Closed {
						if logger != nil {
							logger.Debug("removing invalid session", "session_id", id, "conn_nil", s.Conn == nil, "closed", s.Closed)
						}
						GlobalHub.Unregister(id)
						continue
					}

					// Check if context is cancelled
					select {
					case <-s.Ctx.Done():
						if logger != nil {
							logger.Debug("removing cancelled session", "session_id", id)
						}
						GlobalHub.Unregister(id)
						continue
					default:
					}

					s.State.Tick++
					snap := snapshot.BuildServerSnapshot(world, s.PlayerID, s.State.Tick)

					// Use a timeout for the write operation
					writeCtx, cancel := context.WithTimeout(s.Ctx, 2*time.Second)
					s.WriteMu.Lock()
					err := transport.WritePB(writeCtx, s.Conn, &pb.Envelope{Payload: &pb.Envelope_ServerSnapshot{ServerSnapshot: snap}})
					s.WriteMu.Unlock()
					cancel()

					if err != nil {
						if logger != nil {
							logger.Warn("snapshot write error", "session_id", id, "err", err, "err_type", fmt.Sprintf("%T", err))
						}
						// Remove broken connection
						GlobalHub.Unregister(id)
					}
				}
			}
		}
	}()
}
