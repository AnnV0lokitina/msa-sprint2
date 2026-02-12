package main

import (
	"booking-history-service/internal/config"
	"booking-history-service/internal/consumer"
	"booking-history-service/internal/repository"
	"context"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	cfg := config.Load()

	ctx := context.Background()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("database connection", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	repo := repository.NewPostgresRepository(pool)
	if err := repo.InitSchema(ctx); err != nil {
		log.Error("init schema", "err", err)
		os.Exit(1)
	}

	c := consumer.NewConsumer(repo, log)
	brokers := strings.Split(cfg.KafkaBrokers, ",")
	for i := range brokers {
		brokers[i] = strings.TrimSpace(brokers[i])
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		if err := c.Run(ctx, brokers, cfg.KafkaTopic, cfg.ConsumerGroup); err != nil && ctx.Err() == nil {
			log.Error("consumer run", "err", err)
		}
	}()

	log.Info("booking-history-service started", "topic", cfg.KafkaTopic, "group", cfg.ConsumerGroup)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	cancel()
}
