package database

import (
	"fmt"
	"coffee-backend/internal/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func Connect(cfg *config.Config) error {
	// ✅ Connection String DENGAN PASSWORD
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost, 
		cfg.DBPort, 
		cfg.DBUser, 
		cfg.DBPassword,  // ⭐ Password dimasukkan
		cfg.DBName, 
		cfg.DBSSLMode,
	)
	
	fmt.Println("🔗 Attempting to connect to database...")
	fmt.Printf("📋 Connection Details:\n")
	fmt.Printf("  Host: %s\n", cfg.DBHost)
	fmt.Printf("  Port: %d\n", cfg.DBPort)
	fmt.Printf("  User: %s\n", cfg.DBUser)
	fmt.Printf("  Database: %s\n", cfg.DBName)
	
	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		fmt.Printf("❌ Connection DSN: %s\n", dsn)
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	// Test koneksi
	sqlDB, err := DB.DB()
	if err != nil {
		return fmt.Errorf("failed to get database instance: %w", err)
	}
	
	err = sqlDB.Ping()
	if err != nil {
		return fmt.Errorf("database ping failed: %w", err)
	}
	
	fmt.Println("✅ Database connection established successfully")
	
	// Cek versi PostgreSQL
	var version string
	DB.Raw("SELECT version()").Scan(&version)
	fmt.Printf("📊 PostgreSQL Version: %s\n", version)
	
	return nil
}

func GetDB() *gorm.DB {
	return DB
}