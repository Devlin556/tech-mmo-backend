package projects

import (
	"context"
	playerdomain "tech-mmo/server/internal/domain/player"
	projectdomain "tech-mmo/server/internal/domain/project"
	"tech-mmo/server/internal/ecs"
	"tech-mmo/server/internal/sim"
	pb "tech-mmo/server/proto/proto"
	"tech-mmo/server/socket/transport"

	"nhooyr.io/websocket"
)

// HandleCreate creates a new project with stages from provided technologies and does not auto-start it.
func HandleCreate(ctx context.Context, conn *websocket.Conn, world *ecs.World, engine *sim.Engine, env *pb.Envelope, ownerID ecs.EntityID, services transport.Services) error {
	req := env.GetCreateProject()
	ownerExternalID := ""
	if pv := playerdomain.BuildPlayerView(world, ownerID); pv != nil {
		ownerExternalID = pv.Id
	}
	_, externalID := projectdomain.Create(world, req.GetName(), req.GetTechnologies(), ownerExternalID, "planned", services.Content)
	// best-effort success log via ws-level logger is handled by caller; we log here too if available in ctx
	return transport.WritePB(ctx, conn, &pb.Envelope{Payload: &pb.Envelope_ProjectCreated{ProjectCreated: &pb.ProjectCreated{Id: externalID}}})
}
