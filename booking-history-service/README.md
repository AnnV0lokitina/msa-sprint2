# Booking History Service (Go)

Слушает Kafka (события **BookingCreated**), пишет в **отдельную БД** (History DB). Формирует статистику асинхронно, без нагрузки на боевую БД бронирований.

## Поведение

- Consumer group читает топик `booking-events`.
- На каждое событие `BookingCreated`: запись в `booking_events`, обновление агрегатов:
  - **stats_by_user** — по пользователям;
  - **stats_by_hotel** — по отелям;
  - **stats_by_day** — по дням.

## Конфигурация (env)

| Переменная | По умолчанию |
|------------|----------------|
| DATABASE_URL | postgres://history:history@history-db:5432/history?sslmode=disable |
| KAFKA_BROKERS | kafka:9092 |
| KAFKA_BOOKING_TOPIC | booking-events |
| KAFKA_CONSUMER_GROUP | booking-history-service |

## Запуск

```bash
go build -o booking-history-service ./cmd/booking-history-service
./booking-history-service
```

Или через Docker Compose из каталога task2 (сервис `booking-history-service`, БД `history-db`).
