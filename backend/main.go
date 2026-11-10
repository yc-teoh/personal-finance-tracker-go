package main

import (
	"log"
	"net/http"
	"os"
	"personal-finance-tracker-go/controllers"
	"personal-finance-tracker-go/initializers"
	"personal-finance-tracker-go/middlewares"
	"time"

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
		c.JSON(http.StatusOK, gin.H{"message": getGreetings()})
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

	// Transactions
	r.GET("/account/:id", middlewares.CheckAuth, controllers.ListTransactions)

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

func getGreetings() string {
	loc := time.FixedZone("MYT", 8*60*60)
	currentTime := time.Now().In(loc).Hour()

	switch {
	case currentTime >= 0 && currentTime < 6:
		return "Good night!"
	case currentTime >= 6 && currentTime < 12:
		return "Good morning!"
	case currentTime >= 12 && currentTime < 17:
		return "Good afternoon!"
	case currentTime >= 17 && currentTime <= 23:
		return "Good evening!"
	default:
		return "Good day!"
	}
}
