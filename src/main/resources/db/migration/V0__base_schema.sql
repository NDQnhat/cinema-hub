-- V0: Base schema for fresh database initialization
-- Existing non-empty databases baseline at version 0 and start migrating from V1.

SET @OLD_FOREIGN_KEY_CHECKS = @@FOREIGN_KEY_CHECKS;
SET FOREIGN_KEY_CHECKS = 0;

CREATE TABLE IF NOT EXISTS `actors` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `avatar_url` varchar(255) DEFAULT NULL,
  `bio` text,
  `full_name` varchar(255) NOT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `audit_logs` (
  `created_at` datetime(6) DEFAULT NULL,
  `entity_id` bigint NOT NULL,
  `id` bigint NOT NULL AUTO_INCREMENT,
  `user_id` bigint DEFAULT NULL,
  `ip_address` varchar(45) DEFAULT NULL,
  `action` varchar(100) NOT NULL,
  `entity_name` varchar(100) NOT NULL,
  `new_data` json DEFAULT NULL,
  `old_data` json DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_audit_entity` (`entity_name`,`entity_id`),
  KEY `FKjs4iimve3y0xssbtve5ysyef0` (`user_id`),
  CONSTRAINT `FKjs4iimve3y0xssbtve5ysyef0` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `booking_concessions` (
  `quantity` int NOT NULL,
  `unit_price` decimal(10,0) NOT NULL,
  `booking_id` bigint NOT NULL,
  `concession_id` bigint NOT NULL,
  `id` bigint NOT NULL AUTO_INCREMENT,
  PRIMARY KEY (`id`),
  KEY `FK9kpd7omhpfbvdm8v35o921yhi` (`booking_id`),
  KEY `FKr0oy69sfhnvi1u7hnn4ugsrh0` (`concession_id`),
  CONSTRAINT `FK9kpd7omhpfbvdm8v35o921yhi` FOREIGN KEY (`booking_id`) REFERENCES `bookings` (`id`),
  CONSTRAINT `FKr0oy69sfhnvi1u7hnn4ugsrh0` FOREIGN KEY (`concession_id`) REFERENCES `concessions` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `booking_details` (
  `ticket_price` decimal(10,0) NOT NULL,
  `booking_id` bigint NOT NULL,
  `created_at` datetime(6) DEFAULT NULL,
  `id` bigint NOT NULL AUTO_INCREMENT,
  `showtime_seat_id` bigint NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_booking_detail_seat` (`booking_id`,`showtime_seat_id`),
  KEY `FKkbcan6ybv86uappnh0qtdmvas` (`booking_id`),
  KEY `FKabxhskom100b7tpkr8msxpb1y` (`showtime_seat_id`),
  CONSTRAINT `FKabxhskom100b7tpkr8msxpb1y` FOREIGN KEY (`showtime_seat_id`) REFERENCES `showtime_seats` (`id`),
  CONSTRAINT `FKkbcan6ybv86uappnh0qtdmvas` FOREIGN KEY (`booking_id`) REFERENCES `bookings` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `bookings` (
  `discount_amount` decimal(10,0) DEFAULT NULL,
  `final_amount` decimal(10,0) NOT NULL,
  `subtotal_food` decimal(10,0) DEFAULT NULL,
  `subtotal_ticket` decimal(10,0) NOT NULL,
  `created_at` datetime(6) DEFAULT NULL,
  `expires_at` datetime(6) NOT NULL,
  `id` bigint NOT NULL AUTO_INCREMENT,
  `showtime_id` bigint NOT NULL,
  `user_id` bigint NOT NULL,
  `booking_code` varchar(20) NOT NULL,
  `status` enum('CANCELLED','CHECKED_IN','COMPLETED','CONFIRMED','EXPIRED','PAID','PENDING','REFUNDED') DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `UKq97166k18hklq6ls46osbrftx` (`booking_code`),
  KEY `idx_booking_status` (`status`),
  KEY `idx_booking_expires` (`expires_at`),
  KEY `idx_booking_status_expires` (`status`,`expires_at`),
  KEY `idx_booking_user_created` (`user_id`,`created_at`),
  KEY `FKc7q4u7vleq90vlvy8c7lmwtyl` (`showtime_id`),
  KEY `FKeyog2oic85xg7hsu2je2lx3s6` (`user_id`),
  CONSTRAINT `FKc7q4u7vleq90vlvy8c7lmwtyl` FOREIGN KEY (`showtime_id`) REFERENCES `showtimes` (`id`),
  CONSTRAINT `FKeyog2oic85xg7hsu2je2lx3s6` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `cinemas` (
  `is_active` bit(1) DEFAULT NULL,
  `is_deleted` bit(1) NOT NULL DEFAULT b'0',
  `deleted_at` datetime(6) DEFAULT NULL,
  `latitude` decimal(10,8) DEFAULT NULL,
  `longitude` decimal(11,8) DEFAULT NULL,
  `id` bigint NOT NULL AUTO_INCREMENT,
  `phone` varchar(30) DEFAULT NULL,
  `city` varchar(100) NOT NULL,
  `name` varchar(200) NOT NULL,
  `address` varchar(400) NOT NULL,
  `parking_info` text,
  PRIMARY KEY (`id`),
  KEY `idx_cinema_city` (`city`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `cinema_branches` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `address` varchar(400) NOT NULL,
  `city` varchar(100) NOT NULL,
  `created_at` datetime(6) DEFAULT NULL,
  `district` varchar(100) DEFAULT NULL,
  `is_active` bit(1) DEFAULT NULL,
  `latitude` decimal(10,8) DEFAULT NULL,
  `longitude` decimal(11,8) DEFAULT NULL,
  `name` varchar(200) NOT NULL,
  `phone` varchar(30) DEFAULT NULL,
  `slug` varchar(220) NOT NULL,
  `cinema_id` bigint NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `UKm0bxfa9rtt6qtqoqcgve1euqq` (`slug`),
  KEY `FK331yf5aodbu10f8oem2m36baa` (`cinema_id`),
  CONSTRAINT `FK331yf5aodbu10f8oem2m36baa` FOREIGN KEY (`cinema_id`) REFERENCES `cinemas` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `halls` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `hall_type` varchar(255) DEFAULT NULL,
  `name` varchar(100) NOT NULL,
  `status` enum('ACTIVE','INACTIVE','MAINTENANCE') DEFAULT NULL,
  `total_seats` int NOT NULL,
  `branch_id` bigint NOT NULL,
  PRIMARY KEY (`id`),
  KEY `FKjvy475kkkdelgv9oencsev32x` (`branch_id`),
  CONSTRAINT `FKjvy475kkkdelgv9oencsev32x` FOREIGN KEY (`branch_id`) REFERENCES `cinema_branches` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `concessions` (
  `is_active` bit(1) DEFAULT NULL,
  `price` decimal(10,0) NOT NULL,
  `stock` int NOT NULL,
  `id` bigint NOT NULL AUTO_INCREMENT,
  `name` varchar(200) NOT NULL,
  `image_url` varchar(500) DEFAULT NULL,
  `description` text,
  `category` enum('COMBO','DRINK','POPCORN','SNACK') NOT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `directors` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `avatar_url` varchar(255) DEFAULT NULL,
  `full_name` varchar(255) NOT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `genres` (
  `id` int NOT NULL AUTO_INCREMENT,
  `name` varchar(100) NOT NULL,
  `slug` varchar(120) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `UKpe1a9woik1k97l87cieguyhh4` (`name`),
  UNIQUE KEY `UKfun8evwjl5g8ps273eipowm7f` (`slug`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `loyalty_points` (
  `current_points` int NOT NULL,
  `total_earned` int NOT NULL,
  `updated_at` datetime(6) DEFAULT NULL,
  `user_id` bigint NOT NULL,
  `tier` enum('BRONZE','GOLD','PLATINUM','SILVER') DEFAULT NULL,
  PRIMARY KEY (`user_id`),
  CONSTRAINT `FKjx52acv9c5myhf3y1vmrufayb` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `movie_actors` (
  `actor_id` bigint NOT NULL,
  `id` bigint NOT NULL AUTO_INCREMENT,
  `movie_id` bigint NOT NULL,
  `character_name` varchar(255) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `FK7svt4y6p0f9gpjy10awtubp02` (`actor_id`),
  KEY `FKs4rlt03tdf55rwso4uyrwm0oq` (`movie_id`),
  CONSTRAINT `FK7svt4y6p0f9gpjy10awtubp02` FOREIGN KEY (`actor_id`) REFERENCES `actors` (`id`),
  CONSTRAINT `FKs4rlt03tdf55rwso4uyrwm0oq` FOREIGN KEY (`movie_id`) REFERENCES `movies` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `movie_genres_mapping` (
  `genre_id` int NOT NULL,
  `movie_id` bigint NOT NULL,
  PRIMARY KEY (`genre_id`,`movie_id`),
  KEY `FKf4mht5e014x89c8x7yja3jxla` (`movie_id`),
  CONSTRAINT `FK974nu6jslryi1k1wseejrb2g8` FOREIGN KEY (`genre_id`) REFERENCES `genres` (`id`),
  CONSTRAINT `FKf4mht5e014x89c8x7yja3jxla` FOREIGN KEY (`movie_id`) REFERENCES `movies` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `movies` (
  `age_limit` int NOT NULL,
  `duration_minutes` int NOT NULL,
  `end_date` date DEFAULT NULL,
  `imdb_rating` decimal(3,1) DEFAULT NULL,
  `is_3d` bit(1) NOT NULL,
  `release_date` date DEFAULT NULL,
  `created_at` datetime(6) DEFAULT NULL,
  `director_id` bigint DEFAULT NULL,
  `id` bigint NOT NULL AUTO_INCREMENT,
  `updated_at` datetime(6) DEFAULT NULL,
  `language` varchar(50) DEFAULT NULL,
  `subtitle` varchar(50) DEFAULT NULL,
  `country` varchar(100) DEFAULT NULL,
  `original_title` varchar(300) DEFAULT NULL,
  `title` varchar(300) NOT NULL,
  `slug` varchar(350) NOT NULL,
  `banner_url` varchar(500) DEFAULT NULL,
  `poster_url` varchar(500) DEFAULT NULL,
  `trailer_url` varchar(500) DEFAULT NULL,
  `description` text,
  `type` varchar(30) DEFAULT NULL,
  `status` enum('COMING_SOON','NOW_SHOWING','ENDED') NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `UK3xo75bcan34s1o1fldt94skss` (`slug`),
  KEY `FK5ft3u8k962bmjd8rn2mr77j8d` (`director_id`),
  CONSTRAINT `FK5ft3u8k962bmjd8rn2mr77j8d` FOREIGN KEY (`director_id`) REFERENCES `directors` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `news_posts` (
  `is_published` bit(1) DEFAULT NULL,
  `view_count` int DEFAULT NULL,
  `author_id` bigint DEFAULT NULL,
  `created_at` datetime(6) DEFAULT NULL,
  `id` bigint NOT NULL AUTO_INCREMENT,
  `thumbnail_url` varchar(500) DEFAULT NULL,
  `content` longtext NOT NULL,
  `slug` varchar(255) NOT NULL,
  `summary` text,
  `title` varchar(255) NOT NULL,
  `category` enum('CELEBRITY','EVENT','GUIDE','NEWS','REVIEW') DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `UKarp8gpr2jgqj0im4u6lju45nd` (`slug`),
  KEY `FK6kn0vmxb9clmj7fkue8qmer1m` (`author_id`),
  CONSTRAINT `FK6kn0vmxb9clmj7fkue8qmer1m` FOREIGN KEY (`author_id`) REFERENCES `users` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `notifications` (
  `is_read` bit(1) DEFAULT NULL,
  `created_at` datetime(6) DEFAULT NULL,
  `id` bigint NOT NULL AUTO_INCREMENT,
  `user_id` bigint NOT NULL,
  `message` text NOT NULL,
  `metadata` json DEFAULT NULL,
  `title` varchar(255) NOT NULL,
  `type` enum('BOOKING','PROMOTION','REMINDER','SYSTEM') NOT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_notif_user_unread` (`user_id`,`is_read`),
  CONSTRAINT `FK9y21adhxn0ayjhfocscqox7bh` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `payments` (
  `amount` decimal(10,0) NOT NULL,
  `booking_id` bigint NOT NULL,
  `created_at` datetime(6) DEFAULT NULL,
  `id` bigint NOT NULL AUTO_INCREMENT,
  `paid_at` datetime(6) DEFAULT NULL,
  `transaction_code` varchar(100) DEFAULT NULL,
  `updated_at` datetime(6) DEFAULT NULL,
  `raw_response` json DEFAULT NULL,
  `provider` enum('CASH','MOMO','SEPAY','STRIPE','VNPAY','ZALOPAY') NOT NULL,
  `status` enum('FAILED','PENDING','REFUNDED','SUCCESS') DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `UK8inpv30544qjykcwa6ck7pusy` (`transaction_code`),
  KEY `idx_payment_booking` (`booking_id`),
  KEY `idx_payment_status` (`status`),
  KEY `idx_payment_status_paid_at` (`status`, `paid_at`),
  CONSTRAINT `FKc52o2b1jkxttngufqp3t7jr3h` FOREIGN KEY (`booking_id`) REFERENCES `bookings` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `permissions` (
  `id` int NOT NULL AUTO_INCREMENT,
  `name` varchar(100) NOT NULL,
  `slug` varchar(120) NOT NULL,
  `description` varchar(255) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `UKpnvtwliis6p05pn6i3ndjrqt2` (`name`),
  UNIQUE KEY `UKdv6mwikptsu70hcrjq07sqsfy` (`slug`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `point_logs` (
  `change_amount` int NOT NULL,
  `booking_id` bigint DEFAULT NULL,
  `created_at` datetime(6) DEFAULT NULL,
  `id` bigint NOT NULL AUTO_INCREMENT,
  `user_id` bigint NOT NULL,
  `reason` varchar(255) DEFAULT NULL,
  `action_type` enum('EARN','EXPIRE','REFUND','SPEND') DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `FK4prwmqum2n10bmnhi7duiqalk` (`booking_id`),
  KEY `FK15n4gica2qwsebf21gp07vw9n` (`user_id`),
  CONSTRAINT `FK15n4gica2qwsebf21gp07vw9n` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`),
  CONSTRAINT `FK4prwmqum2n10bmnhi7duiqalk` FOREIGN KEY (`booking_id`) REFERENCES `bookings` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `price_configs` (
  `id` int NOT NULL AUTO_INCREMENT,
  `surcharge_amount` decimal(10,0) DEFAULT NULL,
  `seat_type_id` bigint NOT NULL,
  `hall_type` varchar(255) NOT NULL,
  `day_type` enum('HOLIDAY','WEEKDAY','WEEKEND') NOT NULL,
  `time_slot` enum('AFTERNOON','EVENING','MORNING','NIGHT') NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_price_config_business_key` (`day_type`,`time_slot`,`seat_type_id`,`hall_type`),
  KEY `FKgv4pepejs1n19pyoqffn6le1m` (`seat_type_id`),
  CONSTRAINT `FKgv4pepejs1n19pyoqffn6le1m` FOREIGN KEY (`seat_type_id`) REFERENCES `seat_types` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `promotion_usages` (
  `booking_id` bigint NOT NULL,
  `id` bigint NOT NULL AUTO_INCREMENT,
  `promotion_id` bigint NOT NULL,
  `used_at` datetime(6) DEFAULT NULL,
  `user_id` bigint NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_promotion_usage_booking` (`booking_id`),
  KEY `FKcqkcnxdjecw60lhlrsquewf4e` (`booking_id`),
  KEY `FKoyp72sti54877xp17yac81qai` (`promotion_id`),
  KEY `FKufp8twapfql1y1tmdny6qetw` (`user_id`),
  CONSTRAINT `FKcqkcnxdjecw60lhlrsquewf4e` FOREIGN KEY (`booking_id`) REFERENCES `bookings` (`id`),
  CONSTRAINT `FKoyp72sti54877xp17yac81qai` FOREIGN KEY (`promotion_id`) REFERENCES `promotions` (`id`),
  CONSTRAINT `FKufp8twapfql1y1tmdny6qetw` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `promotions` (
  `discount_value` decimal(10,0) NOT NULL,
  `is_active` bit(1) DEFAULT NULL,
  `max_discount` decimal(10,0) DEFAULT NULL,
  `min_order_value` decimal(10,0) DEFAULT NULL,
  `usage_limit` int DEFAULT NULL,
  `used_count` int NOT NULL DEFAULT '0',
  `created_at` datetime(6) DEFAULT NULL,
  `end_time` datetime(6) NOT NULL,
  `id` bigint NOT NULL AUTO_INCREMENT,
  `start_time` datetime(6) NOT NULL,
  `version` bigint NOT NULL DEFAULT '0',
  `code` varchar(50) NOT NULL,
  `description` varchar(255) DEFAULT NULL,
  `discount_type` enum('FIXED_AMOUNT','PERCENT') NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `UKjdho73ymbyu46p2hh562dk4kk` (`code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `refresh_tokens` (
  `is_revoked` bit(1) NOT NULL,
  `created_at` datetime(6) DEFAULT NULL,
  `expiry_date` datetime(6) NOT NULL,
  `id` bigint NOT NULL AUTO_INCREMENT,
  `user_id` bigint NOT NULL,
  `ip_address` varchar(45) DEFAULT NULL,
  `device_info` varchar(255) DEFAULT NULL,
  `token` varchar(512) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `UKghpmfn23vmxfu3spu3lfg4r2d` (`token`),
  KEY `FK1lih5y2npsf8u5o3vhdb9y0os` (`user_id`),
  KEY `idx_refresh_token_expiry_revoked` (`expiry_date`, `is_revoked`),
  CONSTRAINT `FK1lih5y2npsf8u5o3vhdb9y0os` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `reviews` (
  `is_spoiler` bit(1) DEFAULT NULL,
  `rating` int NOT NULL,
  `created_at` datetime(6) DEFAULT NULL,
  `id` bigint NOT NULL AUTO_INCREMENT,
  `movie_id` bigint NOT NULL,
  `user_id` bigint NOT NULL,
  `comment` text,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_user_movie` (`user_id`,`movie_id`),
  KEY `FK87tlqya0rq8ijfjscldpvvdyq` (`movie_id`),
  CONSTRAINT `FK87tlqya0rq8ijfjscldpvvdyq` FOREIGN KEY (`movie_id`) REFERENCES `movies` (`id`),
  CONSTRAINT `FKcgy7qjc1r99dp117y9en6lxye` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `role_permissions` (
  `permission_id` int NOT NULL,
  `role_id` int NOT NULL,
  PRIMARY KEY (`permission_id`,`role_id`),
  KEY `FKn5fotdgk8d1xvo8nav9uv3muc` (`role_id`),
  CONSTRAINT `FKegdk29eiy7mdtefy5c7eirr6e` FOREIGN KEY (`permission_id`) REFERENCES `permissions` (`id`),
  CONSTRAINT `FKn5fotdgk8d1xvo8nav9uv3muc` FOREIGN KEY (`role_id`) REFERENCES `roles` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `roles` (
  `id` int NOT NULL AUTO_INCREMENT,
  `name` varchar(50) NOT NULL,
  `slug` varchar(60) NOT NULL,
  `description` varchar(255) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `UKofx66keruapi6vyqpv6f2or37` (`name`),
  UNIQUE KEY `UKsx80rwev5en94r3jv7riyoh1y` (`slug`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `rooms` (
  `capacity` int NOT NULL,
  `is_active` bit(1) DEFAULT NULL,
  `is_deleted` bit(1) NOT NULL DEFAULT b'0',
  `cinema_id` bigint NOT NULL,
  `deleted_at` datetime(6) DEFAULT NULL,
  `id` bigint NOT NULL AUTO_INCREMENT,
  `room_type` varchar(50) NOT NULL,
  `name` varchar(100) NOT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_room_cinema_id` (`cinema_id`),
  KEY `idx_room_deleted_cinema` (`is_deleted`,`cinema_id`),
  CONSTRAINT `FKjp9bjtvlojbw581bpq23cpw4j` FOREIGN KEY (`cinema_id`) REFERENCES `cinemas` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `seat_holds` (
  `created_at` datetime(6) DEFAULT NULL,
  `expired_at` datetime(6) NOT NULL,
  `id` bigint NOT NULL AUTO_INCREMENT,
  `showtime_seat_id` bigint NOT NULL,
  `user_id` bigint NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_seat_holds_showtime_seat` (`showtime_seat_id`),
  KEY `idx_seat_holds_expired` (`expired_at`),
  KEY `FKfka09raqpeax3xpmxwxf8s95` (`user_id`),
  CONSTRAINT `FKfk6v8kaqtvvmw22kgpr8t5se6` FOREIGN KEY (`showtime_seat_id`) REFERENCES `showtime_seats` (`id`),
  CONSTRAINT `FKfka09raqpeax3xpmxwxf8s95` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `seat_types` (
  `extra_price` decimal(10,0) NOT NULL,
  `id` bigint NOT NULL AUTO_INCREMENT,
  `name` varchar(100) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `UK9mr6yib3un399d0wy78jsfuba` (`name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `seats` (
  `is_active` bit(1) DEFAULT NULL,
  `is_deleted` bit(1) NOT NULL DEFAULT b'0',
  `seat_number` int NOT NULL,
  `deleted_at` datetime(6) DEFAULT NULL,
  `seat_row` varchar(5) NOT NULL,
  `id` bigint NOT NULL AUTO_INCREMENT,
  `room_id` bigint NOT NULL,
  `seat_type_id` bigint NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_room_seat` (`room_id`,`seat_row`,`seat_number`),
  KEY `idx_seat_deleted_room` (`is_deleted`,`room_id`),
  KEY `FK_seat_seat_type` (`seat_type_id`),
  CONSTRAINT `FKg993pi7ucgy616icmddq8u335` FOREIGN KEY (`room_id`) REFERENCES `rooms` (`id`),
  CONSTRAINT `FK_seat_seat_type` FOREIGN KEY (`seat_type_id`) REFERENCES `seat_types` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `showtime_seats` (
  `price` decimal(10,0) NOT NULL,
  `booked_at` datetime(6) DEFAULT NULL,
  `held_by` bigint DEFAULT NULL,
  `held_until` datetime(6) DEFAULT NULL,
  `id` bigint NOT NULL AUTO_INCREMENT,
  `seat_id` bigint NOT NULL,
  `showtime_id` bigint NOT NULL,
  `status` enum('AVAILABLE','BOOKED','HELD','MAINTENANCE') NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_showtime_seat` (`showtime_id`,`seat_id`),
  KEY `idx_showtime_seats_status` (`showtime_id`,`status`),
  KEY `idx_showtime_seats_status_held_until` (`status`,`held_until`),
  KEY `FK89iq58er7mpv0dubsii5o48na` (`seat_id`),
  CONSTRAINT `FK89iq58er7mpv0dubsii5o48na` FOREIGN KEY (`seat_id`) REFERENCES `seats` (`id`),
  CONSTRAINT `FKdcy3vgv0vf44n12fq5vouan3b` FOREIGN KEY (`showtime_id`) REFERENCES `showtimes` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `showtimes` (
  `base_price` decimal(10,0) NOT NULL,
  `created_at` datetime(6) DEFAULT NULL,
  `end_time` datetime(6) NOT NULL,
  `id` bigint NOT NULL AUTO_INCREMENT,
  `movie_id` bigint NOT NULL,
  `room_id` bigint NOT NULL,
  `start_time` datetime(6) NOT NULL,
  `status` enum('CANCELLED','ENDED','ONGOING','SCHEDULED') DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_showtime_room_start` (`room_id`,`start_time`),
  KEY `idx_showtime_time` (`start_time`),
  KEY `idx_showtime_room_time` (`room_id`,`start_time`,`end_time`),
  KEY `FKeltpyuei1d5g3n6ikpsjwwil6` (`movie_id`),
  KEY `FKrumrrbei9jppryk4teoyoetit` (`room_id`),
  CONSTRAINT `FKeltpyuei1d5g3n6ikpsjwwil6` FOREIGN KEY (`movie_id`) REFERENCES `movies` (`id`),
  CONSTRAINT `FKrumrrbei9jppryk4teoyoetit` FOREIGN KEY (`room_id`) REFERENCES `rooms` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `ticket_scans` (
  `created_at` datetime(6) DEFAULT NULL,
  `id` bigint NOT NULL AUTO_INCREMENT,
  `staff_id` bigint NOT NULL,
  `ticket_id` bigint NOT NULL,
  `gate` varchar(50) DEFAULT NULL,
  `note` varchar(255) DEFAULT NULL,
  `action` enum('MANUAL_VALIDATE','REJECT','SCAN') NOT NULL,
  PRIMARY KEY (`id`),
  KEY `FK4m1v4lwt923f175v1nl565wdt` (`staff_id`),
  KEY `FKjmhbsfae66c13650wwudmsa9v` (`ticket_id`),
  CONSTRAINT `FK4m1v4lwt923f175v1nl565wdt` FOREIGN KEY (`staff_id`) REFERENCES `users` (`id`),
  CONSTRAINT `FKjmhbsfae66c13650wwudmsa9v` FOREIGN KEY (`ticket_id`) REFERENCES `tickets` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `tickets` (
  `checked_in` bit(1) DEFAULT NULL,
  `booking_detail_id` bigint NOT NULL,
  `checked_in_at` datetime(6) DEFAULT NULL,
  `created_at` datetime(6) DEFAULT NULL,
  `id` bigint NOT NULL AUTO_INCREMENT,
  `qr_url` varchar(500) DEFAULT NULL,
  `ticket_code` varchar(50) NOT NULL,
  `qr_token` varchar(255) NOT NULL,
  `status` enum('CANCELLED','EXPIRED','USED','VALID') DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `UK9biuk6tglvofhmq691odny00l` (`booking_detail_id`),
  UNIQUE KEY `UKcvl4jbu5fln08ltem9rrmtp8w` (`ticket_code`),
  UNIQUE KEY `UKgj8r1hwa1t2lus45djfs4fxg2` (`qr_token`),
  KEY `idx_ticket_qr_url` (`qr_url`),
  CONSTRAINT `FKon7kd3a2i3pdkgg98s5ps2s38` FOREIGN KEY (`booking_detail_id`) REFERENCES `booking_details` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `user_roles` (
  `role_id` int NOT NULL,
  `user_id` bigint NOT NULL,
  PRIMARY KEY (`role_id`,`user_id`),
  KEY `FKhfh9dx7w3ubf1co1vdev94g3f` (`user_id`),
  CONSTRAINT `FKh8ciramu9cc9q3qcqiv4ue8a6` FOREIGN KEY (`role_id`) REFERENCES `roles` (`id`),
  CONSTRAINT `FKhfh9dx7w3ubf1co1vdev94g3f` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `user_promotions` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `user_id` bigint NOT NULL,
  `promo_code` varchar(50) NOT NULL,
  `saved_at` datetime(6) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_user_promotions_user` (`user_id`),
  UNIQUE KEY `uq_user_promo_code` (`user_id`, `promo_code`),
  CONSTRAINT `fk_user_promotions_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS `users` (
  `date_of_birth` date DEFAULT NULL,
  `is_active` bit(1) NOT NULL,
  `created_at` datetime(6) DEFAULT NULL,
  `email_verified_at` datetime(6) DEFAULT NULL,
  `id` bigint NOT NULL AUTO_INCREMENT,
  `last_login_at` datetime(6) DEFAULT NULL,
  `updated_at` datetime(6) DEFAULT NULL,
  `phone` varchar(20) DEFAULT NULL,
  `full_name` varchar(150) NOT NULL,
  `avatar_url` varchar(500) DEFAULT NULL,
  `email` varchar(255) NOT NULL,
  `gender` varchar(255) DEFAULT NULL,
  `password_hash` varchar(255) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `UK6dotkott2kjsp8vw4d0m25fb7` (`email`),
  UNIQUE KEY `UKdu5v5sr43g5bfnji4vb8hg5s3` (`phone`),
  KEY `idx_user_search` (`email`,`phone`,`full_name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

SET FOREIGN_KEY_CHECKS = @OLD_FOREIGN_KEY_CHECKS;
