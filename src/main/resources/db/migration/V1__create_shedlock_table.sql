-- ShedLock table: lưu trạng thái distributed lock cho @Scheduled jobs
-- Chạy một lần khi khởi tạo DB (hoặc thêm vào db_insert.sql nếu SQL_INIT_MODE=always)
CREATE TABLE IF NOT EXISTS shedlock (
    name       VARCHAR(64)  NOT NULL,
    lock_until TIMESTAMP(3) NOT NULL,
    locked_at  TIMESTAMP(3) NOT NULL,
    locked_by  VARCHAR(255) NOT NULL,
    PRIMARY KEY (name)
);
