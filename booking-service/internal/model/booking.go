package model

import "time"

// Booking — сущность бронирования в БД (Booking DB).
type Booking struct {
	ID              string    `json:"id"`
	UserID          string    `json:"user_id"`
	HotelID         string    `json:"hotel_id"`
	PromoCode       string    `json:"promo_code,omitempty"`
	DiscountPercent float64   `json:"discount_percent"`
	Price           float64   `json:"price"`
	CreatedAt       time.Time `json:"created_at"`
}
