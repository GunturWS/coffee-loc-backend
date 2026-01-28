package middleware

import (
	"github.com/gin-gonic/gin"
)

// AuthMiddleware - Contoh sederhana middleware auth
// Untuk production, gunakan JWT atau API key
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Cek API key di header
		apiKey := c.GetHeader("X-API-Key")
		
		if apiKey == "" {
			c.JSON(401, gin.H{
				"error": "API key required",
			})
			c.Abort()
			return
		}
		
		// TODO: Validasi API key dari database
		// Untuk sekarang, kita terima semua key
		
		c.Next()
	}
}