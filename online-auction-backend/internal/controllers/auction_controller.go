// internal/controllers/auction_controller.go
package controllers

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"online-auction-backend/internal/db"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// AuctionController manages auction-related operations
type AuctionController struct{}

// NewAuctionController creates a new AuctionController
func NewAuctionController() *AuctionController {
	return &AuctionController{}
}

// CreateAuctionRequest defines the request body for creating an auction
type CreateAuctionRequest struct {
	Title       string    `json:"title" binding:"required,min=5,max=100"`
	Description string    `json:"description" binding:"required,min=10,max=1000"`
	ImageURL    string    `json:"imageUrl"` // Simplified: In a real app, this would be an upload handler
	StartingBid float64   `json:"startingBid" binding:"required,gt=0"`
	StartTime   time.Time `json:"startTime" binding:"required"`
	EndTime     time.Time `json:"endTime" binding:"required,gtfield=StartTime"`
}

// CreateAuction handles the creation of a new auction
func (ctrl *AuctionController) CreateAuction(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}
	sellerID := userID.(uint)

	var req CreateAuctionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate StartTime and EndTime against current time
	if req.StartTime.Before(time.Now()) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Auction start time cannot be in the past"})
		return
	}
	if req.EndTime.Before(req.StartTime.Add(5 * time.Minute)) { // Minimum auction duration of 5 minutes
		c.JSON(http.StatusBadRequest, gin.H{"error": "Auction must run for at least 5 minutes"})
		return
	}

	auction := db.Auction{
		Title:       req.Title,
		Description: req.Description,
		ImageURL:    req.ImageURL,
		StartingBid: req.StartingBid,
		CurrentBid:  req.StartingBid, // Current bid initially set to starting bid
		SellerID:    sellerID,
		StartTime:   req.StartTime,
		EndTime:     req.EndTime,
		Status:      db.AuctionStatusOpen,
	}

	if err := db.DB.Create(&auction).Error; err != nil {
		log.Printf("Error creating auction: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create auction"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Auction created successfully", "auction_id": auction.ID})
}

// GetAuctions fetches a list of all auctions
func (ctrl *AuctionController) GetAuctions(c *gin.Context) {
	var auctions []db.Auction
	// Fetch auctions and preload seller information
	if err := db.DB.Preload("Seller").Find(&auctions).Error; err != nil {
		log.Printf("Error fetching auctions: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch auctions"})
		return
	}
	c.JSON(http.StatusOK, auctions)
}

// GetAuctionByID fetches details of a specific auction
func (ctrl *AuctionController) GetAuctionByID(c *gin.Context) {
	id := c.Param("id")
	auctionID, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid auction ID"})
		return
	}

	var auction db.Auction
	// Fetch auction and preload seller, highest bidder, and last 5 bids
	if err := db.DB.Preload("Seller").Preload("HighestBidder").
		Preload("Bids", func(db *gorm.DB) *gorm.DB {
			return db.Order("amount DESC").Limit(5) // Get latest highest bids
		}).First(&auction, auctionID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Auction not found"})
			return
		}
		log.Printf("Error fetching auction by ID: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch auction"})
		return
	}

	c.JSON(http.StatusOK, auction)
}

// PlaceBidRequest defines the request body for placing a bid
type PlaceBidRequest struct {
	Amount float64 `json:"amount" binding:"required,gt=0"`
}

// PlaceBid handles placing a bid on an auction
func (ctrl *AuctionController) PlaceBid(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}
	bidderID := userID.(uint)

	id := c.Param("id")
	auctionID, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid auction ID"})
		return
	}

	var req PlaceBidRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var auction db.Auction
	if err := db.DB.First(&auction, auctionID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Auction not found"})
			return
		}
		log.Printf("Error finding auction: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to place bid"})
		return
	}

	// Basic validation for auction status and bid amount
	if auction.Status != db.AuctionStatusOpen {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Auction is not open for bidding"})
		return
	}
	if time.Now().Before(auction.StartTime) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Bidding has not started yet"})
		return
	}
	if time.Now().After(auction.EndTime) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Bidding has already ended"})
		return
	}
	if req.Amount <= auction.CurrentBid {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Your bid must be higher than the current highest bid of %.2f", auction.CurrentBid)})
		return
	}
	if bidderID == auction.SellerID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Seller cannot bid on their own auction"})
		return
	}

	// Create new bid record
	newBid := db.Bid{
		AuctionID: auction.ID,
		BidderID:  bidderID,
		Amount:    req.Amount,
		BidTime:   time.Now(),
	}

	tx := db.DB.Begin() // Start a transaction for atomicity
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err := tx.Create(&newBid).Error; err != nil {
		tx.Rollback()
		log.Printf("Error creating new bid: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to place bid"})
		return
	}

	// Update auction's current bid and highest bidder
	auction.CurrentBid = newBid.Amount
	auction.HighestBidderID = &newBid.BidderID // Update with pointer to uint
	if err := tx.Save(&auction).Error; err != nil {
		tx.Rollback()
		log.Printf("Error updating auction current bid: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update auction bid"})
		return
	}

	tx.Commit() // Commit the transaction
	c.JSON(http.StatusOK, gin.H{"message": "Bid placed successfully", "new_bid": newBid})
}

// TODO: Implement Automated Bid (Proxy Bid) functionality for MVP if time permits,
// otherwise keep it for future iterations. For MVP, simple bid is enough.
