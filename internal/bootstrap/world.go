package bootstrap

import (
	"context"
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
			for _, st := range pr.Stages {
				stages = append(stages, ecs.ProjectStageWork{Stage: st.Stage, Complexity: st.Complexity, Progress: st.Progress})
			}
			proj := &ecs.ProjectComponent{
				ProjectID:       pr.Project.ExternalID,
				Name:            pr.Project.Name,
				CompanyID:       pr.Project.CompanyID,
				OwnerExternalID: pr.Project.OwnerExternalID,
				Status:          pr.Project.Status,
				Quality:         pr.Project.Quality,
				Stages:          stages,
			}
			world.UpsertProjectFromExternal(proj)
		}
	} else if err != nil {
		return err
	}

	return nil
}
