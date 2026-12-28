-- ShedLock table: lưu trạng thái distributed lock cho @Scheduled jobs
CREATE TABLE IF NOT EXISTS `shedlock` (
    `name`       varchar(64)  NOT NULL,
    `lock_until` timestamp(3) NOT NULL,
    `locked_at`  timestamp(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    `locked_by`  varchar(255) NOT NULL,
    PRIMARY KEY (`name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
