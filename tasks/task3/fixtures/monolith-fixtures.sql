-- Отели и промокоды для GraphQL (без удаления существующих данных).
-- Подставляет отели test-hotel-1, test-hotel-2 и промокод TESTCODE1 для скидок.

INSERT INTO hotel (id, operational, fully_booked, city, rating, description)
VALUES
  ('test-hotel-1', true, false, 'Seoul', 4.7, 'Modern hotel in Seoul downtown with spa and skybar.'),
  ('test-hotel-2', true, true, 'Busan', 4.5, 'Luxury beach resort in Busan with ocean view.'),
  ('test-hotel-3', false, false, 'Daegu', 3.8, 'Affordable business hotel in Daegu center.')
ON CONFLICT (id) DO NOTHING;

INSERT INTO promo_code (code, discount, vip_only, expired, valid_until, description)
VALUES
  ('TESTCODE1', 10.0, false, false, '2099-12-31', 'Обычный промокод'),
  ('TESTCODE-VIP', 20.0, true, false, '2099-12-31', 'Только для VIP'),
  ('TESTCODE-OLD', 5.0, false, true, '2000-01-01', 'Истёкший промокод')
ON CONFLICT (code) DO NOTHING;
