package handlers

import (
	"net/http"
	"strconv"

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
				"Error": "Failed  " + err.Error(),
			})
			return
		}

		if movie.DirectorID <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"Error": "Failed ",
			})
			return
		}

		directorFindResult := db.First(&director, movie.DirectorID)
		if directorFindResult.Error != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"Error": "Failed  " + directorFindResult.Error.Error(),
			})
			return
		}

		result := db.Create(&movie)
		if result.Error != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"Error": "Failed " + result.Error.Error(),
			})
			return
		}
		c.JSON(http.StatusCreated, movie)
	}

}

func ListMovie(db *gorm.DB) func(c *gin.Context) {
	return func(c *gin.Context) {
		var movie []models.Movie

		result := db.Find(&movie)
		if result.Error != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"Erro": "Failed to fetch movies: " + result.Error.Error(),
			})
			return
		}
		c.JSON(http.StatusOK, movie)

	}
}

func UpdateMovie(db *gorm.DB) func(c *gin.Context) {
	return func(c *gin.Context) {
		var movie models.Movie

		movieID := c.Param("id")

		convStr, err := strconv.ParseUint(movieID, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"Error": "Invalid ID format ",
			})
			return
		}
		movieIDUint := uint(convStr)

		result := db.First(&movie, movieIDUint)
		if result.Error != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"Error": "Status Not Found",
			})
			return
		}

		errShouldBind := c.ShouldBindJSON(&movie)
		if errShouldBind != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"Error": "Failed" + errShouldBind.Error(),
			})
			return
		}

		update := db.Save(&movie)
		if update.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"Error": "Error " + update.Error.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, movie)

	}
}

func DeleteMovie(db *gorm.DB) func(c *gin.Context) {
	return func(c *gin.Context) {
		var movie models.Movie

		movieID := c.Param("id")

		convStr, err := strconv.ParseUint(movieID, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"Error": "Failed " + err.Error(),
			})
			return
		}

		movieIDUint := uint(convStr)

		result := db.Delete(&movie, movieIDUint)
		if result.RowsAffected == 0 {
			c.JSON(http.StatusNotFound, gin.H{
				"Errror": "Movie not found.",
			})
			return
		}
		c.JSON(http.StatusNoContent, nil)
	}
}
