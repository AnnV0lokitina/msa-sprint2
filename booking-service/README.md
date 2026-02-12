# Booking Service (Go)

Микросервис бронирований по схеме **migration-phase1.puml**.

- **Входная точка** для booking-логики: клиенты вызывают REST (GET/POST /api/bookings).
- При создании бронирования **монолит** может перенаправлять запрос на этот сервис по **gRPC** (CreateBooking).
- Данные (user, hotel, promo, review) получаются через **REST** к монолиту.
- Своя **Booking DB**, публикация **BookingCreated** в Kafka.

## API

- **REST (chi)**  
  - `GET /api/bookings?userId=` — список бронирований (опционально по userId).  
  - `POST /api/bookings` — создание (query/form: userId, hotelId, promoCode).
- **gRPC (порт 9091)**  
  - `CreateBooking` — вызывается монолитом при перенаправлении create.  
  - `ListBookings` — список из своей БД.

## Конфигурация (env)

| Переменная | По умолчанию |
|------------|----------------|
| HTTP_PORT | 9090 |
| GRPC_PORT | 9091 |
| MONOLITH_BASE_URL | http://monolith:8080 |
| DATABASE_URL | postgres://booking:booking@booking-db:5432/booking?sslmode=disable |
| KAFKA_BROKERS | kafka:9092 |
| KAFKA_BOOKING_TOPIC | booking-events |

## Монолит

Чтобы монолит перенаправлял create на gRPC, в нём нужно вызывать Booking Service по адресу `BOOKING_SERVICE_GRPC_HOST:BOOKING_SERVICE_GRPC_PORT` (например `booking-service:9091`) вместо локального `BookingService`.






Кратко, что сделано:
1. Схема tasks/task2/results/migration-phase1.puml
Клиенты → Booking Service (REST) по бронированиям; остальные вызовы → Monolith (REST).
Monolith при create booking перенаправляет запрос на Booking Service по gRPC.
Booking Service получает данные (user, hotel, promo, review) через REST от монолита.
Booking Service пишет в Booking DB, шлёт в Kafka событие BookingCreated.
Booking History Service подписан на Kafka, пишет в History DB (отдельная БД), строит статистику асинхронно.
2. Переработан booking-service
gRPC‑сервер (порт 9091): реализованы CreateBooking и ListBookings из booking.proto — сюда монолит перенаправляет create.
REST‑клиент к монолиту (internal/restclient/monolith.go): валидация и данные только через REST:
/api/users/{id}/active, /blacklisted, /status
/api/hotels/{id}/operational, /fully-booked
/api/reviews/hotel/{id}/trusted
/api/promos/validate
В service перенесена логика валидации и расчёта цены (как в Java), без gRPC к монолиту.
REST API (chi) — входная точка: GET/POST /api/bookings.
Удалён старый gRPC‑клиент к монолиту.
Конфиг: MONOLITH_BASE_URL, GRPC_PORT; в docker-compose добавлен проброс порта 9091.
3. Новый микросервис booking-history-service
Kafka consumer топика booking-events, тип события BookingCreated.
Отдельная БД (History DB): таблицы booking_events, stats_by_user, stats_by_hotel, stats_by_day.
На каждое событие: запись в booking_events и обновление счётчиков/сумм по пользователям, отелям и дням.
Структура: cmd/booking-history-service, internal/config, internal/consumer, internal/repository, Dockerfile, README.
4. docker-compose.yml
booking-service: MONOLITH_BASE_URL, GRPC_PORT, порты 9090 (REST) и 9091 (gRPC).
booking-history-service: образ из booking-history-service, переменные для Kafka и History DB.
history-db: отдельный контейнер и volume history-db-data.
Удалён booking-statistics, вместо него используется booking-history-service.
В монолите зарезервированы переменные BOOKING_SERVICE_GRPC_HOST и BOOKING_SERVICE_GRPC_PORT для вызова gRPC при перенаправлении create (сам вызов в монолите нужно добавить в коде).
