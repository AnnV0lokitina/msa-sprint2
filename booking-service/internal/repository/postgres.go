package repository

import (
	"booking-service/internal/model"
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type postgresRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresRepository создаёт репозиторий для Booking DB.
func NewPostgresRepository(pool *pgxpool.Pool) BookingRepository {
	return &postgresRepository{pool: pool}
}

// InitSchema создаёт таблицу bookings при первом запуске.
func InitSchema(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS bookings (
			id VARCHAR(36) PRIMARY KEY,
			user_id VARCHAR(255) NOT NULL,
			hotel_id VARCHAR(255) NOT NULL,
			promo_code VARCHAR(255),
			discount_percent DOUBLE PRECISION NOT NULL DEFAULT 0,
			price DOUBLE PRECISION NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_bookings_user_id ON bookings(user_id);
		CREATE INDEX IF NOT EXISTS idx_bookings_hotel_id ON bookings(hotel_id);
		CREATE INDEX IF NOT EXISTS idx_bookings_created_at ON bookings(created_at);
	`)
	return err
}

const createBookingSQL = `
INSERT INTO bookings (id, user_id, hotel_id, promo_code, discount_percent, price, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
`

func (r *postgresRepository) Create(ctx context.Context, b *model.Booking) error {
	_, err := r.pool.Exec(ctx, createBookingSQL,
		b.ID, b.UserID, b.HotelID, b.PromoCode, b.DiscountPercent, b.Price, b.CreatedAt)
	return err
}

const listByUserIDSQL = `
SELECT id, user_id, hotel_id, promo_code, discount_percent, price, created_at
FROM bookings WHERE user_id = $1 ORDER BY created_at DESC
`

func (r *postgresRepository) ListByUserID(ctx context.Context, userID string) ([]*model.Booking, error) {
	rows, err := r.pool.Query(ctx, listByUserIDSQL, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanBookings(rows)
}

const listAllSQL = `
SELECT id, user_id, hotel_id, promo_code, discount_percent, price, created_at
FROM bookings ORDER BY created_at DESC
`

func (r *postgresRepository) ListAll(ctx context.Context) ([]*model.Booking, error) {
	rows, err := r.pool.Query(ctx, listAllSQL)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanBookings(rows)
}

func scanBookings(rows pgx.Rows) ([]*model.Booking, error) {
	var list []*model.Booking
	for rows.Next() {
		var b model.Booking
		err := rows.Scan(&b.ID, &b.UserID, &b.HotelID, &b.PromoCode, &b.DiscountPercent, &b.Price, &b.CreatedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, &b)
	}
	return list, rows.Err()
}
