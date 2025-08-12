package handlers

import (
	projectdomain "tech-mmo/server/internal/domain/project"
	"tech-mmo/server/internal/ecs"
	"tech-mmo/server/internal/sim"
	pb "tech-mmo/server/proto/proto"
)

// HandleStartProduct processes legacy StartProduct event: creates a project, assigns it, and updates session state.
func HandleStartProduct(
	world *ecs.World,
	engine *sim.Engine,
	env *pb.Envelope,
	connPlayerID ecs.EntityID,
	st *SessionState,
) {
	// Use domain service to start a new project and assign it
	_, _ = projectdomain.Start(world, engine, env.GetStartProduct().GetName(), env.GetStartProduct().GetTechnologies(), connPlayerID)
	st.Product = &pb.Product{Name: env.GetStartProduct().GetName(), Technologies: append([]string{}, env.GetStartProduct().GetTechnologies()...), ProgressPercent: 0}
}
