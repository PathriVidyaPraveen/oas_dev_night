// internal/cron/auction_scheduler.go
package cron

import (
	"log"
	"time"

	"online-auction-backend/internal/db"

	"gorm.io/gorm"
)

// StartAuctionScheduler starts a goroutine to periodically check and close auctions
func StartAuctionScheduler() {
	ticker := time.NewTicker(30 * time.Second) // Check every 30 seconds
	defer ticker.Stop()

	log.Println("Auction scheduler started...")

	for range ticker.C {
		log.Println("Checking for ended auctions...")
		closeEndedAuctions()
	}
}

// closeEndedAuctions checks for auctions whose end time has passed and updates their status to 'closed'.
func closeEndedAuctions() {
	var auctions []db.Auction
	now := time.Now()

	// Find auctions that are 'open' and whose 'EndTime' is in the past
	result := db.DB.Where("status = ? AND end_time <= ?", db.AuctionStatusOpen, now).Find(&auctions)
	if result.Error != nil && result.Error != gorm.ErrRecordNotFound {
		log.Printf("Error finding ended auctions: %v", result.Error)
		return
	}

	if len(auctions) == 0 {
		log.Println("No auctions to close at this time.")
		return
	}

	for _, auction := range auctions {
		log.Printf("Closing auction ID: %d - '%s'", auction.ID, auction.Title)
		auction.Status = db.AuctionStatusClosed

		if err := db.DB.Save(&auction).Error; err != nil {
			log.Printf("Error closing auction %d: %v", auction.ID, err)
		} else {
			// Optional: Determine winner and perform post-auction actions here
			log.Printf("Auction ID %d closed successfully.", auction.ID)
			if auction.HighestBidderID != nil {
				log.Printf("Winner for auction '%s' is User ID %d with bid %.2f", auction.Title, *auction.HighestBidderID, auction.CurrentBid)
				// In a real system, you'd notify the winner, seller, etc.
			} else {
				log.Printf("Auction '%s' closed without any bids.", auction.Title)
			}
		}
	}
}
