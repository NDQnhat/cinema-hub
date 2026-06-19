-- ============================================================
-- NEW INSERT SAMPLE DATA - Mỗi bảng 1-3 dòng
-- ============================================================
USE cinema_db;
SET FOREIGN_KEY_CHECKS = 0;
SET NAMES utf8mb4;

-- ============================================================
-- 1. DIRECTORS
-- ============================================================
INSERT INTO directors (id, avatar_url, full_name) VALUES
(1, NULL, 'Christopher Nolan'),
(2, NULL, 'Nguyễn Quang Dũng'),
(3, NULL, 'Pete Docter');

-- ============================================================
-- 2. GENRES
-- ============================================================
INSERT INTO genres (id, name, slug) VALUES
(1, 'Hành động', 'hanh-dong'),
(2, 'Hoạt hình', 'hoat-hinh'),
(3, 'Hài hước', 'hai-huoc');

-- ============================================================
-- 3. ACTORS
-- ============================================================
INSERT INTO actors (id, avatar_url, bio, full_name) VALUES
(1, NULL, 'Diễn viên nổi tiếng thế giới', 'Leonardo DiCaprio'),
(2, NULL, 'Diễn viên hài Việt Nam', 'Hoài Linh'),
(3, NULL, 'Diễn viên lồng tiếng', 'Amy Poehler');

-- ============================================================
-- 4. SEAT_TYPES
-- ============================================================
INSERT INTO seat_types (id, extra_price, name) VALUES
(1, 0, 'Standard'),
(2, 30000, 'VIP'),
(3, 50000, 'Sweetbox');

-- ============================================================
-- 5. PERMISSIONS
-- ============================================================
INSERT INTO permissions (id, name, slug, description) VALUES
(1, 'booking.view', 'booking-view', 'Xem đặt vé'),
(2, 'booking.create', 'booking-create', 'Tạo đặt vé'),
(3, 'movie.manage', 'movie-manage', 'Quản lý phim');

-- ============================================================
-- 6. ROLES
-- ============================================================
INSERT INTO roles (id, name, slug, description) VALUES
(1, 'Admin', 'ROLE_ADMIN', 'Quản trị viên'),
(2, 'Staff', 'ROLE_STAFF', 'Nhân viên'),
(3, 'Customer', 'ROLE_USER', 'Khách hàng');

-- ============================================================
-- 7. USERS
-- Mật khẩu: 12345678 (BCrypt hash)
-- ============================================================
INSERT INTO users (id, date_of_birth, is_active, created_at, email_verified_at, last_login_at, updated_at, phone, full_name, avatar_url, email, gender, password_hash) VALUES
(1, '1990-01-01', b'1', NOW(), NOW(), NOW(), NULL, '0901000001', 'Admin System', NULL, 'admin@cineplex.vn', 'MALE', '$2a$10$.xOyMJMtwUE83V7MrlJpr.vLGqfPAJ06FTLeOvWk54HgbWeBj5Vti'),
(2, '1995-05-15', b'1', NOW(), NULL, NULL, NULL, '0901000002', 'Nguyễn Văn A', NULL, 'staff@cineplex.vn', 'MALE', '$2a$10$.xOyMJMtwUE83V7MrlJpr.vLGqfPAJ06FTLeOvWk54HgbWeBj5Vti'),
(3, '2000-08-20', b'1', NOW(), NULL, NULL, NULL, '0901000003', 'Trần Thị B', NULL, 'customer@gmail.com', 'FEMALE', '$2a$10$.xOyMJMtwUE83V7MrlJpr.vLGqfPAJ06FTLeOvWk54HgbWeBj5Vti');

-- ============================================================
-- 8. USER_ROLES
-- ============================================================
INSERT INTO user_roles (role_id, user_id) VALUES
(1, 1),
(2, 2),
(3, 3);

-- ============================================================
-- 9. ROLE_PERMISSIONS
-- ============================================================
INSERT INTO role_permissions (role_id, permission_id) VALUES
(1, 1), (1, 2), (1, 3),
(2, 1), (2, 2),
(3, 1);

-- ============================================================
-- 10. REFRESH_TOKENS
-- ============================================================
INSERT INTO refresh_tokens (id, is_revoked, created_at, expiry_date, user_id, ip_address, device_info, token) VALUES
(1, b'0', NOW(), DATE_ADD(NOW(), INTERVAL 30 DAY), 1, '192.168.1.1', 'Chrome/Windows', 'rt_admin_abc123'),
(2, b'0', NOW(), DATE_ADD(NOW(), INTERVAL 30 DAY), 2, '192.168.1.2', 'Safari/MacOS', 'rt_staff_def456');

