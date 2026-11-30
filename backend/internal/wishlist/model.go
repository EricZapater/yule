package wishlist

import (
	"time"
)

type WishlistItem struct {
	ID             string    `json:"id"`
	EditionID      string    `json:"edition_id"`
	UserID         string    `json:"user_id,omitempty"`
	Title          string    `json:"title"`
	PriceEstimated *float64  `json:"price_estimated"`
	URL            *string   `json:"url"`
	ImageURL       *string   `json:"image_url"`
	Notes          *string   `json:"notes"`
	CreatedAt      time.Time `json:"created_at"`
}

type CreateWishlistItemRequest struct {
	Title          string   `json:"title" binding:"required"`
	PriceEstimated *float64 `json:"price_estimated"`
	URL            *string  `json:"url"`
	ImageURL       *string  `json:"image_url"`
	Notes          *string  `json:"notes"`
}

type SharedWishlist struct {
	ID         string    `json:"id"`
	UserID     string    `json:"user_id"`
	Token      string    `json:"token"`
	Title      string    `json:"title"`
	ExpiresAt  time.Time `json:"expires_at"`
	ViewsCount int       `json:"views_count"`
	CreatedAt  time.Time `json:"created_at"`
	ShareURL   string    `json:"share_url,omitempty"`
}

type CreateShareLinkRequest struct {
	Title       string `json:"title"`
	ExpiresDays int    `json:"expires_days"` // e.g. 1, 7, 14, 30, 90
}

type SharedWishlistItemView struct {
	WishlistItem
	IsReserved bool    `json:"is_reserved"`
	ReservedBy *string `json:"reserved_by,omitempty"`
}

type SharedWishlistPublicView struct {
	Token       string                   `json:"token"`
	Title       string                   `json:"title"`
	OwnerName   string                   `json:"owner_name"`
	ExpiresAt   time.Time                `json:"expires_at"`
	IsExpired   bool                     `json:"is_expired"`
	Items       []SharedWishlistItemView `json:"items"`
}

type SendShareEmailRequest struct {
	Email string `json:"email" binding:"required,email"`
}

type ReserveItemRequest struct {
	ReservedBy string `json:"reserved_by"`
}
