package persistence

import (
	"gorm.io/gorm"
)

type Player struct {
	ID         uint   `gorm:"primaryKey"`
	ExternalID string `gorm:"uniqueIndex"`
	Motivation float64
}

type PlayerSkill struct {
	ID       uint `gorm:"primaryKey"`
	PlayerID uint `gorm:"index"`
	Tech     string
	Level    int
	XP       float64
}

type Project struct {
	ID              uint   `gorm:"primaryKey"`
	ExternalID      string `gorm:"uniqueIndex"`
	Name            string
	CompanyID       string
	OwnerExternalID string `gorm:"index"`
	Status          string
	Quality         float64
}

type ProjectStage struct {
	ID         uint `gorm:"primaryKey"`
	ProjectID  uint `gorm:"index"`
	Stage      string
	Complexity float64
	Progress   float64
	// New fields for technologies and weights
	Technologies string `gorm:"type:text"`  // JSON array of technology slugs
	TechWeights  string `gorm:"type:text"`  // JSON map of tech -> weight
	CurrentStage int    `gorm:"default:-1"` // Current stage index
}

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(&Player{}, &PlayerSkill{}, &Project{}, &ProjectStage{})
}
