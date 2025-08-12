package systems

import (
	"tech-mmo/server/internal/ecs"
	"time"
)

// System is a domain system that advances the simulation.
type System interface {
	Tick(world *ecs.World, dt time.Duration)
}
