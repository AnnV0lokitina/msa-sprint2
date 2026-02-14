package kafka

import (
	"booking-service/internal/model"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/IBM/sarama"
)

// EventType — тип события для Kafka.
const (
	EventBookingCreated = "BookingCreated"
)

// BookingEvent — событие бронирования для Kafka (по пользователям, отелям, дням и т.д.).
type BookingEvent struct {
	Type      string  `json:"type"`
	ID        string  `json:"id"`
	UserID    string  `json:"user_id"`
	HotelID   string  `json:"hotel_id"`
	PromoCode string  `json:"promo_code,omitempty"`
	Price     float64 `json:"price"`
	CreatedAt string  `json:"created_at"` // ISO-8601 для агрегации по дням
}

// Producer публикует события бронирований в Kafka.
type Producer struct {
	producer sarama.SyncProducer
	topic    string
	log      *slog.Logger
}

// NewProducer создаёт Kafka producer.
func NewProducer(brokers []string, topic string, log *slog.Logger) (*Producer, error) {
	cfg := sarama.NewConfig()
	cfg.Producer.RequiredAcks = sarama.WaitForLocal
	cfg.Producer.Return.Successes = true
	p, err := sarama.NewSyncProducer(brokers, cfg)
	if err != nil {
		return nil, fmt.Errorf("kafka sync producer: %w", err)
	}
	return &Producer{producer: p, topic: topic, log: log}, nil
}

// PublishBookingCreated отправляет событие BookingCreated (по пользователям, отелям, дням).
func (p *Producer) PublishBookingCreated(ctx context.Context, b *model.Booking) error {
	promoCode := ""
	if b.PromoCode != nil {
		promoCode = *b.PromoCode
	}
	ev := BookingEvent{
		Type:      EventBookingCreated,
		ID:        b.ID,
		UserID:    b.UserID,
		HotelID:   b.HotelID,
		PromoCode: promoCode,
		Price:     b.Price,
		CreatedAt: b.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	payload, err := json.Marshal(ev)
	if err != nil {
		return err
	}
	msg := &sarama.ProducerMessage{
		Topic: p.topic,
		Key:   sarama.StringEncoder(b.ID),
		Value: sarama.ByteEncoder(payload),
	}
	_, _, err = p.producer.SendMessage(msg)
	if err != nil {
		return err
	}
	p.log.Debug("kafka: published BookingCreated", "booking_id", b.ID, "user_id", b.UserID, "hotel_id", b.HotelID)
	return nil
}

// Close закрывает producer.
func (p *Producer) Close() error {
	return p.producer.Close()
}
