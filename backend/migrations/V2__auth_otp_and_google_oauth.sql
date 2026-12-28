-- V2: Email OTP table & Google OAuth columns on users (MySQL 8.0 idempotent)
SET @has_auth_provider = (
    SELECT COUNT(*)
    FROM information_schema.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE()
      AND TABLE_NAME = 'users'
      AND COLUMN_NAME = 'auth_provider'
);
SET @sql_auth_provider = IF(
    @has_auth_provider = 0,
    'ALTER TABLE `users` ADD COLUMN `auth_provider` varchar(20) DEFAULT ''LOCAL''',
    'SELECT 1'
);
PREPARE stmt_auth_provider FROM @sql_auth_provider;
EXECUTE stmt_auth_provider;
DEALLOCATE PREPARE stmt_auth_provider;

SET @has_provider_id = (
    SELECT COUNT(*)
    FROM information_schema.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE()
      AND TABLE_NAME = 'users'
      AND COLUMN_NAME = 'provider_id'
);
SET @sql_provider_id = IF(
    @has_provider_id = 0,
    'ALTER TABLE `users` ADD COLUMN `provider_id` varchar(255) DEFAULT NULL',
    'SELECT 1'
);
PREPARE stmt_provider_id FROM @sql_provider_id;
EXECUTE stmt_provider_id;
DEALLOCATE PREPARE stmt_provider_id;

CREATE TABLE IF NOT EXISTS `email_otps` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `email` varchar(255) NOT NULL,
  `purpose` varchar(32) NOT NULL,
  `otp_hash` varchar(255) DEFAULT NULL,
  `expires_at` datetime(6) DEFAULT NULL,
  `reset_token_hash` varchar(255) DEFAULT NULL,
  `reset_token_expires_at` datetime(6) DEFAULT NULL,
  `failed_attempts` int NOT NULL DEFAULT 0,
  `blocked_until` datetime(6) DEFAULT NULL,
  `send_count_window` int NOT NULL DEFAULT 0,
  `window_start_at` datetime(6) DEFAULT NULL,
  `last_sent_at` datetime(6) DEFAULT NULL,
  `used_at` datetime(6) DEFAULT NULL,
  `created_at` datetime(6) DEFAULT NULL,
  `updated_at` datetime(6) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_email_otp_email_purpose` (`email`, `purpose`),
  KEY `idx_email_otp_expires` (`expires_at`),
  KEY `idx_email_otp_blocked` (`blocked_until`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
