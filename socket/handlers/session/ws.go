package session

import (
	"context"
	"fmt"
	"net/http"
	"tech-mmo/server/internal/ecs"
	"tech-mmo/server/internal/sim"
	pb "tech-mmo/server/proto/proto"
	"time"

	"google.golang.org/protobuf/proto"
	"nhooyr.io/websocket"

	// import cross-package handlers and transport

	h "tech-mmo/server/socket/handlers"
	content "tech-mmo/server/socket/handlers/content"
	projects "tech-mmo/server/socket/handlers/projects"
	"tech-mmo/server/socket/transport"
)

type SessionState struct {
	Tick    int64
	Product *pb.Product
}

func MakeWSHandler(world *ecs.World, engine *sim.Engine, services transport.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
		if err != nil {
			if services.Logger != nil {
				services.Logger.Warn("ws accept", "err", err)
			}
			return
		}

		defer func() {
			if services.Logger != nil {
				services.Logger.Debug("ws connection closing")
			}
			conn.Close(websocket.StatusNormalClosure, "")
		}()

		// Set read limit to prevent memory issues
		conn.SetReadLimit(1024 * 1024) // 1MB limit

		ctx, cancel := context.WithCancel(r.Context())
		defer cancel()

		st := &SessionState{}
		var connPlayerID ecs.EntityID
		sessionID := PseudoID() // Generate session ID immediately
		registered := false
		defer func() {
			if registered {
				GlobalHub.Unregister(sessionID)
			}
		}()

		for {
			// Check if context is cancelled before reading
			select {
			case <-ctx.Done():
				if services.Logger != nil {
					services.Logger.Debug("ws context cancelled", "session_id", sessionID)
				}
				if registered {
					GlobalHub.Unregister(sessionID)
				}
				return
			default:
			}

			// Add a timeout for the read operation
			readCtx, readCancel := context.WithTimeout(ctx, 30*time.Second)
			_, data, err := conn.Read(readCtx)
			readCancel()

			if err != nil {
				if services.Logger != nil {
					services.Logger.Warn("ws read", "err", err, "err_type", fmt.Sprintf("%T", err), "session_id", sessionID, "registered", registered)
				}
				// Clean up session on read error
				if registered {
					GlobalHub.Unregister(sessionID)
				}
				return
			}
			var env pb.Envelope
			if err := proto.Unmarshal(data, &env); err != nil {
				if services.Logger != nil {
					services.Logger.Warn("unmarshal", "err", err, "err_type", fmt.Sprintf("%T", err), "session_id", sessionID, "data_len", len(data))
				}
				return
			}

			// Validate that we have a valid message
			if env.Payload == nil {
				if services.Logger != nil {
					services.Logger.Warn("empty envelope", "session_id", sessionID, "data_len", len(data))
				}
				continue
			}

			if env.GetConnectRequest() != nil {
				// Register on successful connect
				GlobalHub.Register(sessionID, conn, ctx, st)
				registered = true
				if err := h.HandleConnectRequest(ctx, conn, world, services, &env, &connPlayerID, sessionID, st.Tick); err != nil {
					if services.Logger != nil {
						services.Logger.Warn("connect failed", "session_id", sessionID, "err", err, "err_type", fmt.Sprintf("%T", err))
					}
					_ = conn.Close(websocket.StatusPolicyViolation, err.Error())
					return
				}
				// set player id for this session for subsequent snapshots
				GlobalHub.SetPlayerID(sessionID, connPlayerID)
				continue
			}

			if env.GetStartProduct() != nil {
				projects.HandleStart(world, engine, &env, connPlayerID, services)
				continue
			}
			if env.GetCreateProject() != nil {
				if err := projects.HandleCreate(ctx, conn, world, engine, &env, connPlayerID, services); err != nil {
					if services.Logger != nil {
						services.Logger.Error("create project", "session_id", sessionID, "player_id", connPlayerID, "err", err, "err_type", fmt.Sprintf("%T", err))
					}
					_ = conn.Close(websocket.StatusInternalError, "create project failed")
					return
				}
				continue
			}

			if env.GetPauseProject() != nil {
				projects.HandlePause(world, engine, env.GetPauseProject().GetId())
				continue
			}
			if env.GetResumeProject() != nil {
				projects.HandleResume(world, engine, env.GetResumeProject().GetId(), connPlayerID)
				continue
			}
			if up := env.GetProgressUpdate(); up != nil && up.GetName() == "next_stage" {
				projects.HandleNextStage(world, engine, up.GetProjectId(), connPlayerID)
				continue
			}
			if env.GetListProjects() != nil {
				if err := projects.HandleList(ctx, conn, world); err != nil {
					if services.Logger != nil {
						services.Logger.Error("list projects", "session_id", sessionID, "err", err, "err_type", fmt.Sprintf("%T", err))
					}
					_ = conn.Close(websocket.StatusInternalError, "list projects failed")
					return
				}
				continue
			}

			if env.GetContentRequest() != nil {
				if err := content.HandleRequest(ctx, conn, services); err != nil {
					if services.Logger != nil {
						services.Logger.Error("content request", "session_id", sessionID, "err", err, "err_type", fmt.Sprintf("%T", err))
					}
					_ = conn.Close(websocket.StatusInternalError, "content fetch failed")
					return
				}
				continue
			}
		}
	}
}
