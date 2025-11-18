package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gin-contrib/cors" // ✅ tambahkan CORS
	"github.com/gin-gonic/gin"

	"library-backend/config"
	"library-backend/internal/models"
	"library-backend/internal/routes"
	"library-backend/seeder"
)

func main() {
	// ================= Load config =================
	config.LoadConfig()

	// ================= Connect MySQL =================
	config.ConnectDB()

	// ================= Auto migrate =================
	config.AutoMigrate(
		&models.Book{},
		&models.Author{},
		&models.Category{},
		&models.Member{},
		&models.Loan{},
	)

	// ================= Seed data =================
	seeder.Seed()

	// ================= Init Gin =================
	r := gin.Default()

	// ======= CORS middleware =======
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"}, // sementara semua origin boleh
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type"},
		AllowCredentials: true,
	}))

	// ================= Register routes =================
	routes.RegisterRoutes(r, config.DB)

	// ================= App port =================
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("🚀 Server running on http://localhost:%s", port)

	// ================= Run server =================
	if err := r.Run(fmt.Sprintf(":%s", port)); err != nil {
		log.Fatalf("❌ Failed to start server: %v", err)
	}
}
