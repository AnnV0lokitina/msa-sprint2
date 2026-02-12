package repository

import (
	"context"
	"time"
)

// BookingEvent — событие бронирования для записи в History DB.
type BookingEvent struct {
	BookingID string
	UserID    string
	HotelID   string
	PromoCode string
	Price     float64
	CreatedAt time.Time
}

// HistoryRepository — запись в отдельную БД (статистика).
type HistoryRepository interface {
	AppendEvent(ctx context.Context, e *BookingEvent) error
	IncrementStats(ctx context.Context, e *BookingEvent) error
	InitSchema(ctx context.Context) error
}
