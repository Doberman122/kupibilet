-- Инициализация тестовых данных для Купибилет

-- Аэропорты
INSERT INTO airports (code, name, city, country) VALUES
('SVO', 'Шереметьево', 'Москва', 'Россия'),
('DME', 'Домодедово', 'Москва', 'Россия'),
('VKO', 'Внуково', 'Москва', 'Россия'),
('LED', 'Пулково', 'Санкт-Петербург', 'Россия'),
('JFK', 'John F. Kennedy', 'Нью-Йорк', 'США'),
('LHR', 'Heathrow', 'Лондон', 'Великобритания'),
('CDG', 'Charles de Gaulle', 'Париж', 'Франция'),
('FRA', 'Frankfurt', 'Франкфурт', 'Германия'),
('DXB', 'Dubai International', 'Дубай', 'ОАЭ'),
('NRT', 'Narita', 'Токио', 'Япония')
ON CONFLICT (code) DO NOTHING;

-- Авиакомпании
INSERT INTO airlines (code, name, country) VALUES
('SU', 'Аэрофлот', 'Россия'),
('S7', 'S7 Airlines', 'Россия'),
('U6', 'Уральские авиалинии', 'Россия'),
('FV', 'Россия', 'Россия'),
('AA', 'American Airlines', 'США'),
('DL', 'Delta Air Lines', 'США'),
('BA', 'British Airways', 'Великобритания'),
('LH', 'Lufthansa', 'Германия'),
('AF', 'Air France', 'Франция'),
('EK', 'Emirates', 'ОАЭ'),
('JL', 'Japan Airlines', 'Япония')
ON CONFLICT (code) DO NOTHING;

-- Правила тарифов
INSERT INTO fare_rules (id, fare_id, refundable, changeable, baggage_included, cancellation_fee, change_fee, validity_period) VALUES
('rule_001', 'FL001', true, true, '1 piece up to 23kg', 2000, 1500, '1 year from issue date'),
('rule_002', 'FL002', true, true, '1 piece up to 23kg', 2000, 1500, '1 year from issue date'),
('rule_003', 'FL003', false, true, '1 piece up to 20kg', 5000, 3000, '6 months from issue date'),
('rule_004', 'FL004', true, false, '2 pieces up to 32kg each', 1000, 0, '2 years from issue date')
ON CONFLICT (id) DO NOTHING;

-- Тестовые пользователи
INSERT INTO users (id, email, phone, first_name, last_name, password, is_active, created_at, updated_at) VALUES
(1, 'admin@kupibitlet.com', '+79001234567', 'Админ', 'Админов', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', true, NOW(), NOW()),
(2, 'user@kupibitlet.com', '+79001234568', 'Пользователь', 'Пользователев', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', true, NOW(), NOW())
ON CONFLICT (email) DO NOTHING;

-- Профили пользователей
INSERT INTO user_profiles (user_id, loyalty_points, created_at) VALUES
(1, 5000, NOW()),
(2, 1000, NOW())
ON CONFLICT (user_id) DO NOTHING;

-- Тестовые сессии
INSERT INTO user_sessions (user_id, token, expires_at, created_at) VALUES
(1, 'admin_token_123', NOW() + INTERVAL '24 hours', NOW()),
(2, 'user_token_456', NOW() + INTERVAL '24 hours', NOW())
ON CONFLICT (token) DO NOTHING;

-- Транзакции лояльности
INSERT INTO loyalty_transactions (user_id, type, amount, description, created_at) VALUES
(1, 'earn', 1000, 'Регистрация', NOW() - INTERVAL '30 days'),
(1, 'earn', 2000, 'Первое бронирование', NOW() - INTERVAL '20 days'),
(1, 'earn', 2000, 'Второе бронирование', NOW() - INTERVAL '10 days'),
(2, 'earn', 1000, 'Регистрация', NOW() - INTERVAL '15 days'),
(2, 'earn', 500, 'Бонус за отзыв', NOW() - INTERVAL '5 days')
ON CONFLICT DO NOTHING;
