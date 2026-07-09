-- ============================================================
-- DATABASE: CINEMA_BOOKING_ENTERPRISE
-- ============================================================

drop DATABASE cinema_booking_enterprise;
CREATE DATABASE IF NOT EXISTS cinema_booking_enterprise
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_unicode_ci;

USE cinema_booking_enterprise;

-- ============================================================
-- 1. HỆ THỐNG TÀI KHOẢN & PHÂN QUYỀN (RBAC)
-- ============================================================

CREATE TABLE roles (
    id          INT PRIMARY KEY AUTO_INCREMENT,
    name        VARCHAR(50)  UNIQUE NOT NULL,
    slug        VARCHAR(60)  UNIQUE NOT NULL,   -- [THÊM MỚI]
    description VARCHAR(255)
);

-- [THÊM MỚI] Bảng quyền hạn
CREATE TABLE permissions (
    id          INT PRIMARY KEY AUTO_INCREMENT,
    name        VARCHAR(100) UNIQUE NOT NULL,   -- e.g. "booking.view", "movie.create"
    slug        VARCHAR(120) UNIQUE NOT NULL,
    description VARCHAR(255)
);

-- [THÊM MỚI] Quan hệ nhiều-nhiều giữa roles và permissions
CREATE TABLE role_permissions (
    role_id       INT NOT NULL,
    permission_id INT NOT NULL,
    PRIMARY KEY (role_id, permission_id),
    FOREIGN KEY (role_id)       REFERENCES roles(id)       ON DELETE CASCADE,
    FOREIGN KEY (permission_id) REFERENCES permissions(id) ON DELETE CASCADE
);

CREATE TABLE users (
    id                INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    email             VARCHAR(255) NOT NULL UNIQUE,
    phone             VARCHAR(20)  UNIQUE,
    password_hash     VARCHAR(255) NOT NULL,
    full_name         VARCHAR(150) NOT NULL,
    avatar_url        VARCHAR(500),
    date_of_birth     DATE,
    gender            ENUM('male', 'female', 'other'),
    role_id           INT NOT NULL,
    is_active         TINYINT(1) NOT NULL DEFAULT 1,
    email_verified_at TIMESTAMP NULL,
    last_login_at     TIMESTAMP NULL,
    created_at        TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at        TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (role_id) REFERENCES roles(id),
    INDEX idx_user_search (email, phone, full_name)
);

