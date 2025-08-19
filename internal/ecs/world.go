package ecs

import (
	"sync"
)

type EntityIndex struct {
	nextID EntityID
}

func (e *EntityIndex) Next() EntityID {
	e.nextID++
	return e.nextID
}

type World struct {
	mu sync.RWMutex

	index             EntityIndex
	players           map[EntityID]*PlayerComponent
	projects          map[EntityID]*ProjectComponent
	playerByExternal  map[string]EntityID
	projectByExternal map[string]EntityID
}

func NewWorld() *World {
	return &World{
		players:           make(map[EntityID]*PlayerComponent),
		projects:          make(map[EntityID]*ProjectComponent),
		playerByExternal:  make(map[string]EntityID),
		projectByExternal: make(map[string]EntityID),
	}
}

func (w *World) CreatePlayer(p *PlayerComponent) EntityID {
	w.mu.Lock()
	defer w.mu.Unlock()
	id := w.index.Next()
	w.players[id] = p
	if p.PlayerID != "" {
		w.playerByExternal[p.PlayerID] = id
	}
	return id
}

func (w *World) CreatePlayerWithExternal(externalID string, p *PlayerComponent) EntityID {
	p.PlayerID = externalID
	return w.CreatePlayer(p)
}

func (w *World) GetOrCreatePlayerByExternal(externalID string, factory func() *PlayerComponent) EntityID {
	w.mu.RLock()
	if eid, ok := w.playerByExternal[externalID]; ok {
		w.mu.RUnlock()
		return eid
	}
	w.mu.RUnlock()
	// create
	w.mu.Lock()
	defer w.mu.Unlock()
	if eid, ok := w.playerByExternal[externalID]; ok {
		return eid
	}
	id := w.index.Next()
	p := factory()
	p.PlayerID = externalID
	w.players[id] = p
	w.playerByExternal[externalID] = id
	return id
}

func (w *World) CreateProject(p *ProjectComponent) EntityID {
	w.mu.Lock()
	defer w.mu.Unlock()
	id := w.index.Next()
	w.projects[id] = p
	if p.ProjectID != "" {
		w.projectByExternal[p.ProjectID] = id
	}
	return id
}

func (w *World) GetPlayer(id EntityID) (*PlayerComponent, bool) {
	w.mu.RLock()
	defer w.mu.RUnlock()
	p, ok := w.players[id]
	return p, ok
}

func (w *World) GetProject(id EntityID) (*ProjectComponent, bool) {
	w.mu.RLock()
	defer w.mu.RUnlock()
	p, ok := w.projects[id]
	return p, ok
}

func (w *World) Players() map[EntityID]*PlayerComponent   { return w.players }
func (w *World) Projects() map[EntityID]*ProjectComponent { return w.projects }

// Snapshot returns deep copies of players and projects for safe use outside locks
func (w *World) Snapshot() (players []PlayerComponent, projects []ProjectComponent) {
	w.mu.RLock()
	defer w.mu.RUnlock()

	players = make([]PlayerComponent, 0, len(w.players))
	for _, p := range w.players {
		cp := PlayerComponent{
			PlayerID:   p.PlayerID,
			Skills:     make(map[string]SkillState, len(p.Skills)),
			Motivation: p.Motivation,
			Perks:      make([]string, len(p.Perks)),
		}
		for k, v := range p.Skills {
			cp.Skills[k] = v
		}
		copy(cp.Perks, p.Perks)
		players = append(players, cp)
	}

	projects = make([]ProjectComponent, 0, len(w.projects))
	for _, pr := range w.projects {
		cpr := ProjectComponent{
			ProjectID:       pr.ProjectID,
			Name:            pr.Name,
			CompanyID:       pr.CompanyID,
			Quality:         pr.Quality,
			Status:          pr.Status,
			OwnerExternalID: pr.OwnerExternalID,
			Stages:          make([]ProjectStageWork, len(pr.Stages)),
		}
		copy(cpr.Stages, pr.Stages)
		cpr.CurrentStage = pr.CurrentStage
		projects = append(projects, cpr)
	}
	return
}

// UpsertProjectFromExternal ensures a project identified by external ProjectID exists and updates fields
func (w *World) UpsertProjectFromExternal(p *ProjectComponent) EntityID {
	w.mu.Lock()
	defer w.mu.Unlock()
	if id, ok := w.projectByExternal[p.ProjectID]; ok {
		existing := w.projects[id]
		existing.Name = p.Name
		existing.Status = p.Status
		existing.Quality = p.Quality
		existing.CompanyID = p.CompanyID
		existing.OwnerExternalID = p.OwnerExternalID
		existing.CurrentStage = p.CurrentStage
		existing.Stages = make([]ProjectStageWork, len(p.Stages))
		copy(existing.Stages, p.Stages)
		return id
	}
	id := w.index.Next()
	w.projects[id] = p
	if p.ProjectID != "" {
		w.projectByExternal[p.ProjectID] = id
	}
	return id
}

// GetProjectByExternal returns project by its external ID if present
func (w *World) GetProjectByExternal(external string) (EntityID, *ProjectComponent, bool) {
	w.mu.RLock()
	defer w.mu.RUnlock()
	id, ok := w.projectByExternal[external]
	if !ok {
		return 0, nil, false
	}
	return id, w.projects[id], true
}
