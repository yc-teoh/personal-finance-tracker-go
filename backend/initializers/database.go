package initializers

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	host := os.Getenv("DATABASE_URL")
	databaseName := os.Getenv("POSTGRES_DB")

	var err error
	DB, err = gorm.Open(postgres.Open(host), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database: ", err)
	}

	var exists int
	DB.Raw("SELECT 1 FROM pg_database WHERE datname = ?", databaseName).Scan(&exists)

	if exists != 1 {
		err = DB.Exec(fmt.Sprintf("CREATE DATABASE %s", databaseName)).Error

		if err != nil {
			log.Fatal("Failed to auto-create database: " + err.Error())
		}

		fmt.Printf("Database '%s' successfully created!\n", databaseName)
	}
}
