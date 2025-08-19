package sim

import (
	"sync"
	"tech-mmo/server/internal/content"
	"tech-mmo/server/internal/ecs"
	sys "tech-mmo/server/internal/systems"
	"tech-mmo/server/internal/systems/development"
	"time"
)

type Assignment map[ecs.EntityID]ecs.EntityID // project -> player

type Engine struct {
	World   *ecs.World
	mu      sync.RWMutex
	assign  Assignment
	systems []sys.System
}

func NewEngine(w *ecs.World, contentStore *content.Store) *Engine {
	e := &Engine{World: w, assign: make(Assignment)}
	// Register domain systems
	prog := development.NewProgressSystem(e.snapshotAssignments, contentStore)
	e.systems = append(e.systems, prog)
	return e
}

func (e *Engine) Assign(project ecs.EntityID, player ecs.EntityID) {
	e.mu.Lock()
	if player == 0 {
		delete(e.assign, project)
	} else {
		e.assign[project] = player
	}
	e.mu.Unlock()
}

func (e *Engine) snapshotAssignments() map[ecs.EntityID]ecs.EntityID {
	e.mu.RLock()
	defer e.mu.RUnlock()
	snap := make(Assignment, len(e.assign))
	for k, v := range e.assign {
		snap[k] = v
	}
	return snap
}

func (e *Engine) Tick(dt time.Duration) {
	for _, s := range e.systems {
		s.Tick(e.World, dt)
	}
}
