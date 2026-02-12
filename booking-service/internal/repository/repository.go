package repository

import (
	"booking-service/internal/model"
	"context"
)

// BookingRepository — доступ к бронированиям в Booking DB.
type BookingRepository interface {
	Create(ctx context.Context, b *model.Booking) error
	ListByUserID(ctx context.Context, userID string) ([]*model.Booking, error)
	ListAll(ctx context.Context) ([]*model.Booking, error)
}
