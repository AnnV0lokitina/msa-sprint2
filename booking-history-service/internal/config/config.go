package config

import "os"

type Config struct {
	DatabaseURL   string
	KafkaBrokers  string
	KafkaTopic    string
	ConsumerGroup string
}

func Load() Config {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://history:history@history-db:5432/history?sslmode=disable"
	}
	brokers := os.Getenv("KAFKA_BROKERS")
	if brokers == "" {
		brokers = "kafka:9092"
	}
	topic := os.Getenv("KAFKA_BOOKING_TOPIC")
	if topic == "" {
		topic = "booking-events"
	}
	group := os.Getenv("KAFKA_CONSUMER_GROUP")
	if group == "" {
		group = "booking-history-service"
	}
	return Config{
		DatabaseURL:   dbURL,
		KafkaBrokers:  brokers,
		KafkaTopic:    topic,
		ConsumerGroup: group,
	}
}
