package consumer

import (
	"booking-history-service/internal/repository"
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/IBM/sarama"
)

const EventBookingCreated = "BookingCreated"

// KafkaEvent — формат события в Kafka (совпадает с booking-service).
type KafkaEvent struct {
	Type      string  `json:"type"`
	ID        string  `json:"id"`
	UserID    string  `json:"user_id"`
	HotelID   string  `json:"hotel_id"`
	PromoCode string  `json:"promo_code"`
	Price     float64 `json:"price"`
	CreatedAt string  `json:"created_at"`
}

// Consumer слушает Kafka и пишет в History DB.
type Consumer struct {
	repo repository.HistoryRepository
	log  *slog.Logger
}

// NewConsumer создаёт consumer.
func NewConsumer(repo repository.HistoryRepository, log *slog.Logger) *Consumer {
	return &Consumer{repo: repo, log: log}
}

// Setup реализует sarama.ConsumerGroupHandler.
func (c *Consumer) Setup(sarama.ConsumerGroupSession) error {
	return nil
}

// Cleanup реализует sarama.ConsumerGroupHandler.
func (c *Consumer) Cleanup(sarama.ConsumerGroupSession) error {
	return nil
}

// ConsumeClaim обрабатывает сообщения.
func (c *Consumer) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for msg := range claim.Messages() {
		var ev KafkaEvent
		if err := json.Unmarshal(msg.Value, &ev); err != nil {
			c.log.Warn("kafka message parse error", "err", err, "offset", msg.Offset)
			session.MarkMessage(msg, "")
			continue
		}
		if ev.Type != EventBookingCreated {
			session.MarkMessage(msg, "")
			continue
		}
		createdAt := time.Now()
		if ev.CreatedAt != "" {
			if t, err := time.Parse(time.RFC3339, ev.CreatedAt); err == nil {
				createdAt = t
			}
		}
		e := &repository.BookingEvent{
			BookingID: ev.ID,
			UserID:    ev.UserID,
			HotelID:   ev.HotelID,
			PromoCode: ev.PromoCode,
			Price:     ev.Price,
			CreatedAt: createdAt,
		}
		if err := c.repo.AppendEvent(session.Context(), e); err != nil {
			c.log.Error("append event", "err", err, "booking_id", ev.ID)
			// не коммитим offset — можно повторить
			continue
		}
		if err := c.repo.IncrementStats(session.Context(), e); err != nil {
			c.log.Error("increment stats", "err", err, "booking_id", ev.ID)
			continue
		}
		c.log.Debug("consumed BookingCreated", "booking_id", ev.ID, "user_id", ev.UserID, "hotel_id", ev.HotelID)
		session.MarkMessage(msg, "")
	}
	return nil
}

// Run запускает consumer group.
func (c *Consumer) Run(ctx context.Context, brokers []string, topic, group string) error {
	config := sarama.NewConfig()
	// Читать с начала топика, если у группы ещё нет сохранённого offset (важно для тестов:
	// consumer может стартовать после того, как события уже отправлены в Kafka).
	config.Consumer.Offsets.Initial = sarama.OffsetOldest
	config.Consumer.Group.Rebalance.GroupStrategies = []sarama.BalanceStrategy{sarama.NewBalanceStrategyRoundRobin()}
	client, err := sarama.NewConsumerGroup(brokers, group, config)
	if err != nil {
		return err
	}
	defer client.Close()
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
			if err := client.Consume(ctx, []string{topic}, c); err != nil {
				c.log.Warn("consume", "err", err)
			}
		}
	}
}
