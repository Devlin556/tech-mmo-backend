package handlers

import (
	projectdomain "tech-mmo/server/internal/domain/project"
	"tech-mmo/server/internal/ecs"
	"tech-mmo/server/internal/sim"
)

// HandlePauseProject pauses the specified project by unassigning the engine and updating status.
func HandlePauseProject(world *ecs.World, engine *sim.Engine, projectID string) {
	projectdomain.Pause(world, engine, projectID)
}

// HandleResumeProject resumes the specified project by assigning the current player and updating status.
func HandleResumeProject(world *ecs.World, engine *sim.Engine, projectID string, connPlayerID ecs.EntityID) {
	projectdomain.Resume(world, engine, projectID, connPlayerID)
}
