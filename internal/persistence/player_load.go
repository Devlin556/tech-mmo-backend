package persistence

import (
	"context"

	"gorm.io/gorm"
)

type LoadedPlayer struct {
	Player Player
	Skills []PlayerSkill
}

func LoadPlayerWithSkills(ctx context.Context, db *gorm.DB, externalID string) (*LoadedPlayer, error) {
	if db == nil {
		return nil, nil
	}
	var p Player
	if err := db.WithContext(ctx).Where("external_id = ?", externalID).First(&p).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	var skills []PlayerSkill
	if err := db.WithContext(ctx).Where("player_id = ?", p.ID).Find(&skills).Error; err != nil {
		return nil, err
	}
	return &LoadedPlayer{Player: p, Skills: skills}, nil
}

type LoadedProject struct {
	Project Project
	Stages  []ProjectStage
}

func LoadProjectsForOwner(ctx context.Context, db *gorm.DB, ownerExternalID string) ([]LoadedProject, error) {
	if db == nil {
		return nil, nil
	}
	var rows []Project
	if err := db.WithContext(ctx).Where("owner_external_id = ?", ownerExternalID).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]LoadedProject, 0, len(rows))
	for _, pr := range rows {
		var stages []ProjectStage
		if err := db.WithContext(ctx).Where("project_id = ?", pr.ID).Find(&stages).Error; err != nil {
			return nil, err
		}
		out = append(out, LoadedProject{Project: pr, Stages: stages})
	}
	return out, nil
}

// LoadAllPlayersWithSkills returns all players with their skills
func LoadAllPlayersWithSkills(ctx context.Context, db *gorm.DB) ([]LoadedPlayer, error) {
	if db == nil {
		return nil, nil
	}
	var players []Player
	if err := db.WithContext(ctx).Find(&players).Error; err != nil {
		return nil, err
	}
	out := make([]LoadedPlayer, 0, len(players))
	for _, p := range players {
		var skills []PlayerSkill
		if err := db.WithContext(ctx).Where("player_id = ?", p.ID).Find(&skills).Error; err != nil {
			return nil, err
		}
		out = append(out, LoadedPlayer{Player: p, Skills: skills})
	}
	return out, nil
}

// LoadAllProjects returns all projects with their stages
func LoadAllProjects(ctx context.Context, db *gorm.DB) ([]LoadedProject, error) {
	if db == nil {
		return nil, nil
	}
	var rows []Project
	if err := db.WithContext(ctx).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]LoadedProject, 0, len(rows))
	for _, pr := range rows {
		var stages []ProjectStage
		if err := db.WithContext(ctx).Where("project_id = ?", pr.ID).Find(&stages).Error; err != nil {
			return nil, err
		}
		out = append(out, LoadedProject{Project: pr, Stages: stages})
	}
	return out, nil
}
