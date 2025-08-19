package bootstrap

import (
	"context"
	"encoding/json"
	"tech-mmo/server/internal/ecs"
	"tech-mmo/server/internal/persistence"

	"gorm.io/gorm"
)

// BootstrapWorldFromDB loads players with skills and projects with stages from DB
// and populates the ECS world accordingly. It is safe to call with nil DB.
func BootstrapWorldFromDB(ctx context.Context, world *ecs.World, db *gorm.DB) error {
	if db == nil {
		return nil
	}

	if loadedPlayers, err := persistence.LoadAllPlayersWithSkills(ctx, db); err == nil {
		for _, lp := range loadedPlayers {
			skills := map[string]ecs.SkillState{}
			for _, sk := range lp.Skills {
				skills[sk.Tech] = ecs.SkillState{Level: sk.Level, XP: sk.XP}
			}
			p := &ecs.PlayerComponent{PlayerID: lp.Player.ExternalID, Skills: skills, Motivation: lp.Player.Motivation}
			world.CreatePlayerWithExternal(lp.Player.ExternalID, p)
		}
	} else if err != nil {
		return err
	}

	if loadedProjects, err := persistence.LoadAllProjects(ctx, db); err == nil {
		for _, pr := range loadedProjects {
			stages := make([]ecs.ProjectStageWork, 0, len(pr.Stages))
			currentStage := -1
			for _, st := range pr.Stages {
				// Parse technologies from JSON
				var technologies []string
				if st.Technologies != "" {
					json.Unmarshal([]byte(st.Technologies), &technologies)
				}

				// Parse tech weights from JSON
				var techWeights map[string]float64
				if st.TechWeights != "" {
					json.Unmarshal([]byte(st.TechWeights), &techWeights)
				}

				stages = append(stages, ecs.ProjectStageWork{
					Stage:        st.Stage,
					Complexity:   st.Complexity,
					Progress:     st.Progress,
					Technologies: technologies,
					TechWeights:  techWeights,
				})

				// Get current stage from the first stage that has it set
				if currentStage == -1 && st.CurrentStage >= 0 {
					currentStage = st.CurrentStage
				}
			}
			proj := &ecs.ProjectComponent{
				ProjectID:       pr.Project.ExternalID,
				Name:            pr.Project.Name,
				CompanyID:       pr.Project.CompanyID,
				OwnerExternalID: pr.Project.OwnerExternalID,
				Status:          pr.Project.Status,
				Quality:         pr.Project.Quality,
				Stages:          stages,
				CurrentStage:    currentStage,
			}
			world.UpsertProjectFromExternal(proj)
		}
	} else if err != nil {
		return err
	}

	return nil
}
