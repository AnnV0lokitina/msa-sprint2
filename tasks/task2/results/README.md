# Результаты task2: миграция бронирований на микросервис

## Содержимое каталога

| Файл | Описание |
|------|----------|
| `docker-ps.txt` | Лог/скриншот `docker ps` — контейнеры стека task2 |
| `regress.sh` | Доработанный регрессионный тест (запуск из results/, фикстуры из того же каталога) |
| `init-fixtures.sql` | Фикстуры для БД монолита (users, hotels, reviews, promos, начальные booking) |
| `test-log.txt` | Вывод проведения тестовых запросов (регрессионный прогон) |
| `select-bookings-old-db.txt` | `SELECT * FROM booking` из БД монолита (старая система) после тестов |
| `select-bookings-new-db.txt` | `SELECT * FROM bookings` из БД booking-service (новая система) после тестов |
| `listing-bookings-rest.txt` | Листинг бронирований через REST API монолита (`GET /api/bookings`) |
| `listing-bookings-grpc.txt` | Листинг бронирований через gRPC микросервиса (команда grpcurl и формат ответа) |
| `select-booking-history.txt` | `SELECT *` из таблицы исторических данных о бронированиях (`booking_events`, БД history) |
| `README.md` | Этот файл: стратегия миграции и To Be |

---

## Стратегия миграции данных при запуске нового сервиса

### Текущая архитектура (As Is)

```puml
@startuml migration-phase1
!includeurl https://raw.githubusercontent.com/plantuml-stdlib/C4-PlantUML/master/C4_Component.puml

title Архитектура после этапа 1: Booking Service + Booking History + Kafka

LAYOUT_WITH_LEGEND()

System_Boundary(hotelio, "Hotelio после этапа 1 миграции") {

  Container(frontend, "Frontend", "React", "Веб-клиент")
  Container(mobile, "Mobile App", "Java/React Native", "Мобильный клиент")

  ' Входная точка для booking-логики — микросервис
  Container(booking_svc, "Booking Service", "Go", "Создание/получение бронирований.\nСвоя БД. Данные через REST к монолиту.\ngRPC Server — монолит перенаправляет операции чтения и записи.")

  ' Слушает Kafka, пишет статистику в отдельную БД
  Container(booking_history_svc, "Booking History Service", "Go", "Слушает BookingCreated.\nФормирует статистику асинхронно.\nОтдельная БД — без нагрузки на боевую.")

  ' Монолит: остальные домены; при create бронирования перенаправляет на gRPC
  Container(monolith, "Monolith", "Spring Boot", "User, Hotel, Promo, Review.\nREST для клиентов. При create booking\nперенаправляет запрос на gRPC (Booking Service).\nСписок бронирований пока в монолите — убирается позже.")

  Container(kafka, "Message Broker", "Kafka", "События: BookingCreated.\nПубликация из Booking Service,\nпотребление — Booking History Service.")

  ComponentDb(booking_db, "Booking DB", "PostgreSQL", "Хранит бронирования (боевая БД)")
  ComponentDb(history_db, "History DB", "PostgreSQL", "Статистика по бронированиям (отдельная БД)")
  ComponentDb(monolith_db, "Monolith DB", "PostgreSQL", "Users, hotels, promos, reviews")

  ' Клиенты: бронирования — входная точка Booking Service (REST)
  Rel(frontend, monolith, "REST\nотели, пользователи, промо, отзывы")
  Rel(mobile, monolith, "REST\nотели, пользователи, промо, отзывы")

  ' Монолит при create бронирования перенаправляет на gRPC Server (Booking Service)
  Rel(monolith, booking_svc, "gRPC\n перенаправление запросов")

  ' Данные в микросервисе получаются через REST
  Rel(booking_svc, monolith, "gRPC\nuser, hotel, promo, review")

  Rel(booking_svc, booking_db, "Reads/Writes")
  Rel(monolith, monolith_db, "Reads/Writes")
  Rel(booking_history_svc, history_db, "Writes\nстатистика")

  Rel(booking_svc, kafka, "publishes\nBookingCreated")
  Rel(kafka, booking_history_svc, "consumes\nBookingCreated")
}

Person(user, "Пользователь", "Клиент приложения")
Rel(user, frontend, "Uses")
Rel(user, mobile, "Uses")

@enduml
```

- **Монолит** принимает `POST /api/bookings` и для **создания** бронирования вызывает **Booking Service** по **gRPC** (`CreateBooking`).
- **Booking Service**:
  - Валидирует запрос через HTTP-вызовы к монолиту (пользователь, отель, отзывы, промокод);
  - Создаёт запись в **своей БД** (`bookings`) с UUID;
  - Публикует событие **BookingCreated** в Kafka;
  - Возвращает ответ по gRPC монолиту.
- **Монолит** по ответу gRPC **сохраняет копию** бронирования в **своей БД** (`booking`) — чтобы `GET /api/bookings` продолжал работать из локального репозитория без вызова микросервиса.
- **Booking History Service** подписан на топик `booking-events`, пишет события в таблицу `booking_events` и обновляет агрегаты (stats_by_user, stats_by_hotel, stats_by_day).

Итого: **двойная запись** для новых бронирований — в БД микросервиса (источник правды) и в БД монолита (для обратной совместимости API).

