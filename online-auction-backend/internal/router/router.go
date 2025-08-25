// internal/router/router.go
package router

import (
	"online-auction-backend/pkg/config"

	"github.com/gin-gonic/gin"
)

// SetupRouter configures the Gin router with routes and middleware
func SetupRouter(cfg *config.Config) *gin.Engine {
	r := gin.Default()

	// Global middleware (e.g., CORS, logging) can be added here
	// For MVP, we'll keep it simple. If running on different domains, add CORS.
	// r.Use(cors.New(cors.Config{
	// 	AllowOrigins:     []string{"http://localhost:3000"}, // Replace with your frontend URL
	// 	AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
	// 	AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
	// 	ExposeHeaders:    []string{"Content-Length"},
	// 	AllowCredentials: true,
	// }))

	// Group routes
	api := r.Group("/api")
	{
		RegisterAuthRoutes(api, cfg)
		RegisterAuctionRoutes(api, cfg) // Pass cfg for middleware to access JWT secret
	}

	return r
}
