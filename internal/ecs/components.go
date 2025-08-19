package ecs

// Components
type PlayerComponent struct {
	PlayerID   string
	Skills     map[string]SkillState // skill -> state
	Motivation float64               // 0..100
	Perks      []string              // perk slugs
}

// SkillState tracks level (0..100) and accumulated XP towards next level
type SkillState struct {
	Level int
	XP    float64
}

type ProjectComponent struct {
	ProjectID       string
	Name            string
	CompanyID       string
	Quality         float64
	Status          string // planned, in_progress, paused, done
	OwnerExternalID string

	// New staged workflow
	Stages       []ProjectStageWork
	CurrentStage int // index of the active stage; nextStage must be called to advance
}

// ProjectStageWork models a single stage of development with aggregated complexity and involved technologies
type ProjectStageWork struct {
	Stage        string             // e.g. DESIGN, DEVELOPMENT
	Complexity   float64            // total work units for the stage
	Progress     float64            // 0..Complexity
	Technologies []string           // tech slugs contributing in this stage
	TechWeights  map[string]float64 // optional weights per tech for this stage; fallback to equal if empty
}
