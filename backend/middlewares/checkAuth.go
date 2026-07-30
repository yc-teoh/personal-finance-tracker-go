package middlewares

import (
	"fmt"
	"net/http"
	"os"
	"personal-finance-tracker-go/initializers"
	"personal-finance-tracker-go/models"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func CheckAuth(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")

	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is missing"})
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	authToken := strings.Split(authHeader, " ")
	if len(authToken) != 2 || authToken[0] != "Bearer" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token format"})
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	// TODO: Validate authToken[1] (JWT itself) to ensure it is genuine and not expired.

	tokenString := authToken[1]
	/*
		The secrets fetching function is written inline here.
		`func(token *jwt.Token) (interface{}, error` is anonymous function/callback.
		`func(token *jwt.Token)` is input paramteters, Ruby equivalent would be `|token|`.
		`(interface{}, error)` is returned values.
		`interface{}` gets replaced by `any` as suggested by linters.
	*/
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		/*
			Actual HMAC object is not needed here.
			Just to check whether the type assertion (i.e., `ok`) succeeded.
		*/
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("Unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(os.Getenv("SECRET")), nil
	})

	if err != nil || !token.Valid {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
		c.Abort()
		return
	}

	if float64(time.Now().Unix()) > claims["exp"].(float64) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Token expired"})
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	var user models.User
	initializers.DB.Where("ID=?", claims["id"]).Find(&user)

	if user.ID == 0 {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	c.Set("currentUser", user)

	c.Next()
}