-- ============================================================
-- 11. LOYALTY_POINTS
-- ============================================================
INSERT INTO loyalty_points (user_id, current_points, total_earned, updated_at, tier) VALUES
(3, 1200, 2500, NOW(), 'SILVER');

-- ============================================================
-- 12. CINEMAS
-- ============================================================
INSERT INTO cinemas (id, is_active, latitude, longitude, phone, city, name, address, parking_info) VALUES
(1, b'1', 21.02851100, 105.80481700, '02438267888', 'Hà Nội', 'CGV Vincom Center Bà Triệu', '191 Bà Triệu, Hai Bà Trưng', 'Tầng hầm B2 - 200 chỗ'),
(2, b'1', 10.76262200, 106.66017200, '02838257979', 'Hồ Chí Minh', 'Lotte Cinema Nowzone', '27 Lê Thánh Tôn, Quận 1', 'Tòa nhà Nowzone - có bãi xe');

-- ============================================================
-- 13. ROOMS
-- ============================================================
INSERT INTO rooms (id, capacity, is_active, is_deleted, cinema_id, deleted_at, room_type, name) VALUES
(1, 120, b'1', b'0', 1, NULL, '2D', 'Phòng chiếu 1'),
(2, 80, b'1', b'0', 1, NULL, '3D', 'Phòng chiếu 2'),
(3, 150, b'1', b'0', 2, NULL, 'IMAX', 'Phòng chiếu VIP');

-- ============================================================
-- 14. SEATS (mỗi phòng 3 ghế mẫu)
-- ============================================================
INSERT INTO seats (id, is_active, is_deleted, seat_number, deleted_at, seat_row, room_id, seat_type_id) VALUES
(1, b'1', b'0', 1, NULL, 'A', 1, 1),
(2, b'1', b'0', 2, NULL, 'A', 1, 2),
(3, b'1', b'0', 3, NULL, 'B', 1, 1),
(4, b'1', b'0', 1, NULL, 'A', 2, 1),
(5, b'1', b'0', 2, NULL, 'A', 2, 3),
(6, b'1', b'0', 1, NULL, 'A', 3, 2);

-- ============================================================
-- 15. CONCESSIONS
-- ============================================================
INSERT INTO concessions (id, is_active, price, stock, name, image_url, description, category) VALUES
(1, b'1', 55000, 200, 'Bắp rang lớn', NULL, 'Bắp rang bơ size L', 'POPCORN'),
(2, b'1', 35000, 300, 'Coca Cola', NULL, 'Nước ngọt Coca Cola 500ml', 'DRINK'),
(3, b'1', 89000, 150, 'Combo 1 bắp + 1 nước', NULL, 'Bắp L + nước 500ml', 'COMBO');

-- ============================================================
-- 16. PROMOTIONS
-- ============================================================
INSERT INTO promotions (id, discount_value, is_active, max_discount, min_order_value, usage_limit, used_count, created_at, end_time, start_time, version, code, description, discount_type) VALUES
(1, 20, b'1', 50000, 200000, 100, 0, NOW(), DATE_ADD(NOW(), INTERVAL 30 DAY), NOW(), NULL, 'WELCOME20', 'Giảm 20% cho đơn hàng đầu tiên', 'PERCENT'),
(2, 50000, b'1', NULL, 300000, 50, 0, NOW(), DATE_ADD(NOW(), INTERVAL 15 DAY), NOW(), NULL, 'FRIEND50', 'Giảm 50k cho đơn từ 300k', 'FIXED_AMOUNT');

