package database

import (
	"log"

	"github.com/stamatogabriel/api-go-gin/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	DB  *gorm.DB
	err error
)

func ConnectPostgresDatabase() {
	connectionString := "host=postgres user=root password=root dbname=root port=5432 sslmode=disable"
	DB, err = gorm.Open(postgres.Open(connectionString))

	if err != nil {
		log.Panic("Database not connected!")
	}

	// Enable uuid-ossp extension if using uuid_generate_v4()
	// DB.Exec("CREATE EXTENSION IF NOT EXISTS \"uuid-ossp\";")

	DB.AutoMigrate(&models.User{})
}