### Стратегия миграции при запуске нового сервиса

1. **Данные до миграции**  
   Исторические бронирования остаются только в БД монолита. Их **не** переносили в БД booking-service при первом запуске: новый сервис стартует с пустой таблицей `bookings`.

2. **Новые бронирования**  
   С момента включения gRPC-интеграции все новые бронирования создаются через Booking Service: запись появляется в `bookings` (новая БД) и дублируется в `booking` (монолит) для единого REST-списка.

3. **Чтение списка**  
   `GET /api/bookings` по-прежнему отдаётся монолитом из своей таблицы `booking`. Так сохраняется совместимость без смены контракта и без объединения двух БД в одном запросе.

4. **Опциональная синхронизация истории**  
   При необходимости переноса старых данных можно один раз прогнать ETL: выборка из `booking` монолита и вставка в `bookings` микросервиса (с маппингом id → UUID). После этого можно перейти к стратегии «список только из микросервиса», если решите убрать дублирование.

5. **События и история**  
   Только **новые** создания бронирований попадают в Kafka и в `booking_events`. Старые бронирования в исторический сервис не реплицируются, если не делать отдельную загрузку.

---

## Стратегия To Be (целевая архитектура)

```puml
@startuml
!includeurl https://raw.githubusercontent.com/plantuml-stdlib/C4-PlantUML/master/C4_Component.puml

LAYOUT_WITH_LEGEND()

System_Boundary(hotelio, "Hotelio Microservices") {

  Container(frontend, "Frontend", "React", "Фронтенд Hotelio")

  Container(mobile, "MobileApp", "Java", "Мобильное приложение Hotelio")

  Container(api_gateway, "Api Gateway (replicated)", "Kong", "аутентификация")
  Container(graph_ql, "Federation (replicated)", "Apollo Federation", "авторизация")



  Container(booking, "Booking", "Node", "Сервис бронирования")
  Container(hotel, "Hotel", "Node", "Сервис отеля")
  Container(promo, "Promo", "Node", "Сервис промокода")
  Container(review, "Review", "Node", "Сервис отзыва")
  Container(users_list, "Users", "Node", "Сервис пользователя")
  Container(message_broker, "Message Broker", "Kafka", "Очередь событий: booking.created")

  ' DB
  'ComponentDb(postgres, "Monolith DB", "PostgreSQL", "Stores users, hotels, bookings, reviews, promos")

  ComponentDb(booking_postgres, "Booking DB", "PostgreSQL", "Хранит бронирования")
  ComponentDb(hotel_postgres, "Hotel DB", "PostgreSQL", "Хранит отели")
  ComponentDb(promo_postgres, "Promo DB", "PostgreSQL", "Хранит промо-коды")
  ComponentDb(review_postgres, "Review DB", "PostgreSQL", "Хранит отзывы")
  ComponentDb(user_postgres, "User DB", "PostgreSQL", "Хранит пользователей")


    Rel(frontend, api_gateway, "GraphQL")
    Rel(mobile, api_gateway, "GraphQL")

    Rel(api_gateway, graph_ql, "GraphQL")

    Rel(graph_ql, booking, "GraphQL")
    Rel(graph_ql, users_list, "GraphQL")
    Rel(graph_ql, hotel, "GraphQL")
    Rel(graph_ql, promo, "GraphQL")
    Rel(graph_ql, review, "GraphQL")

    Rel(booking, booking_postgres, "Reads/Writes")
    Rel(users_list, user_postgres, "Reads/Writes")
    Rel(hotel, hotel_postgres, "Reads/Writes")
    Rel(promo, promo_postgres, "Reads/Writes")
    Rel(review, review_postgres, "Reads/Writes")

    Rel(promo, users_list, "uses")

    Rel(booking, users_list, "uses")
    Rel(booking, hotel, "uses")
    Rel(booking, promo, "uses")
    Rel(booking, review, "uses")

    Rel(booking, message_broker, "publishes BookingCreated")
    Rel(message_broker, hotel, "BookingCreated")
    Rel(message_broker, promo, "BookingCreated")
  '}
}

Person(user, "User", "Interacts with frontend")
Rel(user, frontend, "Uses")
Rel(user, mobile, "Uses")
'Rel(user, promoController, "Uses")
'Rel(user, reviewController, "Uses")
'Rel(user, userController, "Uses")
@enduml
```

По целевой диаграмме (C4, микросервисы Hotelio):

- **Клиенты**: Frontend (React), Mobile (Java) → обращаются к **API Gateway** (Kong), далее **GraphQL Federation** (Apollo).
- **Доменные сервисы**: Booking, Hotel, Promo, Review, Users — каждый со своей БД (PostgreSQL). GraphQL Federation вызывает их по отдельности.
- **Booking** публикует событие **BookingCreated** в **Message Broker (Kafka)**; другие сервисы (Hotel, Promo и т.д.) при необходимости подписываются на события.
- Монолит как единое приложение **уходит**: его домены заменяются на отдельные сервисы; нагрузка и масштабирование — по сервисам.

Текущий шаг task2 — **вынести только домен бронирований** в микросервис с gRPC и своей БД, сохраняя вызовы валидации к монолиту. To Be — полный переход на отдельные микросервисы (User, Hotel, Review, Promo, Booking) за общим API (Gateway + GraphQL) и событийной шиной.
