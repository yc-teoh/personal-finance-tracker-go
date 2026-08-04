package controllers

import (
	"net/http"
	"personal-finance-tracker-go/initializers"
	"personal-finance-tracker-go/models"

	"github.com/gin-gonic/gin"
)

func ListAccounts(c *gin.Context) {
	currentUserInterface, exists := c.Get("currentUser")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	currentUser, ok := currentUserInterface.(models.User)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid user context"})
		return
	}

	var accounts []models.Account

	result := initializers.DB.Where("user_id = ?", currentUser.ID).Find(&accounts)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch accounts"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"accounts": accounts})
}
