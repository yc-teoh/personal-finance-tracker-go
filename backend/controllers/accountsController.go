package controllers

import (
	"net/http"
	"personal-finance-tracker-go/initializers"
	"personal-finance-tracker-go/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CreateAccountInput struct {
	Name string `json:"name" binding:"required"`
}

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

func CreateAccount(c *gin.Context) {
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

	var accountInput CreateAccountInput

	if err := c.ShouldBindJSON(&accountInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check whether there's same name exist in the record
	var existing models.Account
	err := initializers.DB.Where("user_id = ? AND name = ?", currentUser.ID, accountInput.Name).First(&existing).Error
	if err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "you already have an account with the same name"})
		return
	}

	// Catch other DB errors (if there's any)
	if err != gorm.ErrRecordNotFound {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "something went wrong"})
	}

	account := models.Account{
		Name:   accountInput.Name,
		UserID: currentUser.ID,
		Status: "active",
	}

	initializers.DB.Create(&account)

	// TODO: Add race condition check for name-already-exist scenario.

	c.JSON(http.StatusOK, gin.H{"data": account})
}
