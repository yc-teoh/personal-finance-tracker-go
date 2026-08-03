package middlewares

import (
	"net/http"
	"personal-finance-tracker-go/initializers"
	"personal-finance-tracker-go/models"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const inactivityLimit = 30 * time.Minute // 30 minutes inactivity counter

func CheckAuth(c *gin.Context) {
	tokenString := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
	if tokenString == "" {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "no token provided"})
		return
	}

	var user models.User
	if err := initializers.DB.Where("auth_token = ?", tokenString).First(&user).Error; err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		return
	}

	// Check inactivity
	if user.LastActiveAt != nil && time.Since(*user.LastActiveAt) > inactivityLimit {
		initializers.DB.Model(&user).Updates(map[string]interface{}{
			"auth_token":     nil,
			"last_active_at": nil,
		})
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "session expired"})
		return
	}

	// Valid request - refresh the activity timestamp
	initializers.DB.Model(&user).Update("last_active_at", time.Now())

	c.Set("currentUser", user)
	c.Next()
}
