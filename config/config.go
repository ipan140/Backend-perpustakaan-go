package config

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/joho/godotenv"
)

var DB *gorm.DB

// ================= Load .env =================
func LoadConfig() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using system environment variables")
	}
}

// ================= Connect PostgreSQL =================
func ConnectDB() {
	LoadConfig()

	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASS")
	dbname := os.Getenv("DB_NAME")
	timezone := os.Getenv("DB_TIMEZONE") // optional, default Asia/Jakarta
	if timezone == "" {
		timezone = "Asia/Jakarta"
	}

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable TimeZone=%s",
		host, port, user, pass, dbname, timezone,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	DB = db
	log.Println("PostgreSQL connected successfully!")
}

// ================= Auto Migrate =================
func AutoMigrate(models ...interface{}) {
	if DB == nil {
		log.Fatal("DB not initialized. Call ConnectDB first.")
	}

	err := DB.AutoMigrate(models...)
	if err != nil {
		log.Fatal("Auto migration failed:", err)
	}

	log.Println("Database migrated successfully!")
}
