-- V7__constraints_and_indexes.sql
-- Additive, idempotent CHECK constraints and performance indexes for booking/payment integrity (MySQL 8.0+).

SET @sql = IF((SELECT COUNT(*) FROM information_schema.TABLE_CONSTRAINTS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'concessions' AND CONSTRAINT_NAME = 'chk_concessions_stock_nonneg') = 0, 'ALTER TABLE `concessions` ADD CONSTRAINT `chk_concessions_stock_nonneg` CHECK (`stock` >= 0)', 'SELECT 1');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = IF((SELECT COUNT(*) FROM information_schema.TABLE_CONSTRAINTS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'concessions' AND CONSTRAINT_NAME = 'chk_concessions_price_nonneg') = 0, 'ALTER TABLE `concessions` ADD CONSTRAINT `chk_concessions_price_nonneg` CHECK (`price` >= 0)', 'SELECT 1');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = IF((SELECT COUNT(*) FROM information_schema.TABLE_CONSTRAINTS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'booking_concessions' AND CONSTRAINT_NAME = 'chk_booking_concessions_qty_pos') = 0, 'ALTER TABLE `booking_concessions` ADD CONSTRAINT `chk_booking_concessions_qty_pos` CHECK (`quantity` > 0)', 'SELECT 1');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = IF((SELECT COUNT(*) FROM information_schema.TABLE_CONSTRAINTS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'bookings' AND CONSTRAINT_NAME = 'chk_bookings_final_nonneg') = 0, 'ALTER TABLE `bookings` ADD CONSTRAINT `chk_bookings_final_nonneg` CHECK (`final_amount` >= 0)', 'SELECT 1');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = IF((SELECT COUNT(*) FROM information_schema.TABLE_CONSTRAINTS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'reviews' AND CONSTRAINT_NAME = 'chk_reviews_rating_range') = 0, 'ALTER TABLE `reviews` ADD CONSTRAINT `chk_reviews_rating_range` CHECK (`rating` BETWEEN 1 AND 5)', 'SELECT 1');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = IF((SELECT COUNT(*) FROM information_schema.TABLE_CONSTRAINTS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'payments' AND CONSTRAINT_NAME = 'chk_payments_amount_nonneg') = 0, 'ALTER TABLE `payments` ADD CONSTRAINT `chk_payments_amount_nonneg` CHECK (`amount` >= 0)', 'SELECT 1');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = IF((SELECT COUNT(*) FROM information_schema.TABLE_CONSTRAINTS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'refund_requests' AND CONSTRAINT_NAME = 'chk_refund_requests_amount_pos') = 0, 'ALTER TABLE `refund_requests` ADD CONSTRAINT `chk_refund_requests_amount_pos` CHECK (`amount` > 0)', 'SELECT 1');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = IF((SELECT COUNT(*) FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'bookings' AND INDEX_NAME = 'idx_bookings_status_expires') = 0, 'ALTER TABLE `bookings` ADD INDEX `idx_bookings_status_expires` (`status`, `expires_at`)', 'SELECT 1');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;
