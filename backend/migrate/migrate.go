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

	/*
		Making these columns NOT NULL was an afterthought.
		Alter them in case the User's auto migration does not make these columns NOT NULL.
	*/
	initializers.DB.Exec(`ALTER TABLE users ALTER COLUMN username SET NOT NULL`)
	initializers.DB.Exec(`ALTER TABLE users ALTER COLUMN password SET NOT NULL`)
	initializers.DB.Exec(`ALTER TABLE users ALTER COLUMN created_at SET NOT NULL`)
	initializers.DB.Exec(`ALTER TABLE users ALTER COLUMN updated_at SET NOT NULL`)
}
