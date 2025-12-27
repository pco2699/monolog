package db

import (
	"time"

	"github.com/google/uuid"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

type Entry struct {
	ID           uuid.UUID `gorm:"primaryKey;type:uuid"`
	CreatedAt    time.Time
	BadThing     string
	GoodThing    string
	Tomorrow     string
	AiComment    string
	Status       string `gorm:"default:pending"`
	ErrorMessage string
}

func InitDB() (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open("monolog.db"), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	err = db.AutoMigrate(&Entry{})
	if err != nil {
		return nil, err
	}

	return db, nil
}
