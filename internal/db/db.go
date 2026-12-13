package db

import (
	"github.com/danielopara/wardrobe-api/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect(url string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(url), &gorm.Config{TranslateError: true})

	if err != nil {
		return nil, err
	}

	err = db.AutoMigrate(&models.User{}, &models.Item{})
	if err != nil {
		return nil, err
	}

	return db, nil
}
