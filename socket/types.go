package socket

// Envelope and message types used by websocket handlers
type Envelope struct {
	ConnectRequest *ConnectRequest `json:"connect_request,omitempty"`
	ConnectAck     *ConnectAck     `json:"connect_ack,omitempty"`
	ServerSnapshot *ServerSnapshot `json:"server_snapshot,omitempty"`
	StartProduct   *StartProduct   `json:"start_product,omitempty"`
	ProgressUpdate *ProgressUpdate `json:"progress_update,omitempty"`
	PauseProject   *ProjectRef     `json:"pause_project,omitempty"`
	ResumeProject  *ProjectRef     `json:"resume_project,omitempty"`
	ListProjects   *ListProjects   `json:"list_projects,omitempty"`
	ProjectsList   *ProjectsList   `json:"projects_list,omitempty"`
	ContentRequest *struct{}       `json:"content_request,omitempty"`
	Content        *ContentView    `json:"content,omitempty"`
	CreateProject  *CreateProject  `json:"create_project,omitempty"`
	ProjectCreated *ProjectCreated `json:"project_created,omitempty"`
}

type ConnectRequest struct {
	Token    string `json:"token,omitempty"`
	PlayerID string `json:"player_id,omitempty"`
}
type ConnectAck struct {
	SessionID string `json:"session_id,omitempty"`
}

type ServerSnapshot struct {
	Tick     int64            `json:"tick,omitempty"`
	Product  *Product         `json:"product,omitempty"`
	Player   *PlayerView      `json:"player,omitempty"`
	Projects []ProjectSummary `json:"projects,omitempty"`
	Content  *ContentView     `json:"content,omitempty"`
}

type StartProduct struct {
	Name         string   `json:"name,omitempty"`
	Technologies []string `json:"technologies,omitempty"`
}

// CreateProject is a new request to create a project without auto-starting it
type CreateProject struct {
	Name         string   `json:"name,omitempty"`
	Type         string   `json:"type,omitempty"`
	Subtype      string   `json:"subtype,omitempty"`
	Technologies []string `json:"technologies,omitempty"`
}

// ProjectCreated acknowledges creation and returns the new external project ID
type ProjectCreated struct {
	ID string `json:"id"`
}
type ProgressUpdate struct {
	Name            string `json:"name,omitempty"`
	ProgressPercent int    `json:"progress_percent,omitempty"`
	ProjectID       string `json:"project_id,omitempty"`
}
type Product struct {
	Name            string   `json:"name,omitempty"`
	Technologies    []string `json:"technologies,omitempty"`
	ProgressPercent int      `json:"progress_percent,omitempty"`
}

type PlayerView struct {
	ID     string             `json:"id"`
	Skills map[string]SkillVO `json:"skills"`
	Perks  []string           `json:"perks,omitempty"`
}
type SkillVO struct {
	Level int     `json:"level"`
	XP    float64 `json:"xp"`
}

type ProjectRef struct {
	ID string `json:"id"`
}
type ListProjects struct{}
type ProjectsList struct {
	Items []ProjectSummary `json:"items"`
}
type ProjectSummary struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Status          string `json:"status"`
	ProgressPercent int    `json:"progress_percent"`
}

type ContentView struct {
	ProductTypes []ProductTypeView `json:"product_types"`
	Technologies []TechnologyView  `json:"technologies"`
	Perks        []string          `json:"perks"`
	Features     []string          `json:"features"`
}
type ProductTypeView struct {
	Slug               string   `json:"slug"`
	Name               string   `json:"name"`
	Subtypes           []string `json:"subtypes"`
	RequiredCategories []string `json:"required_categories"`
	RequiredTypes      []string `json:"required_types"`
}
type TechnologyView struct {
	Slug     string   `json:"slug"`
	Name     string   `json:"name"`
	Category string   `json:"category"`
	Type     string   `json:"type"`
	Parent   []string `json:"parent"`
	Children []string `json:"children"`
}
