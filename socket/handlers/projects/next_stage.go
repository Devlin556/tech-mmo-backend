package projects

import (
	projectdomain "tech-mmo/server/internal/domain/project"
	"tech-mmo/server/internal/ecs"
	"tech-mmo/server/internal/sim"
)

// HandleNextStage advances the project's stage if the current one is complete, then keeps it assigned to the player.
func HandleNextStage(world *ecs.World, engine *sim.Engine, projectExternalID string, player ecs.EntityID) {
	if id, _, ok := world.GetProjectByExternal(projectExternalID); ok {
		if projectdomain.NextStage(world, id) {
			// Keep assigned to the same player for continuous work on the next stage
			engine.Assign(id, player)
		}
	}
}
