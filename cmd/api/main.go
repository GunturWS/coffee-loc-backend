package main

import (
	"fmt"
	"log"
	"os"

	v1 "coffee-backend/api/v1"
	"coffee-backend/internal/config"
	"coffee-backend/internal/database"
	"coffee-backend/internal/middleware"
	"coffee-backend/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	// "gorm.io/gorm"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}
	
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}
	
	// Connect to database
	if err := database.Connect(cfg); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	
	// Auto migrate models (for development only)
	// In production, use proper migrations
	if os.Getenv("ENVIRONMENT") == "development" {
		db := database.GetDB()
		db.AutoMigrate(
			&models.CoffeeShop{},
			&models.CoffeeShopImage{},
			&models.OpeningHours{},
			&models.Amenity{},
			&models.Tag{},
			&models.CoffeeType{},
		)
		fmt.Println("Database migration completed")
	}
	
	// Set Gin mode
	if os.Getenv("ENVIRONMENT") == "production" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}
	
	// Create router
	router := gin.New()
	
	// Middleware
	router.Use(middleware.LoggerMiddleware())
	router.Use(middleware.CORSMiddleware())
	router.Use(gin.Recovery())
	
	// Setup routes
	v1.SetupRoutes(router, database.GetDB())
	
	// Start server
	serverAddr := fmt.Sprintf("%s:%d", cfg.ServerHost, cfg.ServerPort)
	fmt.Printf("Server starting on http://%s\n", serverAddr)
	fmt.Printf("API Documentation: http://%s/api/v1/health\n", serverAddr)
	
	if err := router.Run(serverAddr); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}