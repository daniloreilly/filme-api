package handlers

import (
	"net/http"

	"github.com/daniloreilly/filme-api/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func ListDirectors(db *gorm.DB) func(c *gin.Context) {
	return func(c *gin.Context) {
		var director []models.Director

		result := db.Find(&director)
		if result.Error != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"Error": "Failed",
			})
			return
		}
		c.JSON(http.StatusOK, director)

	}

}

func CreateDirector(db *gorm.DB) func(c *gin.Context) {
	return func(c *gin.Context) {
		var director models.Director

		err := c.ShouldBindJSON(&director)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"Error": "Failed" + err.Error(),
			})
			return
		}

		result := db.Create(&director)
		if result.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"Error": "Failed" + result.Error.Error(),
			})
			return
		}
		c.JSON(http.StatusCreated, director)
	}

}
