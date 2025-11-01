package handlers

import (
	"net/http"

	"github.com/daniloreilly/filme-api/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func CreateMovie(db *gorm.DB) func(c *gin.Context) {
	return func(c *gin.Context) {
		var director models.Director
		var movie models.Movie

		err := c.ShouldBindJSON(&movie)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"Error": "Failed 1 " + err.Error(),
			})
			return
		}

		if movie.DirectorID <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"Error": "Failed 2",
			})
			return
		}

		directorFindResult := db.First(&director, movie.DirectorID)
		if directorFindResult.Error != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"Error": "Failed 3 " + directorFindResult.Error.Error(),
			})
			return
		}

		result := db.Create(&movie)
		if result.Error != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"Error": "Failed 4 " + result.Error.Error(),
			})
			return
		}
		c.JSON(http.StatusCreated, movie)
	}

}
