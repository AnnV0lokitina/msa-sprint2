package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type postgresRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) HistoryRepository {
	return &postgresRepo{pool: pool}
}

func (r *postgresRepo) InitSchema(ctx context.Context) error {
	_, err := r.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS booking_events (
			id BIGSERIAL PRIMARY KEY,
			booking_id VARCHAR(36) NOT NULL,
			user_id VARCHAR(255) NOT NULL,
			hotel_id VARCHAR(255) NOT NULL,
			promo_code VARCHAR(255),
			price DOUBLE PRECISION NOT NULL,
			created_at TIMESTAMPTZ NOT NULL,
			consumed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_booking_events_user_id ON booking_events(user_id);
		CREATE INDEX IF NOT EXISTS idx_booking_events_hotel_id ON booking_events(hotel_id);
		CREATE INDEX IF NOT EXISTS idx_booking_events_created_at ON booking_events(created_at);

		CREATE TABLE IF NOT EXISTS stats_by_user (
			user_id VARCHAR(255) PRIMARY KEY,
			total_bookings BIGINT NOT NULL DEFAULT 0,
			total_amount DOUBLE PRECISION NOT NULL DEFAULT 0,
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE TABLE IF NOT EXISTS stats_by_hotel (
			hotel_id VARCHAR(255) PRIMARY KEY,
			total_bookings BIGINT NOT NULL DEFAULT 0,
			total_amount DOUBLE PRECISION NOT NULL DEFAULT 0,
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE TABLE IF NOT EXISTS stats_by_day (
			day DATE PRIMARY KEY,
			total_bookings BIGINT NOT NULL DEFAULT 0,
			total_amount DOUBLE PRECISION NOT NULL DEFAULT 0,
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
	`)
	return err
}

func (r *postgresRepo) AppendEvent(ctx context.Context, e *BookingEvent) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO booking_events (booking_id, user_id, hotel_id, promo_code, price, created_at) VALUES ($1,$2,$3,$4,$5,$6)`,
		e.BookingID, e.UserID, e.HotelID, e.PromoCode, e.Price, e.CreatedAt)
	return err
}

func (r *postgresRepo) IncrementStats(ctx context.Context, e *BookingEvent) error {
	day := e.CreatedAt.Truncate(24 * time.Hour).Format("2006-01-02")
	_, err := r.pool.Exec(ctx, `
		INSERT INTO stats_by_user (user_id, total_bookings, total_amount, updated_at)
		VALUES ($1, 1, $2, NOW())
		ON CONFLICT (user_id) DO UPDATE SET
			total_bookings = stats_by_user.total_bookings + 1,
			total_amount = stats_by_user.total_amount + EXCLUDED.total_amount,
			updated_at = NOW()
	`, e.UserID, e.Price)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO stats_by_hotel (hotel_id, total_bookings, total_amount, updated_at)
		VALUES ($1, 1, $2, NOW())
		ON CONFLICT (hotel_id) DO UPDATE SET
			total_bookings = stats_by_hotel.total_bookings + 1,
			total_amount = stats_by_hotel.total_amount + EXCLUDED.total_amount,
			updated_at = NOW()
	`, e.HotelID, e.Price)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO stats_by_day (day, total_bookings, total_amount, updated_at)
		VALUES ($1::date, 1, $2, NOW())
		ON CONFLICT (day) DO UPDATE SET
			total_bookings = stats_by_day.total_bookings + 1,
			total_amount = stats_by_day.total_amount + EXCLUDED.total_amount,
			updated_at = NOW()
	`, day, e.Price)
	return err
}
