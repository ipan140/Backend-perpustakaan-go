package config

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/mysql"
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

// ================= Connect MySQL =================
func ConnectDB() {
	LoadConfig()

	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASS")
	dbname := os.Getenv("DB_NAME")

	// 🔥 Tambahkan debug ini:
	fmt.Println("DEBUG HOST =", host)
	fmt.Println("DEBUG PORT =", port)
	fmt.Println("DEBUG USER =", user)
	fmt.Println("DEBUG NAME =", dbname)

	// MySQL DSN format
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		user, pass, host, port, dbname,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("❌ Failed to connect to MySQL:", err)
	}

	DB = db
	log.Println("✅ MySQL connected successfully!")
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

	log.Println("✅ Database migrated successfully!")
}
