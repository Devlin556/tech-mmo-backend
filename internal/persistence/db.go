package persistence

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func ConnectDSN(dsn string) (*gorm.DB, error) {
	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}