-- Tích điểm thành viên (Loyalty Program)
CREATE TABLE loyalty_points (
    user_id        INT UNSIGNED PRIMARY KEY,
    current_points INT NOT NULL DEFAULT 0,
    total_earned   INT NOT NULL DEFAULT 0,
    tier           ENUM('SILVER', 'GOLD', 'PLATINUM') DEFAULT 'SILVER',
    updated_at     TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- Lịch sử biến động điểm
CREATE TABLE point_logs (
    id            INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id       INT UNSIGNED NOT NULL,
    booking_id    INT UNSIGNED,                                      -- liên kết đơn hàng (nullable vì có thể expire tự động)
    change_amount INT NOT NULL,
    action_type   ENUM('EARN', 'SPEND', 'REFUND', 'EXPIRE'),
    reason        VARCHAR(255),
    created_at    TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
    -- FK booking_id thêm sau khi tạo bảng bookings (xem ALTER cuối file)
);

-- Token quản lý phiên đăng nhập (JWT Refresh Token)
CREATE TABLE refresh_tokens (
    id          BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id     INT UNSIGNED NOT NULL,
    token_hash  VARCHAR(255) NOT NULL UNIQUE,
    device_info VARCHAR(255),
    ip_address  VARCHAR(45),
    expires_at  TIMESTAMP NOT NULL,
    created_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- ============================================================
-- 2. QUẢN LÝ PHIM & NỘI DUNG
-- ============================================================

-- [THÊM MỚI] Thể loại phim
CREATE TABLE genres (
    id   SMALLINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    slug VARCHAR(120) NOT NULL UNIQUE
);

CREATE TABLE movies (
    id               INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    title            VARCHAR(300) NOT NULL,
    original_title   VARCHAR(300),
    slug             VARCHAR(350) NOT NULL UNIQUE,
    description      TEXT,
    duration_minutes SMALLINT UNSIGNED NOT NULL,
    language         VARCHAR(50),
    subtitle         VARCHAR(50),
    director         VARCHAR(200),
    cast             TEXT,
    country          VARCHAR(100),
    age_rating       ENUM('P', 'C13', 'C16', 'C18') NOT NULL DEFAULT 'P',
    poster_url       VARCHAR(500),
    banner_url       VARCHAR(500),
    trailer_url      VARCHAR(500),
    release_date     DATE,
    end_date         DATE,
    status           ENUM('COMING_SOON', 'NOW_SHOWING', 'ENDED') NOT NULL DEFAULT 'COMING_SOON',
    imdb_rating      DECIMAL(3, 1),
    is_3d            TINYINT(1) NOT NULL DEFAULT 0,
    created_at       TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at       TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FULLTEXT idx_ft_movie (title, original_title)
);

-- [THÊM MỚI] Quan hệ nhiều-nhiều phim - thể loại
CREATE TABLE movie_genres (
    movie_id INT UNSIGNED     NOT NULL,
    genre_id SMALLINT UNSIGNED NOT NULL,
    PRIMARY KEY (movie_id, genre_id),
    FOREIGN KEY (movie_id) REFERENCES movies(id) ON DELETE CASCADE,
    FOREIGN KEY (genre_id) REFERENCES genres(id) ON DELETE CASCADE
);

-- Tin tức & Review chuyên gia
CREATE TABLE news_posts (
    id            INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    title         VARCHAR(255) NOT NULL,
    slug          VARCHAR(255) UNIQUE NOT NULL,
    thumbnail_url VARCHAR(500),
    summary       TEXT,
    content       LONGTEXT NOT NULL,
    category      ENUM('NEWS', 'REVIEW', 'CELEBRITY', 'GUIDE') DEFAULT 'NEWS',
    author_id     INT UNSIGNED,
    view_count    INT UNSIGNED DEFAULT 0,
    is_published  TINYINT(1) DEFAULT 1,
    created_at    TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (author_id) REFERENCES users(id) ON DELETE SET NULL,
    FULLTEXT idx_ft_news (title, summary)
);

-- ============================================================
-- 3. HỆ THỐNG RẠP: THƯƠNG HIỆU → CHI NHÁNH → PHÒNG CHIẾU
-- ============================================================

-- Thương hiệu rạp (CGV, Lotte, Galaxy, ...)
CREATE TABLE cinemas (
    id          INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    name        VARCHAR(200) NOT NULL,
    slug        VARCHAR(220) NOT NULL UNIQUE,
    logo_url    VARCHAR(500),
    description TEXT,
    is_active   TINYINT(1) DEFAULT 1,
    created_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- [THÊM MỚI] Chi nhánh rạp (CGV Vincom, CGV Landmark, ...)
CREATE TABLE cinema_branches (
    id         INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    cinema_id  INT UNSIGNED NOT NULL,
    name       VARCHAR(200) NOT NULL,
    slug       VARCHAR(220) NOT NULL UNIQUE,
    address    VARCHAR(400) NOT NULL,
    city       VARCHAR(100) NOT NULL,
    district   VARCHAR(100),
    latitude   DECIMAL(10, 8),
    longitude  DECIMAL(11, 8),
    phone      VARCHAR(30),
    is_active  TINYINT(1) DEFAULT 1,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (cinema_id) REFERENCES cinemas(id) ON DELETE CASCADE
);

-- Phòng chiếu (thuộc chi nhánh)
CREATE TABLE halls (
    id          INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    branch_id   INT UNSIGNED NOT NULL,               -- [ĐỔI] cinema_id -> branch_id
    name        VARCHAR(100) NOT NULL,
    hall_type   ENUM('2D', '3D', 'IMAX', '4DX', 'GOLD_CLASS') DEFAULT '2D',
    total_seats SMALLINT UNSIGNED NOT NULL,
    status      ENUM('ACTIVE', 'MAINTENANCE', 'INACTIVE') DEFAULT 'ACTIVE',
    FOREIGN KEY (branch_id) REFERENCES cinema_branches(id) ON DELETE CASCADE
);

-- [THÊM MỚI] Phân loại ghế
CREATE TABLE seat_types (
    id          INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    name        VARCHAR(100) NOT NULL UNIQUE,   -- NORMAL, VIP, COUPLE
    extra_price DECIMAL(10, 0) NOT NULL DEFAULT 0
);

-- Ghế vật lý (dữ liệu STATIC)
CREATE TABLE seats (
    id           INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    hall_id      INT UNSIGNED NOT NULL,
    seat_row     CHAR(2) NOT NULL,
    seat_number  TINYINT UNSIGNED NOT NULL,
    seat_code    VARCHAR(10) NOT NULL,              -- e.g. "A1", "B12"
    seat_type_id INT UNSIGNED NOT NULL,             -- [ĐỔI] enum -> FK
    is_active    TINYINT(1) DEFAULT 1,
    FOREIGN KEY (hall_id)      REFERENCES halls(id)      ON DELETE CASCADE,
    FOREIGN KEY (seat_type_id) REFERENCES seat_types(id),
    UNIQUE KEY uq_hall_seat (hall_id, seat_row, seat_number)
);

-- Bảng cấu hình giá Ma trận (Pricing Matrix)
CREATE TABLE price_configs (
    id               INT PRIMARY KEY AUTO_INCREMENT,
    day_type         ENUM('WEEKDAY', 'WEEKEND', 'HOLIDAY') NOT NULL,
    time_slot        ENUM('MORNING', 'AFTERNOON', 'EVENING', 'NIGHT') NOT NULL,
    seat_type_id     INT UNSIGNED NOT NULL,          -- [ĐỔI] enum -> FK
    hall_type        ENUM('2D', '3D', 'IMAX', '4DX') NOT NULL,
    surcharge_amount DECIMAL(10, 0) DEFAULT 0,
    UNIQUE KEY uq_price_config_business_key (day_type, time_slot, seat_type_id, hall_type),
    FOREIGN KEY (seat_type_id) REFERENCES seat_types(id)
);

-- ============================================================
-- 4. SUẤT CHIẾU
-- ============================================================

CREATE TABLE showtimes (
    id         INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    movie_id   INT UNSIGNED NOT NULL,
    hall_id    INT UNSIGNED NOT NULL,
    start_time DATETIME NOT NULL,
    end_time   DATETIME NOT NULL,
    base_price DECIMAL(10, 0) NOT NULL,
    status     ENUM('OPEN', 'CLOSED', 'CANCELLED') DEFAULT 'OPEN',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (movie_id) REFERENCES movies(id) ON DELETE CASCADE,
    FOREIGN KEY (hall_id)  REFERENCES halls(id)  ON DELETE CASCADE,
    UNIQUE KEY uq_showtime_hall_start (hall_id, start_time),
    INDEX idx_showtime_hall_time (hall_id, start_time, end_time),
    INDEX idx_showtime_time (start_time)
);

-- [THÊM MỚI] Trạng thái ghế theo từng suất chiếu (dữ liệu RUNTIME)
-- Đây là bảng quan trọng nhất cho luồng đặt vé
CREATE TABLE showtime_seats (
    id          INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    showtime_id INT UNSIGNED NOT NULL,
    seat_id     INT UNSIGNED NOT NULL,
    status      ENUM('AVAILABLE', 'HELD', 'BOOKED', 'MAINTENANCE') NOT NULL DEFAULT 'AVAILABLE',
    price       DECIMAL(10, 0) NOT NULL,            -- Giá đã tính sau Pricing Matrix
    booked_at   TIMESTAMP NULL,
    held_by     INT UNSIGNED NULL,
    held_until  DATETIME NULL,
    UNIQUE KEY uq_showtime_seat (showtime_id, seat_id),
    FOREIGN KEY (showtime_id) REFERENCES showtimes(id) ON DELETE CASCADE,
    FOREIGN KEY (seat_id)     REFERENCES seats(id),
    INDEX idx_showtime_seats_status (showtime_id, status)
);

-- [THÊM MỚI] Lock ghế tạm thời khi user đang thanh toán (TTL ~5 phút)
CREATE TABLE seat_holds (
    id               INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    showtime_seat_id INT UNSIGNED NOT NULL UNIQUE,  -- 1 ghế chỉ hold bởi 1 người tại 1 thời điểm
    user_id          INT UNSIGNED NOT NULL,
    expired_at       DATETIME NOT NULL,
    created_at       TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (showtime_seat_id) REFERENCES showtime_seats(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id)          REFERENCES users(id) ON DELETE CASCADE,
    INDEX idx_seat_holds_expired (expired_at)
);

-- ============================================================
-- 5. BẮP NƯỚC (CONCESSIONS)
-- ============================================================

CREATE TABLE concessions (
    id          INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    name        VARCHAR(200) NOT NULL,
    description TEXT,
    price       DECIMAL(10, 0) NOT NULL,
    image_url   VARCHAR(500),
    category    ENUM('COMBO', 'DRINK', 'POPCORN', 'SNACK') NOT NULL,
    is_active   TINYINT(1) DEFAULT 1
);

-- ============================================================
-- 6. BOOKINGS & PAYMENTS (tách riêng)
-- ============================================================

CREATE TABLE bookings (
    id              INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    booking_code    VARCHAR(20)  NOT NULL UNIQUE,
    user_id         INT UNSIGNED NOT NULL,
    showtime_id     INT UNSIGNED NOT NULL,
    subtotal_ticket DECIMAL(10, 0) NOT NULL,
    subtotal_food   DECIMAL(10, 0) DEFAULT 0,
    discount_amount DECIMAL(10, 0) DEFAULT 0,
    final_amount    DECIMAL(10, 0) NOT NULL,
    status          ENUM('PENDING', 'CONFIRMED', 'PAID', 'CHECKED_IN', 'COMPLETED', 'CANCELLED', 'REFUNDED', 'EXPIRED') DEFAULT 'PENDING',
    expires_at      DATETIME NOT NULL,              -- Thời gian giữ chỗ (5-10 phút)
    created_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id)     REFERENCES users(id),
    FOREIGN KEY (showtime_id) REFERENCES showtimes(id),
    INDEX idx_booking_status (status),
    INDEX idx_booking_expires (expires_at)
);

-- Chi tiết ghế trong booking
CREATE TABLE booking_details (
    id               INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    booking_id       INT UNSIGNED NOT NULL,
    showtime_seat_id INT UNSIGNED NOT NULL,
    ticket_price     DECIMAL(10, 0) NOT NULL,
    created_at       TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (booking_id)       REFERENCES bookings(id)       ON DELETE CASCADE,
    FOREIGN KEY (showtime_seat_id) REFERENCES showtime_seats(id)
);

-- [THÊM MỚI] Bảng thanh toán riêng biệt (tách khỏi bookings)
CREATE TABLE payments (
    id               INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    booking_id       INT UNSIGNED NOT NULL,
    provider         ENUM('MOMO', 'ZALOPAY', 'VNPAY', 'SEPAY', 'STRIPE', 'CASH') NOT NULL,
    transaction_code VARCHAR(100) UNIQUE,
    amount           DECIMAL(10, 0) NOT NULL,
    status           ENUM('PENDING', 'SUCCESS', 'FAILED', 'REFUNDED') DEFAULT 'PENDING',
    paid_at          TIMESTAMP NULL,
    raw_response     JSON,                          -- Lưu response gốc từ cổng thanh toán
    created_at       TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at       TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (booking_id) REFERENCES bookings(id),
    INDEX idx_payment_booking (booking_id),
    INDEX idx_payment_status (status)
);

-- Combo bắp nước trong booking
CREATE TABLE booking_concessions (
    id            INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    booking_id    INT UNSIGNED NOT NULL,
    concession_id INT UNSIGNED NOT NULL,
    quantity      TINYINT UNSIGNED NOT NULL,
    unit_price    DECIMAL(10, 0) NOT NULL,
    FOREIGN KEY (booking_id)    REFERENCES bookings(id)    ON DELETE CASCADE,
    FOREIGN KEY (concession_id) REFERENCES concessions(id)
);

-- ============================================================
-- 7. VÉ ĐIỆN TỬ & CHECK-IN
-- ============================================================

CREATE TABLE tickets (
    id                INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    booking_detail_id INT UNSIGNED NOT NULL,
    ticket_code       VARCHAR(50)  UNIQUE NOT NULL,
    qr_token          VARCHAR(255) UNIQUE NOT NULL,
    status            ENUM('VALID', 'USED', 'EXPIRED', 'CANCELLED') DEFAULT 'VALID',
    checked_in        TINYINT(1) DEFAULT 0,
    checked_in_at     TIMESTAMP NULL,
    created_at        TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (booking_detail_id) REFERENCES booking_details(id) ON DELETE CASCADE
);

-- Log scan QR của Staff
CREATE TABLE ticket_scans (
    id         INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    ticket_id  INT UNSIGNED NOT NULL,
    staff_id   INT UNSIGNED NOT NULL,
    action     ENUM('SCAN', 'MANUAL_VALIDATE', 'REJECT') NOT NULL,
    gate       VARCHAR(50),
    note       VARCHAR(255),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (ticket_id) REFERENCES tickets(id),
    FOREIGN KEY (staff_id)  REFERENCES users(id)
);

-- ============================================================
-- 8. KHUYẾN MÃI & VOUCHERS
-- ============================================================

CREATE TABLE promotions (
    id              INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    code            VARCHAR(50) UNIQUE NOT NULL,
    description     VARCHAR(255),
    discount_type   ENUM('PERCENT', 'FIXED_AMOUNT') NOT NULL,
    discount_value  DECIMAL(10, 0) NOT NULL,
    min_order_value DECIMAL(10, 0) DEFAULT 0,
    max_discount    DECIMAL(10, 0),
    usage_limit     INT UNSIGNED DEFAULT NULL,      -- NULL = không giới hạn
    used_count      INT UNSIGNED NOT NULL DEFAULT 0,
    version         BIGINT NOT NULL DEFAULT 0,
    start_time      DATETIME NOT NULL,
    end_time        DATETIME NOT NULL,
    is_active       TINYINT(1) DEFAULT 1,
    created_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Lịch sử sử dụng voucher
CREATE TABLE promotion_usages (
    id           INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    promotion_id INT UNSIGNED NOT NULL,
    user_id      INT UNSIGNED NOT NULL,
    booking_id   INT UNSIGNED NOT NULL,
    used_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uq_promotion_usage_booking (booking_id),
    FOREIGN KEY (promotion_id) REFERENCES promotions(id),
    FOREIGN KEY (user_id)      REFERENCES users(id),
    FOREIGN KEY (booking_id)   REFERENCES bookings(id)
);

-- ============================================================
-- 9. TƯƠNG TÁC NGƯỜI DÙNG
-- ============================================================

CREATE TABLE reviews (
    id         INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id    INT UNSIGNED NOT NULL,
    movie_id   INT UNSIGNED NOT NULL,
    rating     TINYINT UNSIGNED NOT NULL CHECK (rating BETWEEN 1 AND 10),
    comment    TEXT,
    is_spoiler TINYINT(1) DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uq_user_movie (user_id, movie_id),
    FOREIGN KEY (user_id)  REFERENCES users(id)   ON DELETE CASCADE,
    FOREIGN KEY (movie_id) REFERENCES movies(id)  ON DELETE CASCADE
);

CREATE TABLE notifications (
    id         INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id    INT UNSIGNED NOT NULL,
    title      VARCHAR(255) NOT NULL,
    message    TEXT NOT NULL,
    type       ENUM('BOOKING', 'PROMOTION', 'SYSTEM', 'REMINDER') NOT NULL,
    metadata   JSON,
    is_read    TINYINT(1) DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    INDEX idx_notif_user_unread (user_id, is_read)
);

-- ============================================================
-- 10. AUDIT LOG
-- ============================================================

CREATE TABLE audit_logs (
    id          BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id     INT UNSIGNED,
    action      VARCHAR(100) NOT NULL,              -- e.g. "UPDATE", "DELETE"
    entity_name VARCHAR(100) NOT NULL,              -- e.g. "bookings"
    entity_id   BIGINT UNSIGNED NOT NULL,
    old_data    JSON,
    new_data    JSON,
    ip_address  VARCHAR(45),
    created_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_audit_entity (entity_name, entity_id)
);

-- ============================================================
-- ALTER: FK bị defer do circular dependency
-- ============================================================

ALTER TABLE point_logs
    ADD CONSTRAINT fk_point_logs_booking
    FOREIGN KEY (booking_id) REFERENCES bookings(id) ON DELETE SET NULL;
