package db

import (
	"github.com/Keyur3766/customer-support-agent/internal/model"
	_ "github.com/lib/pq"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func New(addr string, maxOpenConns, maxIdleConns int, maxIdleTime string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(addr), &gorm.Config{})

	if err != nil {
		return nil, err
	}

	DB = db

	err = DB.AutoMigrate(&model.User{})
	if err != nil {
		return nil, err
	}

	return db, nil
}
