package v1 

import (
	"coffee-backend/internal/handlers"
	_"coffee-backend/internal/middleware"
	"coffee-backend/internal/repositories"
	"coffee-backend/internal/services"
	
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRoutes(router *gin.Engine, db *gorm.DB) {
	// Initialize repositories
	coffeeShopRepo := repositories.NewCoffeeShopRepository(db)
	
	// Initialize services
	coffeeShopService := services.NewCoffeeShopService(coffeeShopRepo)
	
	// Initialize handlers
	coffeeShopHandler := handlers.NewCoffeeShopHandler(coffeeShopService)
	
	// API v1 group
	v1 := router.Group("/api/v1")
	{
		// Coffee shops routes
		coffeeShops := v1.Group("/coffee-shops")
		{
			coffeeShops.GET("", coffeeShopHandler.GetAllCoffeeShops)
			coffeeShops.POST("", coffeeShopHandler.CreateCoffeeShop)
			coffeeShops.GET("/search", coffeeShopHandler.SearchCoffeeShops)
			coffeeShops.GET("/featured", coffeeShopHandler.GetFeaturedCoffeeShops)
			coffeeShops.GET("/trending", coffeeShopHandler.GetTrendingCoffeeShops)
			
			// Single coffee shop routes
			single := coffeeShops.Group("/:id")
			{
				single.GET("", coffeeShopHandler.GetCoffeeShop)
				single.PUT("", coffeeShopHandler.UpdateCoffeeShop)
				single.DELETE("", coffeeShopHandler.DeleteCoffeeShop)
			}
		}
		
		// Health check
		v1.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"status": "ok",
				"message": "Coffee Shop Finder API is running",
			})
		})
	}
}