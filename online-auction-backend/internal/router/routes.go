package router
// internal/router/routes.go


import (
	"online-auction-backend/internal/controllers"
	"online-auction-backend/internal/middleware"
	"online-auction-backend/pkg/config"

	"github.com/gin-gonic/gin"
)

// RegisterAuthRoutes registers authentication related routes
func RegisterAuthRoutes(rg *gin.RouterGroup, cfg *config.Config) {
	authController := controllers.NewAuthController(cfg)

	auth := rg.Group("/auth")
	{
		auth.POST("/register", authController.Register)
		auth.POST("/login", authController.Login)
	}
}

// RegisterAuctionRoutes registers auction related routes
func RegisterAuctionRoutes(rg *gin.RouterGroup, cfg *config.Config) {
	auctionController := controllers.NewAuctionController()
	authMiddleware := middleware.AuthMiddleware(cfg) // Initialize auth middleware with config

	auctions := rg.Group("/auctions")
	{
		// Public routes
		auctions.GET("/", auctionController.GetAuctions)
		auctions.GET("/:id", auctionController.GetAuctionByID)

		// Protected routes (requires authentication)
		auctions.Use(authMiddleware) // Apply authentication middleware to these routes
		auctions.POST("/", auctionController.CreateAuction)
		auctions.POST("/:id/bid", auctionController.PlaceBid)
		// TODO: Add other protected routes like update/delete auction, automated bid management
	}
}