-- ============================================================
-- 17. MOVIES
-- ============================================================
INSERT INTO movies (id, age_limit, duration_minutes, end_date, imdb_rating, is_3d, release_date, created_at, director_id, updated_at, language, subtitle, country, original_title, title, slug, banner_url, poster_url, trailer_url, description, type, status) VALUES
(1, 13, 148, '2026-07-20', 8.8, b'0', '2026-05-01', NOW(), 1, NULL, 'Tiếng Anh', 'Tiếng Việt', 'Mỹ', 'Inception', 'Inception: Giấc mơ lồng ghép', 'inception-giac-mo-long-ghep', NULL, NULL, NULL, 'Một tên trộm đánh cắp bí mật từ tiềm thức con người.', 'Phim lẻ', 'NOW_SHOWING'),
(2, 16, 110, '2026-07-15', 7.5, b'0', '2026-05-10', NOW(), 2, NULL, 'Tiếng Việt', 'Không', 'Việt Nam', 'Đất rừng phương Nam', 'Đất rừng phương Nam', 'dat-rung-phuong-nam', NULL, NULL, NULL, 'Hành trình của bé An về miền Tây Nam Bộ.', 'Phim lẻ', 'NOW_SHOWING'),
(3, 0, 96, '2026-08-30', 8.2, b'1', '2026-06-14', NOW(), 3, NULL, 'Tiếng Anh', 'Tiếng Việt', 'Mỹ', 'Inside Out 2', 'Inside Out 2', 'inside-out-2', NULL, NULL, NULL, 'Phần tiếp theo của bộ phim hoạt hình nổi tiếng.', 'Phim lẻ', 'COMING_SOON');

-- ============================================================
-- 18. MOVIE_GENRES_MAPPING
-- ============================================================
INSERT INTO movie_genres_mapping (genre_id, movie_id) VALUES
(1, 1),
(3, 2),
(2, 3);

-- ============================================================
-- 19. MOVIE_ACTORS
-- ============================================================
INSERT INTO movie_actors (id, actor_id, movie_id, character_name) VALUES
(1, 1, 1, 'Dom Cobb'),
(2, 2, 2, 'Ông Ba'),
(3, 3, 3, 'Joy (Lồng tiếng)');

-- ============================================================
-- 20. REVIEWS
-- ============================================================
INSERT INTO reviews (id, is_spoiler, rating, created_at, movie_id, user_id, comment) VALUES
(1, b'0', 9, NOW(), 1, 3, 'Phim quá hay, kịch bản xuất sắc!'),
(2, b'0', 8, NOW(), 2, 3, 'Phim mang đậm văn hóa Việt Nam.');

-- ============================================================
-- 21. NEWS_POSTS
-- ============================================================
INSERT INTO news_posts (id, is_published, view_count, author_id, created_at, thumbnail_url, content, slug, summary, title, category) VALUES
(1, b'1', 1520, 1, NOW(), NULL, 'Nội dung bài viết về phim Inception...', 'inception-tro-lai-man-anh', 'Inception trở lại màn ảnh rộng', 'Inception trở lại rạp chiếu sau 16 năm', 'NEWS'),
(2, b'1', 850, 1, NOW(), NULL, 'Hướng dẫn đặt vé online...', 'huong-dan-dat-ve-online', 'Các bước đặt vé nhanh chóng', 'Hướng dẫn đặt vé online', 'GUIDE');

-- ============================================================
-- 22. SHOWTIMES
-- ============================================================
INSERT INTO showtimes (id, base_price, created_at, end_time, movie_id, room_id, start_time, status) VALUES
(1, 90000, NOW(), '2026-06-19 14:30:00', 1, 1, '2026-06-19 12:00:00', 'ONGOING'),
(2, 120000, NOW(), '2026-06-19 16:30:00', 1, 2, '2026-06-19 14:00:00', 'SCHEDULED'),
(3, 100000, NOW(), '2026-06-19 21:00:00', 2, 1, '2026-06-19 18:30:00', 'SCHEDULED');

-- ============================================================
-- 23. SHOWTIME_SEATS
-- ============================================================
INSERT INTO showtime_seats (id, price, booked_at, held_by, held_until, seat_id, showtime_id, status) VALUES
(1, 90000, NULL, NULL, NULL, 1, 1, 'AVAILABLE'),
(2, 120000, NULL, NULL, NULL, 2, 1, 'AVAILABLE'),
(3, 90000, NULL, NULL, NULL, 3, 1, 'AVAILABLE'),
(4, 90000, NULL, NULL, NULL, 1, 2, 'AVAILABLE'),
(5, 150000, NULL, NULL, NULL, 2, 2, 'AVAILABLE'),
(6, 150000, NULL, NULL, NULL, 1, 3, 'AVAILABLE');

-- ============================================================
-- 24. SEAT_HOLDS
-- ============================================================
INSERT INTO seat_holds (id, created_at, expired_at, showtime_seat_id, user_id) VALUES
(1, NOW(), DATE_ADD(NOW(), INTERVAL 10 MINUTE), 1, 3);

