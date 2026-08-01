package initializers

import (
	"fmt"
	"log"
	"os"

	"github.com/pressly/goose/v3"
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

	// Extract underlying *sql.DB handle required by Goose
	sqlDB, err := DB.DB()
	if err != nil {
		log.Fatalf("Failed to get sql.DB from GORM: %v", err)
	}
	defer sqlDB.Close()

	// Set the Goose dialect to Postgres
	if err := goose.SetDialect("postgres"); err != nil {
		log.Fatalf("Failed to set goose dialect: %v", err)
	}

	// Run pending up migrations from migrations folder
	fmt.Printf("Running database migrations...")
	if err := goose.Up(sqlDB, "/app/migrations"); err != nil {
		log.Fatalf("goose up failed: %v", err)
	}
	fmt.Printf("Migrations completed. Database ready to use.")
}
