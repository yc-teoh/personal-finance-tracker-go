package main

import (
	"log"
	"net/http"
	"os"
	"personal-finance-tracker-go/controllers"
	"personal-finance-tracker-go/initializers"
	"personal-finance-tracker-go/middlewares"

	"github.com/gin-gonic/gin"
)

func main() {
	initializers.ConnectDB()

	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()

	// Root route
	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Hello from Gin!"})
	})

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Users
	r.POST("/auth/signup", controllers.CreateUser)
	r.POST("/auth/login", controllers.Login)
	r.POST("/auth/logout", middlewares.CheckAuth, controllers.Logout)
	r.GET("/user/profile", middlewares.CheckAuth, controllers.GetUserProfile)

	// Accounts
	r.GET("/accounts", middlewares.CheckAuth, controllers.ListAccounts)
	r.POST("/accounts/new", middlewares.CheckAuth, controllers.CreateAccount)
	r.PATCH("/accounts/:id/update", middlewares.CheckAuth, controllers.UpdateAccount)
	r.PATCH("/accounts/:id/remove", middlewares.CheckAuth, controllers.RemoveAccount)

	r.Run()

	// API Group
	// TODO: Will be done later on.

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting Gin server on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
