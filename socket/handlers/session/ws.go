package session

import (
	"context"
	"net/http"
	"tech-mmo/server/internal/ecs"
	"tech-mmo/server/internal/sim"
	pb "tech-mmo/server/proto/proto"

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
		defer conn.Close(websocket.StatusNormalClosure, "")

		ctx, cancel := context.WithCancel(r.Context())
		defer cancel()

		st := &SessionState{}
		var connPlayerID ecs.EntityID
		sessionID := ""
		registered := false
		defer func() {
			if registered {
				GlobalHub.Unregister(sessionID)
			}
		}()

		for {
			_, data, err := conn.Read(ctx)
			if err != nil {
				if services.Logger != nil {
					services.Logger.Warn("ws read", "err", err)
				}
				return
			}
			var env pb.Envelope
			if err := proto.Unmarshal(data, &env); err != nil {
				if services.Logger != nil {
					services.Logger.Warn("unmarshal", "err", err)
				}
				return
			}

			if env.GetConnectRequest() != nil {
				if sessionID == "" {
					sessionID = PseudoID()
				}
				// Register on successful connect
				GlobalHub.Register(sessionID, conn, ctx, st)
				registered = true
				if err := h.HandleConnectRequest(ctx, conn, world, services, &env, &connPlayerID, sessionID, st.Tick); err != nil {
					if services.Logger != nil {
						services.Logger.Warn("connect failed", "session_id", sessionID, "err", err)
					}
					_ = conn.Close(websocket.StatusPolicyViolation, err.Error())
					return
				}
				// set player id for this session for subsequent snapshots
				GlobalHub.SetPlayerID(sessionID, connPlayerID)
				continue
			}

			if env.GetStartProduct() != nil {
				projects.HandleStart(world, engine, &env, connPlayerID)
				continue
			}
			if env.GetCreateProject() != nil {
				if err := projects.HandleCreate(ctx, conn, world, engine, &env, connPlayerID); err != nil {
					if services.Logger != nil {
						services.Logger.Error("create project", "session_id", sessionID, "player_id", connPlayerID, "err", err)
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
			if env.GetListProjects() != nil {
				if err := projects.HandleList(ctx, conn, world); err != nil {
					if services.Logger != nil {
						services.Logger.Error("list projects", "session_id", sessionID, "err", err)
					}
					_ = conn.Close(websocket.StatusInternalError, "list projects failed")
					return
				}
				continue
			}

			if env.GetContentRequest() != nil {
				if err := content.HandleRequest(ctx, conn, services); err != nil {
					if services.Logger != nil {
						services.Logger.Error("content request", "session_id", sessionID, "err", err)
					}
					_ = conn.Close(websocket.StatusInternalError, "content fetch failed")
					return
				}
				continue
			}
		}
	}
}
