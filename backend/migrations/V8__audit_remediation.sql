-- V8__audit_remediation.sql
-- Additive, idempotent schema fixes for audit findings:
--   PM-5: Dedicated UNIQUE column payments.sepay_tx_id for DB-enforced SePay deduplication
--   AW-3 / AW-8: news_posts event_date, location, images, updated_at columns
--   ADM-9: Widen actors.avatar_url and directors.avatar_url to VARCHAR(500)
--   BK-14: Drop duplicate index bookings.idx_bookings_status_expires (V0 already has idx_booking_status_expires)

-- 1. payments.sepay_tx_id + UNIQUE KEY
SET @sql = IF(
  (SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'payments' AND COLUMN_NAME = 'sepay_tx_id') = 0,
  'ALTER TABLE `payments` ADD COLUMN `sepay_tx_id` VARCHAR(100) NULL',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = IF(
  (SELECT COUNT(*) FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'payments' AND INDEX_NAME = 'uq_payments_sepay_tx_id') = 0,
  'ALTER TABLE `payments` ADD UNIQUE KEY `uq_payments_sepay_tx_id` (`sepay_tx_id`)',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

-- 2. news_posts festival & audit columns
SET @sql = IF(
  (SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'news_posts' AND COLUMN_NAME = 'event_date') = 0,
  'ALTER TABLE `news_posts` ADD COLUMN `event_date` DATETIME(6) NULL',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = IF(
  (SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'news_posts' AND COLUMN_NAME = 'location') = 0,
  'ALTER TABLE `news_posts` ADD COLUMN `location` VARCHAR(255) NULL',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = IF(
  (SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'news_posts' AND COLUMN_NAME = 'images') = 0,
  'ALTER TABLE `news_posts` ADD COLUMN `images` TEXT NULL',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = IF(
  (SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'news_posts' AND COLUMN_NAME = 'updated_at') = 0,
  'ALTER TABLE `news_posts` ADD COLUMN `updated_at` DATETIME(6) NULL',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

-- 3. Widen actors.avatar_url and directors.avatar_url to match PersonRequest max=500
SET @sql = IF(
  (SELECT COALESCE(CHARACTER_MAXIMUM_LENGTH, 0) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'actors' AND COLUMN_NAME = 'avatar_url') < 500,
  'ALTER TABLE `actors` MODIFY COLUMN `avatar_url` VARCHAR(500) NULL',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = IF(
  (SELECT COALESCE(CHARACTER_MAXIMUM_LENGTH, 0) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'directors' AND COLUMN_NAME = 'avatar_url') < 500,
  'ALTER TABLE `directors` MODIFY COLUMN `avatar_url` VARCHAR(500) NULL',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

-- 4. Drop duplicate index on bookings (keep V0's idx_booking_status_expires)
SET @sql = IF(
  (SELECT COUNT(*) FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'bookings' AND INDEX_NAME = 'idx_bookings_status_expires') > 0
  AND (SELECT COUNT(*) FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'bookings' AND INDEX_NAME = 'idx_booking_status_expires') > 0,
  'ALTER TABLE `bookings` DROP INDEX `idx_bookings_status_expires`',
  'SELECT 1'
);
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;
