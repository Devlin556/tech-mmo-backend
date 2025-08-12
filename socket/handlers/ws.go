package handlers

import (
	"context"
	"log"
	"net/http"
	"tech-mmo/server/internal/ecs"
	"tech-mmo/server/internal/sim"
	pb "tech-mmo/server/proto/proto"

	"google.golang.org/protobuf/proto"
	"nhooyr.io/websocket"
)

type SessionState struct {
	Tick    int64
	Product *pb.Product
}

func MakeWSHandler(world *ecs.World, engine *sim.Engine, services Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
		if err != nil {
			log.Printf("accept: %v", err)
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
				return
			}
			var env pb.Envelope
			if err := proto.Unmarshal(data, &env); err != nil {
				log.Printf("unmarshal: %v", err)
				return
			}

			if env.GetConnectRequest() != nil {
				if sessionID == "" {
					sessionID = pseudoID()
				}
				// Register on successful connect
				GlobalHub.Register(sessionID, conn, ctx, st)
				registered = true
				if err := HandleConnectRequest(ctx, conn, world, services, &env, &connPlayerID, sessionID, st); err != nil {
					log.Printf("connect handler: %v", err)
					return
				}
				continue
			}

			if env.GetStartProduct() != nil {
				HandleStartProduct(world, engine, &env, connPlayerID, st)
				continue
			}
			if env.GetCreateProject() != nil {
				if err := HandleCreateProject(ctx, conn, world, engine, &env, connPlayerID); err != nil {
					log.Printf("create project handler: %v", err)
					return
				}
				continue
			}

			if env.GetPauseProject() != nil {
				HandlePauseProject(world, engine, env.GetPauseProject().GetId())
				continue
			}
			if env.GetResumeProject() != nil {
				HandleResumeProject(world, engine, env.GetResumeProject().GetId(), connPlayerID)
				continue
			}
			if env.GetListProjects() != nil {
				if err := HandleListProjects(ctx, conn, world); err != nil {
					log.Printf("list projects handler: %v", err)
					return
				}
				continue
			}

			if env.GetContentRequest() != nil {
				if err := HandleContentRequest(ctx, conn, services); err != nil {
					log.Printf("content handler: %v", err)
					return
				}
				continue
			}
		}
	}
}
