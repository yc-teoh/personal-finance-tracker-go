package controllers

import (
	"net/http"
	"personal-finance-tracker-go/helpers"
	"personal-finance-tracker-go/initializers"
	"personal-finance-tracker-go/models"

	"github.com/gin-gonic/gin"
)

type CreateAccountInput struct {
	Name string `json:"name" binding:"required"`
}

type UpdateAccountInput struct {
	Name   string `json:"name" binding:"required"`
	Status string `json:"status" binding:"required"`
}

func ListAccounts(c *gin.Context) {
	currentUser, ok := helpers.GetCurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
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
	currentUser, ok := helpers.GetCurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var accountInput CreateAccountInput
	if err := c.ShouldBindJSON(&accountInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	account := models.Account{
		Name:   accountInput.Name,
		UserID: currentUser.ID,
		Status: "active",
	}

	if helpers.CheckIfAccountNameExistsForCreate(c, currentUser.ID, accountInput.Name) {
		return
	}

	initializers.DB.Create(&account)

	// TODO: Add race condition check for name-already-exist scenario.

	c.JSON(http.StatusOK, gin.H{"data": account})
}

func UpdateAccount(c *gin.Context) {
	// TODO: Figure a way to grab the ID first, so the right account can be updated.

	currentUser, ok := helpers.GetCurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var accountInput UpdateAccountInput
	if err := c.ShouldBindJSON(&accountInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	account := models.Account{
		Name:   accountInput.Name,
		Status: accountInput.Status,
	}

	if helpers.CheckIfAccountNameExistsForUpdate(c, currentUser.ID, accountInput.Name, account.ID) {
		return
	}

	initializers.DB.Save(&account)

	// TODO: Add race condition check for name-already-exist scenario.

	c.JSON(http.StatusOK, gin.H{"data": account})
}
