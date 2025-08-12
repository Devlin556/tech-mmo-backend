package events

type ProjectCreated struct {
	ProjectID string
}

func (ProjectCreated) Type() string { return "project_created" }

type PlayerLevelUp struct {
	PlayerID string
	Skill    string
	NewLevel float64
}

func (PlayerLevelUp) Type() string { return "player_level_up" }
