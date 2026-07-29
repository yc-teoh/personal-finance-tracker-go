package main

import (
	"personal-finance-tracker-go/initializers"
	"personal-finance-tracker-go/models"
)

func init() {
	initializers.ConnectDB()
}

func main() {
	initializers.DB.AutoMigrate(&models.User{})
}
