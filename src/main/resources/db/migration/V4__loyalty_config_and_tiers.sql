CREATE TABLE IF NOT EXISTS `loyalty_configs` (
  `id` bigint NOT NULL DEFAULT 1,
  `vnd_per_point` decimal(10,0) NOT NULL DEFAULT 10000,
  `point_redeem_value_vnd` decimal(10,0) NOT NULL DEFAULT 1000,
  `max_redeem_percent` int NOT NULL DEFAULT 50,
  `silver_min_points` int NOT NULL DEFAULT 500,
  `silver_min_spend` decimal(14,0) NOT NULL DEFAULT 2000000,
  `silver_min_tickets` int NOT NULL DEFAULT 5,
  `silver_multiplier` decimal(4,2) NOT NULL DEFAULT 1.10,
  `gold_min_points` int NOT NULL DEFAULT 2000,
  `gold_min_spend` decimal(14,0) NOT NULL DEFAULT 5000000,
  `gold_min_tickets` int NOT NULL DEFAULT 15,
  `gold_multiplier` decimal(4,2) NOT NULL DEFAULT 1.25,
  `platinum_min_points` int NOT NULL DEFAULT 5000,
  `platinum_min_spend` decimal(14,0) NOT NULL DEFAULT 10000000,
  `platinum_min_tickets` int NOT NULL DEFAULT 30,
  `platinum_multiplier` decimal(4,2) NOT NULL DEFAULT 1.50,
  `updated_at` datetime(6) DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

INSERT IGNORE INTO `loyalty_configs` (
  `id`, `vnd_per_point`, `point_redeem_value_vnd`, `max_redeem_percent`,
  `silver_min_points`, `silver_min_spend`, `silver_min_tickets`, `silver_multiplier`,
  `gold_min_points`, `gold_min_spend`, `gold_min_tickets`, `gold_multiplier`,
  `platinum_min_points`, `platinum_min_spend`, `platinum_min_tickets`, `platinum_multiplier`,
  `updated_at`
) VALUES (
  1, 10000, 1000, 50,
  500, 2000000, 5, 1.10,
  2000, 5000000, 15, 1.25,
  5000, 10000000, 30, 1.50,
  NOW(6)
);

ALTER TABLE `loyalty_points`
  ADD COLUMN IF NOT EXISTS `total_spend` decimal(14,0) NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS `total_tickets` int NOT NULL DEFAULT 0;

ALTER TABLE `bookings`
  ADD COLUMN IF NOT EXISTS `points_used` int NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS `points_discount` decimal(10,0) NOT NULL DEFAULT 0;
