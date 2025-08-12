package handlers

import (
	"context"
	playerdomain "tech-mmo/server/internal/domain/player"
	projectdomain "tech-mmo/server/internal/domain/project"
	"tech-mmo/server/internal/ecs"
	"tech-mmo/server/internal/sim"
	pb "tech-mmo/server/proto/proto"

	"nhooyr.io/websocket"
)

// HandleCreateProject creates a new project with stages from provided technologies and does not auto-start it.
func HandleCreateProject(ctx context.Context, conn *websocket.Conn, world *ecs.World, engine *sim.Engine, env *pb.Envelope, ownerID ecs.EntityID) error {
	req := env.GetCreateProject()
	ownerExternalID := ""
	if pv := playerdomain.BuildPlayerView(world, ownerID); pv != nil {
		ownerExternalID = pv.Id
	}
	_, externalID := projectdomain.Create(world, req.GetName(), req.GetTechnologies(), ownerExternalID, "planned")
	// Do not assign or start automatically
	return WritePB(ctx, conn, &pb.Envelope{Payload: &pb.Envelope_ProjectCreated{ProjectCreated: &pb.ProjectCreated{Id: externalID}}})
}
