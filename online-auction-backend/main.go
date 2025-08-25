package onlineauctionbackend
// main.go


import (
	"fmt"
	"log"

	"online-auction-backend/internal/cron"
	"online-auction-backend/internal/db"
	"online-auction-backend/internal/helpers"
	"online-auction-backend/internal/router"
	"online-auction-backend/pkg/config"
)

func main() {
	// Load configuration from .env
	cfg := config.LoadConfig()

	// Initialize database connection
	db.InitDB(cfg)

	// Initialize validator
	helpers.Validate.SetTagName("binding") // Use 'binding' tag for validation errors

	// Start auction scheduler in a goroutine
	go cron.StartAuctionScheduler()

	// Setup Gin router
	r := router.SetupRouter(cfg)

	// Start the server
	addr := fmt.Sprintf(":%s", cfg.ServerPort)
	log.Printf("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}