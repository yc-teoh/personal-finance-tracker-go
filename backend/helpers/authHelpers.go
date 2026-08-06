package helpers

import (
	"personal-finance-tracker-go/models"

	"github.com/gin-gonic/gin"
)

func GetCurrentUser(c *gin.Context) (models.User, bool) {
	currentUserInterface, exists := c.Get("currentUser")
	if !exists {
		return models.User{}, false
	}

	currentUser, ok := currentUserInterface.(models.User)
	if !ok {
		return models.User{}, false
	}

	return currentUser, true
}
