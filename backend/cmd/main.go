package main

import (
	"fmt"
	"log"

	"github.com/joho/godotenv"

	"creanomic/backend/config/database"
	"creanomic/backend/internal/model"
	"creanomic/backend/internal/router"
)

func main() {
	// Load file .env
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file:", err)
	}

	// Inisialisasi database
	database.InitDB()

	// Migrasi tabel
	err = database.DB.AutoMigrate(
		&model.User{},
		&model.Business{},
		&model.Offer{},
		&model.PasswordReset{},
		&model.Reservation{},
		&model.Transaction{},
	)
	if err != nil {
		log.Fatal("Migration failed:", err)
	}

	fmt.Println("Migration completed successfully!")

	r := router.SetupRouter()
	r.Run(":8080")
}
