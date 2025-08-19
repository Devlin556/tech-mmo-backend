package persistence

import (
	"context"
	"encoding/json"
	"strings"
	"tech-mmo/server/internal/ecs"

	"gorm.io/gorm"
)

// PersistSnapshot upserts players with skills and projects with stages
func PersistSnapshot(ctx context.Context, db *gorm.DB, players []ecs.PlayerComponent, projects []ecs.ProjectComponent) error {
	if db == nil {
		return nil
	}

	// Players
	for _, p := range players {
		var row Player
		if err := db.WithContext(ctx).Where("external_id = ?", p.PlayerID).First(&row).Error; err != nil {
			if strings.Contains(err.Error(), "record not found") {
				row = Player{ExternalID: p.PlayerID, Motivation: p.Motivation}
				if err := db.WithContext(ctx).Create(&row).Error; err != nil {
					return err
				}
			} else if err != nil && err != gorm.ErrRecordNotFound {
				return err
			}
		}
		// Update motivation
		db.WithContext(ctx).Model(&row).Update("motivation", p.Motivation)

		// Skills: update existing or create missing, do not delete others
		for tech, st := range p.Skills {
			var existing PlayerSkill
			err := db.WithContext(ctx).Where("player_id = ? AND tech = ?", row.ID, tech).First(&existing).Error
			if err == nil {
				// update
				existing.Level = st.Level
				existing.XP = st.XP
				if e := db.WithContext(ctx).Save(&existing).Error; e != nil {
					return e
				}
				continue
			}
			if err != nil && (strings.Contains(err.Error(), "record not found") || err == gorm.ErrRecordNotFound) {
				// create
				sk := PlayerSkill{PlayerID: row.ID, Tech: tech, Level: st.Level, XP: st.XP}
				if e := db.WithContext(ctx).Create(&sk).Error; e != nil {
					return e
				}
				continue
			}
			if err != nil {
				return err
			}
		}
	}

	// Projects
	for _, pr := range projects {
		var row Project
		lookupKey := pr.ProjectID
		if lookupKey == "" {
			lookupKey = pr.Name
		}
		if err := db.WithContext(ctx).Where("external_id = ?", lookupKey).First(&row).Error; err != nil {
			if strings.Contains(err.Error(), "record not found") || err == gorm.ErrRecordNotFound {
				row = Project{ExternalID: lookupKey, Name: pr.Name, CompanyID: pr.CompanyID, OwnerExternalID: pr.OwnerExternalID, Status: pr.Status, Quality: pr.Quality}
				if err := db.WithContext(ctx).Create(&row).Error; err != nil {
					return err
				}
			} else if err != nil {
				return err
			}
		} else {
			db.WithContext(ctx).Model(&row).Updates(map[string]any{"status": pr.Status, "quality": pr.Quality, "owner_external_id": pr.OwnerExternalID})
		}

		// Stages: naive replace for demo
		db.WithContext(ctx).Where("project_id = ?", row.ID).Delete(&ProjectStage{})
		for _, s := range pr.Stages {
			// Convert technologies array to JSON
			technologiesJSON, _ := json.Marshal(s.Technologies)

			// Convert tech weights map to JSON
			techWeightsJSON, _ := json.Marshal(s.TechWeights)

			st := ProjectStage{
				ProjectID:    row.ID,
				Stage:        s.Stage,
				Complexity:   s.Complexity,
				Progress:     s.Progress,
				Technologies: string(technologiesJSON),
				TechWeights:  string(techWeightsJSON),
				CurrentStage: pr.CurrentStage,
			}
			if err := db.WithContext(ctx).Create(&st).Error; err != nil {
				return err
			}
		}
	}

	return nil
}
