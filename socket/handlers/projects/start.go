package projects

import (
	projectdomain "tech-mmo/server/internal/domain/project"
	"tech-mmo/server/internal/ecs"
	"tech-mmo/server/internal/sim"
	pb "tech-mmo/server/proto/proto"
	"tech-mmo/server/socket/transport"
)

// HandleStart processes legacy StartProduct event: creates a project, assigns it, and ignores local session state.
func HandleStart(world *ecs.World, engine *sim.Engine, env *pb.Envelope, connPlayerID ecs.EntityID, services transport.Services) {
	_, _ = projectdomain.Start(world, engine, env.GetStartProduct().GetName(), env.GetStartProduct().GetTechnologies(), connPlayerID, services.Content)
}
