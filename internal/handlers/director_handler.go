package handlers

import (
	"net/http"
	"strconv"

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

func UpdateDirector(db *gorm.DB) func(c *gin.Context) {
	return func(c *gin.Context) {
		var director models.Director

		directorID := c.Param("id")

		convStr, err := strconv.ParseUint(directorID, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"Error": "Invalid ID format " + err.Error(),
			})
			return
		}

		convUint := uint(convStr)

		firstDirector := db.First(&director, convUint)
		if firstDirector.Error != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"Error": "Status Not Found",
			})
			return
		}

		errShouldBind := c.ShouldBindJSON(&director)
		if errShouldBind != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"Error": "Failed" + errShouldBind.Error(),
			})
			return
		}

		update := db.Save(&director)
		if update.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"Error": "Error " + update.Error.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, director)

	}
}

func DeleteDirector(db *gorm.DB) func(c *gin.Context) {
	return func(c *gin.Context) {
		var director models.Director

		directorID := c.Param("id")

		convStr, err := strconv.ParseUint(directorID, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"Error": "Invalid ID format " + err.Error(),
			})
			return
		}

		convUint := uint(convStr)

		result := db.Delete(&director, convUint)
		if result.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"Errror": "Failed ",
			})
			return
		}

		if result.RowsAffected == 0 {
			c.JSON(http.StatusNotFound, gin.H{
				"Errror": "Failed " + result.Error.Error(),
			})
			return
		}

		c.JSON(http.StatusNoContent, nil)

	}
}
