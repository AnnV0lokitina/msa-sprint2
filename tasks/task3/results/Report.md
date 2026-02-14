# Task3 — Федеративный GraphQL API

## Задание

Реализовать федеративный GraphQL API с тремя модулями и выделением промокодов.

### 1. Booking-subgraph

- Бронирования возвращаются по `userId`.
- Поля: `id`, `userId`, `hotelId`, `promoCode`, `discountPercent`.
- Заменить заглушки на реальные вызовы (БД, REST, gRPC).
- Реализовать ACL: пользователь видит только свои бронирования.

### 2. Hotel-subgraph

- Возвращает описание отелей.
- Используется для `hotel { ... }` внутри бронирования.
- Обращение к внешнему API или сервису.
- Разрешён `__resolveReference` по ID.

### 3. Apollo Gateway

- Агрегирует схемы booking и hotel.
- Проксирует запросы к нужным подграфам.

### 4. Выделение промокодов в отдельный сабграф

Новый сабграф `promocode-subgraph`: перенос типов/логики промокодов из монолита, управление промокодами.

**Booking-subgraph (исходный):**

```graphql
type Booking @key(fields: "id") {
  id: ID!
  userId: ID!
  hotelId: ID!
  promoCode: String
  discountPercent: Float
  checkIn: String!
  checkOut: String!
  status: BookingStatus!
}

type Query {
  userBookings(userId: ID!): [Booking!]!
  booking(id: ID!): Booking
}
```

**Promocode-subgraph (новый):**

```graphql
extend type Booking @key(fields: "id") {
  id: ID! @external
  promoCode: String @external
  discountPercent: Float! @override(from: "booking-subgraph")
  discountInfo: DiscountInfo @requires(fields: "promoCode")
}

type DiscountInfo {
  isValid: Boolean!
  originalDiscount: Float!
  finalDiscount: Float!
  description: String
  expiresAt: String
  applicableHotels: [ID!]!
}

type Query {
  validatePromoCode(code: String!, hotelId: ID): DiscountInfo!
  activePromoCodes: [DiscountInfo!]!
}
```

**Пример запроса:**

```graphql
query GetUserBookings {
  userBookings(userId: "123") {
    id
    promoCode
    hotel { name }
    discountPercent   # из promocode-subgraph (переопределено)
    discountInfo {
      isValid
      originalDiscount
      finalDiscount
      description
    }
  }
}
```

### 5. Решение проблемы N+1 в hotel-subgraph

При запросе бронирований с полями отеля не должно быть N+1 запросов. Требуется:

- Добавить поле `hotelsByIds(ids: [ID!]!): [Hotel]!` в Query.
- Модифицировать `__resolveReference` для использования батчинга.
- Использовать DataLoader для устранения дублирующихся запросов и кеширования.

---

## Отчёт о выполнении

### Итог

Реализованы: федеративный Apollo Gateway (порт 4005), передача заголовков в подграфы, booking-subgraph с gRPC и ACL, hotel-subgraph с DataLoader (без N+1), promocode-subgraph с `@override` и `DiscountInfo`, поддержка NULL для `promo_code` в booking-service, фикстуры и инструкции в `start.md`.

---

### 1. Booking-subgraph — выполнено

| Требование | Реализация |
|------------|------------|
| Бронирования по `userId` | Запрос `bookingsByUser(userId)`; данные из gRPC `ListBookings(BookingListRequest)` по адресу `BOOKING_GRPC_HOST:BOOKING_GRPC_PORT`, proto из `proto/booking.proto`. |
| Поля `id`, `userId`, `hotelId`, `promoCode`, `discountPercent` | Маппинг ответа gRPC (snake_case) в тип GraphQL `Booking`; `discountPercent` — `Float` (без округления) для совместимости с promocode-subgraph. |
| Реальные вызовы вместо заглушек | gRPC-клиент (`@grpc/grpc-js`, `@grpc/proto-loader`) к booking-service. |
| ACL | Пользователь из заголовка `x-user-id`. Нет заголовка → ошибка **"Unauthorized: x-user-id header required"**. `userId` в запросе не совпадает с `x-user-id` → ошибка **"Deny"**. |

---

### 2. Hotel-subgraph — выполнено

