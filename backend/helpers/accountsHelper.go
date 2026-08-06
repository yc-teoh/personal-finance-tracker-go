package helpers

import (
	"net/http"
	"personal-finance-tracker-go/initializers"
	"personal-finance-tracker-go/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func CheckIfAccountNameExistsForCreate(c *gin.Context, userID uint64, name string) bool {
	var existing models.Account
	err := initializers.DB.Where("user_id = ? AND name = ? AND status = ?", userID, name, "active").First(&existing).Error

	if err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "you already have an account with the same name"})
		return true
	}

	if err != gorm.ErrRecordNotFound {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return true
	}

	return false
}

func CheckIfAccountNameExistsForUpdate(c *gin.Context, userID uint64, name string, excludeID uint64) bool {
	var existing models.Account
	err := initializers.DB.Where("user_id = ? AND name = ? AND id != ? AND status = ?", userID, name, excludeID, "active").First(&existing).Error

	if err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "you already have an account with the same name"})
		return true
	}

	if err != gorm.ErrRecordNotFound {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return true
	}

	return false
}
