-- Создание базы данных для проекта Купибилет
CREATE DATABASE IF NOT EXISTS kupibitlet;

-- Создание пользователя для приложения
CREATE USER IF NOT EXISTS 'kupibitlet_user'@'%' IDENTIFIED BY 'kupibitlet_password';
GRANT ALL PRIVILEGES ON kupibitlet.* TO 'kupibitlet_user'@'%';
FLUSH PRIVILEGES;

-- Используем базу данных
USE kupibitlet;

-- Создание таблиц для мониторинга
CREATE TABLE IF NOT EXISTS service_health (
    id INT AUTO_INCREMENT PRIMARY KEY,
    service_name VARCHAR(100) NOT NULL,
    status VARCHAR(20) NOT NULL,
    last_check TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    response_time_ms INT,
    error_message TEXT
);

-- Создание таблиц для логирования
CREATE TABLE IF NOT EXISTS audit_logs (
    id INT AUTO_INCREMENT PRIMARY KEY,
    service_name VARCHAR(100) NOT NULL,
    user_id INT,
    action VARCHAR(100) NOT NULL,
    resource_type VARCHAR(50),
    resource_id INT,
    details JSON,
    ip_address VARCHAR(45),
    user_agent TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Создание индексов для производительности
CREATE INDEX idx_audit_logs_service ON audit_logs(service_name);
CREATE INDEX idx_audit_logs_user ON audit_logs(user_id);
CREATE INDEX idx_audit_logs_created_at ON audit_logs(created_at);

-- Вставка тестовых данных
INSERT INTO service_health (service_name, status, response_time_ms) VALUES
('flight-search-service', 'healthy', 45),
('booking-service', 'healthy', 32),
('payment-service', 'healthy', 28),
('notification-service', 'healthy', 15),
('user-service', 'healthy', 22);

-- Создание представлений для аналитики
CREATE VIEW IF NOT EXISTS daily_bookings AS
SELECT 
    DATE(created_at) as booking_date,
    COUNT(*) as total_bookings,
    SUM(total_amount) as total_revenue,
    AVG(total_amount) as avg_booking_value
FROM bookings 
WHERE created_at >= DATE_SUB(NOW(), INTERVAL 30 DAY)
GROUP BY DATE(created_at)
ORDER BY booking_date DESC;

CREATE VIEW IF NOT EXISTS user_activity AS
SELECT 
    u.id as user_id,
    u.email,
    u.first_name,
    u.last_name,
    COUNT(b.id) as total_bookings,
    SUM(b.total_amount) as total_spent,
    MAX(b.created_at) as last_booking_date
FROM users u
LEFT JOIN bookings b ON u.id = b.user_id
GROUP BY u.id, u.email, u.first_name, u.last_name
ORDER BY total_spent DESC;

-- Создание процедур для автоматизации
DELIMITER //

CREATE PROCEDURE IF NOT EXISTS CleanupExpiredSessions()
BEGIN
    DELETE FROM user_sessions 
    WHERE expires_at < NOW();
    
    SELECT ROW_COUNT() as deleted_sessions;
END //

CREATE PROCEDURE IF NOT EXISTS GetServiceStats()
BEGIN
    SELECT 
        service_name,
        COUNT(*) as total_checks,
        AVG(response_time_ms) as avg_response_time,
        SUM(CASE WHEN status = 'healthy' THEN 1 ELSE 0 END) as healthy_checks,
        SUM(CASE WHEN status = 'unhealthy' THEN 1 ELSE 0 END) as unhealthy_checks
    FROM service_health 
    WHERE last_check >= DATE_SUB(NOW(), INTERVAL 24 HOUR)
    GROUP BY service_name;
END //

DELIMITER ;

-- Создание событий для автоматической очистки
CREATE EVENT IF NOT EXISTS cleanup_old_logs
ON SCHEDULE EVERY 1 DAY
STARTS CURRENT_TIMESTAMP
DO
    DELETE FROM audit_logs 
    WHERE created_at < DATE_SUB(NOW(), INTERVAL 90 DAY);

CREATE EVENT IF NOT EXISTS cleanup_expired_sessions
ON SCHEDULE EVERY 1 HOUR
STARTS CURRENT_TIMESTAMP
DO
    CALL CleanupExpiredSessions();

-- Включение планировщика событий
SET GLOBAL event_scheduler = ON;
