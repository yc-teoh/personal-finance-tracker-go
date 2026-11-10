package controllers

import (
	"net/http"
	"personal-finance-tracker-go/helpers"
	"personal-finance-tracker-go/initializers"
	"personal-finance-tracker-go/models"

	"github.com/gin-gonic/gin"
)

func ListTransactions(c *gin.Context) {
	currentUser, ok := helpers.GetCurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var transactions []models.Transaction

	// Only fetch transactions for the requested account if it belongs to the current user.
	result := initializers.DB.Select("transactions.*").
		Joins("JOIN accounts ON accounts.id = transactions.account_id").
		Where("accounts.id = ? AND accounts.user_id = ? AND transactions.status = ?", c.Param("id"), currentUser.ID, "active").
		Find(&transactions)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch transactions"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"transactions": transactions})
}
