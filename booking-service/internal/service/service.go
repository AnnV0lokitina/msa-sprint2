package service

import (
	"booking-service/internal/model"
	"booking-service/internal/repository"
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
)

// KafkaPublisher — публикация событий в Kafka.
type KafkaPublisher interface {
	PublishBookingCreated(ctx context.Context, b *model.Booking) error
}

// MonolithValidator — получение данных через REST к монолиту (user, hotel, promo, review).
type MonolithValidator interface {
	IsUserActive(ctx context.Context, userID string) (bool, error)
	IsUserBlacklisted(ctx context.Context, userID string) (bool, error)
	GetUserStatus(ctx context.Context, userID string) (string, error)
	IsHotelOperational(ctx context.Context, hotelID string) (bool, error)
	IsHotelFullyBooked(ctx context.Context, hotelID string) (bool, error)
	IsHotelTrusted(ctx context.Context, hotelID string) (bool, error)
	ValidatePromo(ctx context.Context, code, userID string) (discount float64, err error)
}

// Service — бизнес-логика Booking Service.
type Service struct {
	repo     repository.BookingRepository
	monolith MonolithValidator
	kafka    KafkaPublisher
	log      *slog.Logger
}

// NewService создаёт сервис.
func NewService(repo repository.BookingRepository, monolith MonolithValidator, k KafkaPublisher, log *slog.Logger) *Service {
	return &Service{repo: repo, monolith: monolith, kafka: k, log: log}
}

// CreateBooking: валидация через REST к монолиту, расчёт цены, сохранение в Booking DB, публикация в Kafka.
func (s *Service) CreateBooking(ctx context.Context, userID, hotelID, promoCode string) (*model.Booking, error) {
	s.log.Info("creating booking", "user_id", userID, "hotel_id", hotelID, "promo_code", promoCode)

	if err := s.validateUser(ctx, userID); err != nil {
		return nil, err
	}
	if err := s.validateHotel(ctx, hotelID); err != nil {
		return nil, err
	}

	basePrice := s.resolveBasePrice(ctx, userID)
	discount := s.resolvePromoDiscount(ctx, promoCode, userID)
	finalPrice := basePrice - discount
	if finalPrice < 0 {
		finalPrice = 0
	}
	s.log.Debug("price", "base", basePrice, "discount", discount, "final", finalPrice)

	var promoCodePtr *string
	if promoCode != "" {
		promoCodePtr = &promoCode
	}
	b := &model.Booking{
		ID:              uuid.New().String(),
		UserID:          userID,
		HotelID:         hotelID,
		PromoCode:       promoCodePtr,
		DiscountPercent: discount,
		Price:           finalPrice,
		CreatedAt:       time.Now().UTC(),
	}

	if err := s.repo.Create(ctx, b); err != nil {
		return nil, fmt.Errorf("save to booking-db: %w", err)
	}

	if err := s.kafka.PublishBookingCreated(ctx, b); err != nil {
		s.log.Warn("kafka publish failed", "err", err, "booking_id", b.ID)
	}

	return b, nil
}

func (s *Service) validateUser(ctx context.Context, userID string) error {
	active, err := s.monolith.IsUserActive(ctx, userID)
	if err != nil {
		return fmt.Errorf("user active check: %w", err)
	}
	if !active {
		return fmt.Errorf("user is inactive")
	}
	blacklisted, err := s.monolith.IsUserBlacklisted(ctx, userID)
	if err != nil {
		return fmt.Errorf("user blacklist check: %w", err)
	}
	if blacklisted {
		return fmt.Errorf("user is blacklisted")
	}
	return nil
}

func (s *Service) validateHotel(ctx context.Context, hotelID string) error {
	operational, err := s.monolith.IsHotelOperational(ctx, hotelID)
	if err != nil {
		return fmt.Errorf("hotel operational check: %w", err)
	}
	if !operational {
		return fmt.Errorf("hotel is not operational")
	}
	trusted, err := s.monolith.IsHotelTrusted(ctx, hotelID)
	if err != nil {
		return fmt.Errorf("hotel trusted check: %w", err)
	}
	if !trusted {
		return fmt.Errorf("hotel is not trusted based on reviews")
	}
	fullyBooked, err := s.monolith.IsHotelFullyBooked(ctx, hotelID)
	if err != nil {
		return fmt.Errorf("hotel fully booked check: %w", err)
	}
	if fullyBooked {
		return fmt.Errorf("hotel is fully booked")
	}
	return nil
}

func (s *Service) resolveBasePrice(ctx context.Context, userID string) float64 {
	status, err := s.monolith.GetUserStatus(ctx, userID)
	if err != nil || status == "" {
		return 100.0
	}
	if strings.EqualFold(status, "VIP") {
		return 80.0
	}
	return 100.0
}

func (s *Service) resolvePromoDiscount(ctx context.Context, promoCode, userID string) float64 {
	if promoCode == "" {
		return 0
	}
	discount, err := s.monolith.ValidatePromo(ctx, promoCode, userID)
	if err != nil || discount == 0 {
		return 0
	}
	return discount
}

// ListBookings возвращает бронирования из Booking DB (по userID или все).
func (s *Service) ListBookings(ctx context.Context, userID string) ([]*model.Booking, error) {
	if userID != "" {
		return s.repo.ListByUserID(ctx, userID)
	}
	return s.repo.ListAll(ctx)
}
