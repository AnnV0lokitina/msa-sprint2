-- Фикстуры бронирований для GraphQL-запроса bookingsByUser(userId: "user1")
-- Отели test-hotel-1, test-hotel-2 должны существовать в монолите (загрузите test/init-fixtures.sql в monolith-db при необходимости).

INSERT INTO bookings (id, user_id, hotel_id, promo_code, discount_percent, price, created_at)
VALUES
  ('b-user1-1', 'user1', 'test-hotel-1', 'TESTCODE1', 10.0, 90.0, NOW()),
  ('b-user1-2', 'user1', 'test-hotel-2', NULL, 0.0, 120.0, NOW() - INTERVAL '1 day')
ON CONFLICT (id) DO NOTHING;
