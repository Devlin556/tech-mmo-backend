package project

import (
	"tech-mmo/server/internal/ecs"
	"tech-mmo/server/internal/sim"

	"github.com/google/uuid"
)

func newID() string { return uuid.NewString() }

// Create creates a new project with given name and technologies, sets owner external ID and status, and stores it in the world.
// Returns the created entity ID and the external project ID.
func Create(world *ecs.World, name string, technologies []string, ownerExternalID string, status string) (ecs.EntityID, string) {
	projID := newID()
	stages := BuildStagesFromTechnologies(technologies)
	proj := &ecs.ProjectComponent{ProjectID: projID, Name: name, Stages: stages, Status: status, OwnerExternalID: ownerExternalID}
	eid := world.CreateProject(proj)
	return eid, projID
}

// Start creates a new project, assigns it to the provided player, and sets the proper status.
// Returns the created entity ID and the external project ID.
func Start(world *ecs.World, engine *sim.Engine, name string, technologies []string, owner ecs.EntityID) (ecs.EntityID, string) {
	// Read owner external ID from world
	ownerViewID := ""
	if p, ok := world.GetPlayer(owner); ok && p != nil {
		ownerViewID = p.PlayerID
	}
	eid, externalID := Create(world, name, technologies, ownerViewID, "in_progress")
	engine.Assign(eid, owner)
	return eid, externalID
}

// Pause unassigns any player from the project and updates its status.
func Pause(world *ecs.World, engine *sim.Engine, projectExternalID string) {
	for pid, p := range world.Projects() {
		if p.ProjectID == projectExternalID {
			engine.Assign(pid, 0)
			p.Status = "paused"
			break
		}
	}
}

// Resume assigns the given player to the project and updates its status.
func Resume(world *ecs.World, engine *sim.Engine, projectExternalID string, player ecs.EntityID) {
	for pid, p := range world.Projects() {
		if p.ProjectID == projectExternalID {
			engine.Assign(pid, player)
			p.Status = "in_progress"
			break
		}
	}
}
