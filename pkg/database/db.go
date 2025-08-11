package database

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gotest/configs"
)

type Database struct {
	*gorm.DB
}

func NewDB(conf *configs.Config) *Database {
	db, err := gorm.Open(postgres.Open(conf.DB.DSN), &gorm.Config{})

	if err != nil {
		panic("failed to connect database")
	}

	return &Database{db}
}
