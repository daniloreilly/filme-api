package main

import (
	"github.com/daniloreilly/filme-api/internal/database"
	"github.com/daniloreilly/filme-api/internal/handlers"
	"github.com/gin-gonic/gin"
)

func main() {
	db := database.InitDB()

	router := gin.Default()
	router.GET("/director", handlers.ListDirectors(db))
	router.POST("/director", handlers.CreateDirector(db))
	router.POST("/movie", handlers.CreateMovie(db))
	router.Run()
}
