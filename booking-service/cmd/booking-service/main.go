package main

import (
	"booking-service/internal/config"
	"booking-service/internal/grpcclient/bookingpb"
	"booking-service/internal/grpcserver"
	"booking-service/internal/kafka"
	"booking-service/internal/model"
	"booking-service/internal/repository"
	"booking-service/internal/restclient"
	"booking-service/internal/service"
	"context"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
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

	if err := repository.InitSchema(ctx, pool); err != nil {
		log.Error("init schema", "err", err)
		os.Exit(1)
	}

	repo := repository.NewPostgresRepository(pool)
	monolith := restclient.NewMonolith(cfg.MonolithBaseURL)

	brokers := strings.Split(cfg.KafkaBrokers, ",")
	for i := range brokers {
		brokers[i] = strings.TrimSpace(brokers[i])
	}
	kafkaProducer, err := kafka.NewProducer(brokers, cfg.KafkaTopic, log)
	if err != nil {
		log.Warn("kafka producer unavailable", "err", err)
		kafkaProducer = nil
	}
	if kafkaProducer != nil {
		defer kafkaProducer.Close()
	}

	var kafkaPub service.KafkaPublisher = kafkaProducer
	if kafkaProducer == nil {
		kafkaPub = &noopKafkaProducer{}
	}

	svc := service.NewService(repo, monolith, kafkaPub, log)

	grpcSrv := grpc.NewServer()
	bookingpb.RegisterBookingServiceServer(grpcSrv, grpcserver.NewServer(svc))
	lis, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		log.Error("grpc listen", "err", err)
		os.Exit(1)
	}
	go func() {
		log.Info("grpc server listening", "port", cfg.GRPCPort)
		if err := grpcSrv.Serve(lis); err != nil {
			log.Error("grpc server", "err", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	grpcSrv.GracefulStop()
}

type noopKafkaProducer struct{}

func (noopKafkaProducer) PublishBookingCreated(context.Context, *model.Booking) error { return nil }
func (noopKafkaProducer) Close() error                                                { return nil }
