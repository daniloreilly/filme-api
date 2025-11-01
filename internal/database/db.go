package database

import (
	"github.com/daniloreilly/filme-api/internal/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func InitDB() *gorm.DB {
	db, err := gorm.Open(sqlite.Open("./sqlite.db"), &gorm.Config{})
	if err != nil {
		panic("failed to connect database" + err.Error())
	}

	err = db.AutoMigrate(&models.Director{}, &models.Movie{})
	if err != nil {
		panic("Falha ao realizar a migração: " + err.Error())
	}

	return db

}
