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
	router.PUT("/director/:id", handlers.UpdateDirector(db))
	router.DELETE("/director/:id", handlers.DeleteDirector(db))

	router.POST("/movie", handlers.CreateMovie(db))
	router.GET("/movie", handlers.ListMovie(db))
	router.PUT("/movie/:id", handlers.UpdateMovie(db))
	router.DELETE("/movie/:id", handlers.DeleteMovie(db))

	router.Run()
}
