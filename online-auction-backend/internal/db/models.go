// internal/db/models.go
package db

import (
	"time"

	"gorm.io/gorm"
)

// User represents a user in the system
type User struct {
	gorm.Model
	Username string  `gorm:"unique;not null"`
	Email    string  `gorm:"unique;not null"`
	Password string  `gorm:"not null"`
	Balance  float64 `gorm:"default:0"` // For future features, not used in MVP bidding logic
}

// AuctionStatus defines the state of an auction
type AuctionStatus string

const (
	AuctionStatusOpen   AuctionStatus = "open"
	AuctionStatusClosed AuctionStatus = "closed"
)

// Auction represents an item up for auction
type Auction struct {
	gorm.Model
	Title           string        `gorm:"not null"`
	Description     string        `gorm:"type:text"`
	ImageURL        string        // Placeholder for image storage
	StartingBid     float64       `gorm:"not null"`
	CurrentBid      float64       `gorm:"default:0"` // Updated with highest bid
	HighestBidderID *uint         // ID of the user with the highest bid
	HighestBidder   *User         `gorm:"foreignKey:HighestBidderID"` // Relationship to User
	SellerID        uint          `gorm:"not null"`                   // ID of the user who created the auction
	Seller          User          `gorm:"foreignKey:SellerID"`        // Relationship to User
	StartTime       time.Time     `gorm:"not null"`
	EndTime         time.Time     `gorm:"not null"`
	Status          AuctionStatus `gorm:"default:'open'"`
	Bids            []Bid         `gorm:"foreignKey:AuctionID"` // One-to-many relationship with bids
}

// Bid represents a bid placed on an auction
type Bid struct {
	gorm.Model
	AuctionID uint    `gorm:"not null"`
	Auction   Auction `gorm:"foreignKey:AuctionID"`
	BidderID  uint    `gorm:"not null"`
	Bidder    User    `gorm:"foreignKey:BidderID"`
	Amount    float64 `gorm:"not null"`
	BidTime   time.Time
}