-- ============================================================
-- 25. PRICE_CONFIGS
-- ============================================================
INSERT INTO price_configs (id, surcharge_amount, seat_type_id, hall_type, day_type, time_slot) VALUES
(1, 0, 1, '2D', 'WEEKDAY', 'MORNING'),
(2, 10000, 2, '2D', 'WEEKEND', 'EVENING'),
(3, 20000, 3, '3D', 'HOLIDAY', 'NIGHT');

-- ============================================================
-- 26. BOOKINGS
-- ============================================================
INSERT INTO bookings (id, discount_amount, final_amount, subtotal_food, subtotal_ticket, created_at, expires_at, showtime_id, user_id, booking_code, status) VALUES
(1, 0, 180000, NULL, 180000, NOW(), DATE_ADD(NOW(), INTERVAL 15 MINUTE), 1, 3, 'BK001', 'PAID'),
(2, 10000, 260000, 55000, 240000, NOW(), DATE_ADD(NOW(), INTERVAL 15 MINUTE), 2, 3, 'BK002', 'PENDING');

-- ============================================================
-- 27. BOOKING_DETAILS
-- ============================================================
INSERT INTO booking_details (id, ticket_price, booking_id, created_at, showtime_seat_id) VALUES
(1, 90000, 1, NOW(), 2),
(2, 90000, 1, NOW(), 3),
(3, 120000, 2, NOW(), 4);

-- ============================================================
-- 28. BOOKING_CONCESSIONS
-- ============================================================
INSERT INTO booking_concessions (id, quantity, unit_price, booking_id, concession_id) VALUES
(1, 1, 55000, 2, 1);

-- ============================================================
-- 29. TICKETS
-- ============================================================
INSERT INTO tickets (id, checked_in, booking_detail_id, checked_in_at, created_at, ticket_code, qr_token, status) VALUES
(1, b'1', 1, NOW(), NOW(), 'TICKET001', 'qr_token_abc123', 'USED'),
(2, b'0', 2, NULL, NOW(), 'TICKET002', 'qr_token_def456', 'VALID'),
(3, b'0', 3, NULL, NOW(), 'TICKET003', 'qr_token_ghi789', 'VALID');

-- ============================================================
-- 30. PAYMENTS
-- ============================================================
INSERT INTO payments (id, amount, booking_id, created_at, paid_at, transaction_code, updated_at, raw_response, provider, status) VALUES
(1, 180000, 1, NOW(), NOW(), 'VNPAY_001', NULL, NULL, 'VNPAY', 'SUCCESS'),
(2, 315000, 2, NOW(), NULL, NULL, NULL, NULL, 'MOMO', 'PENDING');

-- ============================================================
-- 31. PROMOTION_USAGES
-- ============================================================
INSERT INTO promotion_usages (id, booking_id, promotion_id, used_at, user_id) VALUES
(1, 2, 1, NOW(), 3);

-- ============================================================
-- 32. POINT_LOGS
-- ============================================================
INSERT INTO point_logs (id, change_amount, booking_id, created_at, user_id, reason, action_type) VALUES
(1, 180, 1, NOW(), 3, 'Tích điểm từ đơn hàng BK001', 'EARN'),
(2, -500, NULL, NOW(), 3, 'Đổi ưu đãi', 'SPEND');

-- ============================================================
-- 33. TICKET_SCANS
-- ============================================================
INSERT INTO ticket_scans (id, created_at, staff_id, ticket_id, gate, note, action) VALUES
(1, NOW(), 2, 1, 'Cổng A', 'Quét vé thành công', 'SCAN');

-- ============================================================
-- 34. NOTIFICATIONS
-- ============================================================
INSERT INTO notifications (id, is_read, created_at, user_id, message, metadata, title, type) VALUES
(1, b'0', NOW(), 3, 'Vé BK001 đã được thanh toán thành công.', NULL, 'Đặt vé thành công', 'BOOKING'),
(2, b'0', NOW(), 3, 'Giảm 20% cho đơn hàng đầu tiên!', NULL, 'Khuyến mãi đặc biệt', 'PROMOTION');

-- ============================================================
-- 35. AUDIT_LOGS
-- ============================================================
INSERT INTO audit_logs (id, created_at, entity_id, user_id, ip_address, action, entity_name, new_data, old_data) VALUES
(1, NOW(), 1, 1, '192.168.1.1', 'CREATE', 'Booking', '{"status": "PAID"}', NULL),
(2, NOW(), 1, 3, '192.168.1.3', 'LOGIN', 'User', NULL, NULL);

SET FOREIGN_KEY_CHECKS = 1;