| Требование | Реализация |
|------------|------------|
| Описание отелей | Данные из внешнего API (монолит); маппинг в тип `Hotel`. |
| Использование в `hotel { ... }` внутри бронирования | Тип `Booking` с полем `hotel: Hotel`; `__resolveReference` по `id` для федерации. |
| Внешний API/сервис | Обращение к монолиту (REST). |
| `__resolveReference` по ID | Реализован через DataLoader: `hotelLoader.load(ref.id)` (см. п. 5). |
| Поле `name` отеля | В монолите нет `name`, есть `description` и `city`; в маппинге: `name: h.name ?? h.description ?? null`. |

---

### 3. Apollo Gateway — выполнено

| Требование | Реализация |
|------------|------------|
| Агрегация схем booking и hotel | Gateway объединяет booking-subgraph, hotel-subgraph и promocode-subgraph. |
| Проксирование запросов к подграфам | Стандартное поведение Apollo Gateway; добавлена передача заголовков в подграфы. |
| Передача заголовков | Класс `HeaderForwardingDataSource` (наследник `RemoteGraphQLDataSource`), в `willSendRequest` пробрасываются `x-user-id`, `X-User-Id`, `authorization`, `Authorization` — для ACL в booking-subgraph. |

---

### 4. Promocode-subgraph — выполнено

| Требование | Реализация |
|------------|------------|
| Новый сабграф | `promocode-subgraph`: расширение `Booking`, тип `DiscountInfo`, запросы `validatePromoCode`, `activePromoCodes`. |
| `@override` для `discountPercent` | В схеме: `discountPercent: Float! @override(from: "booking")` с `@requires(fields: "promoCode")`; в `@link` импортирована директива `@override` (Federation v2). |
| `DiscountInfo` и `@requires` | Тип с полями `isValid`, `originalDiscount`, `finalDiscount`, `description`, `expiresAt`, `applicableHotels`; поле `discountInfo` с `@requires(fields: "promoCode")`. |
| Резолверы | `discountPercent` — максимум из скидки бронирования и скидки промокода; `discountInfo` — валидация через монолит `MONOLITH_URL/api/promos/{code}`. |
| Docker | Сервис `promocode-subgraph` (порт 4003, `MONOLITH_URL`), подключён к gateway. |

---

### 5. Решение N+1 в hotel-subgraph — выполнено

| Требование | Реализация |
|------------|------------|
| Поле `hotelsByIds(ids: [ID!]!): [Hotel]!` | Добавлено в Query; резолвер через `hotelLoader.loadMany(ids)`. |
| Батчинг в `__resolveReference` | Вместо отдельного запроса на каждый вызов: `__resolveReference` вызывает `hotelLoader.load(ref.id)`; в одном тике все `load(id)` собираются в один батч с уникальными `id`, один вызов `fetchHotelsByIds(ids)` в монолит. |
| DataLoader | Зависимость `dataloader`; `createHotelLoader()` создаёт DataLoader на каждый запрос (через context) с `cache: true`. Батч-функция возвращает массив в порядке `ids`; ошибки по отдельным id → `null` в результате. |

---

### Дополнительно

- **Booking-service (Go):** поле `PromoCode` изменено на `*string` для NULL в БД; обновлены grpcserver, service, kafka/producer.
- **Docker Compose:** в `task3/docker-compose.yml` добавлены booking-service, booking-db, kafka, zookeeper; gateway на портах `4005:4000`; отдельный `booking-subgraph/docker-compose.yml` для локальной разработки.
- **Фикстуры:** `booking-fixtures.sql` (бронирования для user1), `monolith-fixtures.sql` (отели и промокоды); команды загрузки в `start.md`.

---

### Как проверять

Запуск: из каталога `task3` выполнить `docker compose up --build`.

Запрос с заголовком пользователя (порт gateway 4005):

```bash
curl -s -X POST http://localhost:4005/ \
  -H "Content-Type: application/json" \
  -H "x-user-id: test-user-2" \
  -d '{"query":"query { bookingsByUser(userId: \"test-user-2\") { id userId hotelId promoCode discountPercent hotel { name } discountInfo { isValid finalDiscount } } }"}'
```

Без `x-user-id` или при несовпадении `userId` с заголовком — ошибка Unauthorized или Deny.
