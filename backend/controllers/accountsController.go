package controllers

import (
	"errors"
	"net/http"
	"personal-finance-tracker-go/helpers"
	"personal-finance-tracker-go/initializers"
	"personal-finance-tracker-go/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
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

	c.JSON(http.StatusOK, gin.H{"data": account})
}

func UpdateAccount(c *gin.Context) {
	currentUser, ok := helpers.GetCurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	id := c.Param("id")

	var account models.Account
	if err := initializers.DB.Where("id = ? AND user_id = ?", id, currentUser.ID).First(&account).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "account does not exist"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}

		return
	}

	var accountInput UpdateAccountInput
	if err := c.ShouldBindJSON(&accountInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	account = models.Account{
		Name:   accountInput.Name,
		Status: accountInput.Status,
	}

	if helpers.CheckIfAccountNameExistsForUpdate(c, currentUser.ID, accountInput.Name, account.ID) {
		return
	}

	if err := initializers.DB.Where("id = ? ", id).Updates(&account).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update account"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": account})
}

func RemoveAccount(c *gin.Context) {
	currentUser, ok := helpers.GetCurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	id := c.Param("id")

	var account models.Account
	query := initializers.DB.Where("id = ? AND user_id = ? AND status != ?", id, currentUser.ID, "inactive")
	if err := query.First(&account).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "account does not exist"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	account = models.Account{
		Status: "inactive",
	}

	if err := initializers.DB.Where("id = ? ", id).Updates(&account).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to remove account"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": account})
}
