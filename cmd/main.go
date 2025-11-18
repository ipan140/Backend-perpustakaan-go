package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"

	"library-backend/config"
	"library-backend/internal/models"
	"library-backend/internal/routes"
	"library-backend/seeder" // ← import seeder
)

func main() {
	// Load .env dulu
	config.LoadConfig()

	// Connect ke database (pakai global DB)
	config.ConnectDB()

	// Auto migrate semua model
	config.AutoMigrate(
		&models.Book{},
		&models.Author{},
		&models.Category{},
		&models.Member{},
		&models.Loan{},
	)

	// ================= Seed initial data =================
	seeder.Seed()

	// Init Gin engine
	r := gin.Default()

	// Daftarkan routes, kirim DB global
	routes.RegisterRoutes(r, config.DB)

	// Ambil PORT dari .env atau default 8080
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("🚀 Server running on http://localhost:%s", port)

	// Run server
	if err := r.Run(fmt.Sprintf(":%s", port)); err != nil {
		log.Fatalf("❌ Failed to start server: %v", err)
	}
}
