package config

import "os"

// Config — конфигурация Booking Service (только gRPC, без REST).
type Config struct {
	GRPCPort        string
	MonolithBaseURL string
	DatabaseURL     string
	KafkaBrokers    string
	KafkaTopic      string
}

// Load загружает конфиг из переменных окружения.
func Load() Config {
	grpcPort := os.Getenv("GRPC_PORT")
	if grpcPort == "" {
		grpcPort = "9091"
	}
	monolithURL := os.Getenv("MONOLITH_BASE_URL")
	if monolithURL == "" {
		monolithURL = "http://monolith:8080"
	}
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://booking:booking@booking-db:5432/booking?sslmode=disable"
	}
	brokers := os.Getenv("KAFKA_BROKERS")
	if brokers == "" {
		brokers = "kafka:9092"
	}
	topic := os.Getenv("KAFKA_BOOKING_TOPIC")
	if topic == "" {
		topic = "booking-events"
	}
	return Config{
		GRPCPort:        grpcPort,
		MonolithBaseURL: monolithURL,
		DatabaseURL:     dbURL,
		KafkaBrokers:    brokers,
		KafkaTopic:      topic,
	}
}
