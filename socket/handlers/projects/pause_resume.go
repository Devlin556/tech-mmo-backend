package projects

import (
	projectdomain "tech-mmo/server/internal/domain/project"
	"tech-mmo/server/internal/ecs"
	"tech-mmo/server/internal/sim"
)

func HandlePause(world *ecs.World, engine *sim.Engine, projectID string) {
	projectdomain.Pause(world, engine, projectID)
}

func HandleResume(world *ecs.World, engine *sim.Engine, projectID string, connPlayerID ecs.EntityID) {
	projectdomain.Resume(world, engine, projectID, connPlayerID)
}
