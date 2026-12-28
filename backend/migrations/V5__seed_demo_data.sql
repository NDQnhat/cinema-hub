-- V5__seed_demo_data.sql
-- Idempotent seed data for cinebooking_db (Go backend).
-- Accounts (all using the configured BCrypt password hash):
--   - admin@cinema.local (ROLE_ADMIN)
--   - staff@cinema.local (ROLE_STAFF)
--   - user@cinema.local  (ROLE_USER)

-- 1. Roles
INSERT IGNORE INTO roles (id, name, slug, description) VALUES
  (1, 'Admin',    'ROLE_ADMIN', 'Quản trị viên hệ thống'),
  (2, 'Staff',    'ROLE_STAFF', 'Nhân viên rạp chiếu phim'),
  (3, 'Customer', 'ROLE_USER',  'Khách hàng thành viên');

-- 2. Users (password_hash supplied by user)
INSERT IGNORE INTO users (
  id, email, phone, password_hash, full_name, avatar_url, date_of_birth, gender,
  is_active, auth_provider, provider_id, email_verified_at, created_at, updated_at
) VALUES
  (1, 'admin@cinema.local', '0901000001', '$2a$10$cE2iCSOH0u8WPnpfJe85fex/l.luw.3cqRo0Fwx8OiyRnGOPyDc5a', 'Quản trị viên Cinema Hub', NULL, '1992-01-01', 'male',   b'1', 'LOCAL', NULL, NOW(6), NOW(6), NOW(6)),
  (2, 'staff@cinema.local', '0901000002', '$2a$10$cE2iCSOH0u8WPnpfJe85fex/l.luw.3cqRo0Fwx8OiyRnGOPyDc5a', 'Nhân viên Quầy vé',       NULL, '1998-05-15', 'female', b'1', 'LOCAL', NULL, NOW(6), NOW(6), NOW(6)),
  (3, 'user@cinema.local',  '0901000003', '$2a$10$cE2iCSOH0u8WPnpfJe85fex/l.luw.3cqRo0Fwx8OiyRnGOPyDc5a', 'Nguyễn Văn An',           NULL, '2001-09-20', 'male',   b'1', 'LOCAL', NULL, NOW(6), NOW(6), NOW(6));

INSERT IGNORE INTO user_roles (user_id, role_id) VALUES
  (1, 1),
  (2, 2),
  (3, 3);

INSERT IGNORE INTO loyalty_points (user_id, current_points, total_earned, total_spend, total_tickets, tier, updated_at) VALUES
  (3, 250, 250, 500000, 4, 'BRONZE', NOW(6));

-- 3. Genres
INSERT IGNORE INTO genres (id, name, slug) VALUES
  (1, 'Hành động',          'hanh-dong'),
  (2, 'Khoa học viễn tưởng','khoa-hoc-vien-tuong'),
  (3, 'Hoạt hình',          'hoat-hinh'),
  (4, 'Kinh dị',            'kinh-di'),
  (5, 'Tâm lý',             'tam-ly'),
  (6, 'Hài hước',           'hai-huoc');

-- 4. Directors
INSERT IGNORE INTO directors (id, full_name, avatar_url) VALUES
  (1, 'Christopher Nolan', NULL),
  (2, 'Denis Villeneuve',  NULL),
  (3, 'Makoto Shinkai',    NULL),
  (4, 'Nguyễn Quang Dũng', NULL);

-- 5. Actors
INSERT IGNORE INTO actors (id, full_name, avatar_url, bio) VALUES
  (1, 'Leonardo DiCaprio',  NULL, 'Diễn viên từng đoạt giải Oscar với nhiều tác phẩm kinh điển.'),
  (2, 'Timothée Chalamet',  NULL, 'Nam diễn viên trẻ nổi bật trong dòng phim khoa học viễn tưởng và tâm lý.'),
  (3, 'Cillian Murphy',     NULL, 'Ngôi sao của Oppenheimer và Inception.'),
  (4, 'Zendaya',            NULL, 'Diễn viên kiêm ca sĩ nổi tiếng người Mỹ.'),
  (5, 'Tuấn Trần',          NULL, 'Diễn viên điện ảnh Việt Nam.'),
  (6, 'Kaity Nguyễn',       NULL, 'Diễn viên trẻ tài năng của điện ảnh Việt Nam.');

-- 6. Movies (4 NOW_SHOWING, 2 COMING_SOON)
INSERT IGNORE INTO movies (
  id, title, original_title, slug, description, duration_minutes, release_date, end_date,
  age_limit, imdb_rating, is_3d, language, subtitle, country, type, status,
  poster_url, banner_url, trailer_url, director_id, created_at, updated_at
) VALUES
  (1, 'Kẻ Đánh Cắp Giấc Mơ', 'Inception', 'ke-danh-cap-giac-mo',
      'Dom Cobb là một kẻ trộm tài ba chuyên xâm nhập vào giấc mơ để đánh cắp bí mật sâu kín nhất.',
      148, DATE_SUB(CURDATE(), INTERVAL 14 DAY), DATE_ADD(CURDATE(), INTERVAL 45 DAY),
      13, 8.8, b'0', 'Tiếng Anh', 'Phụ đề Việt', 'Mỹ', 'SCI_FI', 'NOW_SHOWING',
      'https://m.media-amazon.com/images/M/MV5BMjAxMzY3NjcxNF5BMl5BanBnXkFtZTcwNTI5OTM0Mw@@._V1_.jpg',
      'https://images.squarespace-cdn.com/content/v1/5c2e399589df0b33b006a8f7/1592329320641-X5A7HQLHTY3F3V5W28GZ/inception.jpg',
      'https://www.youtube.com/watch?v=YoHD9XEInc0', 1, NOW(6), NOW(6)),
  (2, 'Hành Tinh Cát: Phần 2', 'Dune: Part Two', 'hanh-tinh-cat-phan-2',
      'Paul Atreides hợp tác cùng Chani và người Fremen trên hành trình báo thù những kẻ hủy hoại gia tộc.',
      166, DATE_SUB(CURDATE(), INTERVAL 7 DAY), DATE_ADD(CURDATE(), INTERVAL 50 DAY),
      16, 8.6, b'1', 'Tiếng Anh', 'Phụ đề Việt', 'Mỹ', 'SCI_FI', 'NOW_SHOWING',
      'https://m.media-amazon.com/images/M/MV5BN2QyZGU4ZDctOWMzMy00NTc5LThlOGQtODhmNDI1NmY5YzAwXkEyXkFqcGc@._V1_.jpg',
      NULL,
      'https://www.youtube.com/watch?v=Way9Dexny3w', 2, NOW(6), NOW(6)),
  (3, 'Khóa Chặt Cửa Nào Suzume', 'Suzume', 'khoa-chat-cua-nao-suzume',
      'Hành trình phiêu lưu kỳ ảo của cô gái trẻ Suzume đi khắp Nhật Bản để đóng lại những cánh cửa bí ẩn.',
      122, DATE_SUB(CURDATE(), INTERVAL 5 DAY), DATE_ADD(CURDATE(), INTERVAL 35 DAY),
      13, 7.6, b'0', 'Tiếng Nhật', 'Phụ đề Việt', 'Nhật Bản', 'ANIMATION', 'NOW_SHOWING',
      'https://m.media-amazon.com/images/M/MV5BNGVkNDc3NjUtNTY5ZS00ZmE0LWE3YzctMDk2OTRlNTdiZWQwXkEyXkFqcGc@._V1_.jpg',
      NULL,
      'https://www.youtube.com/watch?v=F7nQ0VUAOXg', 3, NOW(6), NOW(6)),
  (4, 'Đất Rừng Phương Nam', 'Southern Forest Land', 'dat-rung-phuong-nam',
      'Chuyến phiêu lưu đầy xúc động của cậu bé An đi tìm cha giữa miền Tây sông nước hào sảng.',
      110, DATE_SUB(CURDATE(), INTERVAL 3 DAY), DATE_ADD(CURDATE(), INTERVAL 40 DAY),
      13, 7.2, b'0', 'Tiếng Việt', 'Phụ đề Anh', 'Việt Nam', 'DRAMA', 'NOW_SHOWING',
      'https://image.tmdb.org/t/p/w500/8tZYtuWezp8JbcsvHYO0O46tFbo.jpg',
      NULL,
      'https://www.youtube.com/watch?v=dQw4w9WgXcQ', 4, NOW(6), NOW(6)),
  (5, 'Hố Đen Tử Thần', 'Interstellar', 'ho-den-tu-than',
      'Nhóm nhà du hành vượt qua lỗ sâu không gian để tìm kiếm hành tinh mới cho nhân loại.',
      169, DATE_ADD(CURDATE(), INTERVAL 10 DAY), DATE_ADD(CURDATE(), INTERVAL 70 DAY),
      13, 8.7, b'0', 'Tiếng Anh', 'Phụ đề Việt', 'Mỹ', 'SCI_FI', 'COMING_SOON',
      'https://m.media-amazon.com/images/M/MV5BZjdkOTU3MDktN2IxOS00OGEyLWFmMjktY2FiMmZkNWIyODZiXkEyXkFqcGdeQXVyMTMxODk2OTU@._V1_.jpg',
      NULL,
      'https://www.youtube.com/watch?v=zSWdZVtXT7E', 1, NOW(6), NOW(6)),
  (6, 'Người Kiến Tạo Bom Nguyên Tử', 'Oppenheimer', 'oppenheimer',
      'Câu chuyện về nhà vật lý J. Robert Oppenheimer và vai trò của ông trong dự án Manhattan.',
      180, DATE_ADD(CURDATE(), INTERVAL 20 DAY), DATE_ADD(CURDATE(), INTERVAL 80 DAY),
      18, 8.3, b'0', 'Tiếng Anh', 'Phụ đề Việt', 'Mỹ', 'DRAMA', 'COMING_SOON',
      'https://m.media-amazon.com/images/M/MV5BMDBmYTZjNjUtN2M1MS00MTQ2LTk2ODgtNzc2M2QyZGE5NTVjXkEyXkFqcGdeQXVyNzAwMjU2MTY@._V1_.jpg',
      NULL,
      'https://www.youtube.com/watch?v=uYPbbksJxIg', 1, NOW(6), NOW(6));

INSERT IGNORE INTO movie_genres_mapping (movie_id, genre_id) VALUES
  (1, 1), (1, 2),
  (2, 1), (2, 2),
  (3, 3), (3, 5),
  (4, 5), (4, 1),
  (5, 2), (5, 5),
  (6, 5);

INSERT IGNORE INTO movie_actors (id, movie_id, actor_id, character_name) VALUES
  (1, 1, 1, 'Dom Cobb'),
  (2, 1, 3, 'Robert Fischer'),
  (3, 2, 2, 'Paul Atreides'),
  (4, 2, 4, 'Chani'),
  (5, 4, 5, 'Út Lục Lâm'),
  (6, 6, 3, 'J. Robert Oppenheimer');

-- 7. Seat Types
INSERT IGNORE INTO seat_types (id, name, extra_price) VALUES
  (1, 'Standard', 0),
  (2, 'VIP',      30000),
  (3, 'Couple',   60000);

-- 8. Cinemas & Rooms
INSERT IGNORE INTO cinemas (id, name, city, address, phone, latitude, longitude, parking_info, is_active, is_deleted) VALUES
  (1, 'Cinema Hub Vincom Bà Triệu', 'Hà Nội',  '191 Bà Triệu, Hai Bà Trưng, Hà Nội', '02438267888', 21.01170000, 105.84920000, 'Hầm gửi xe B2, miễn phí 2 giờ với vé xem phim', b'1', b'0'),
  (2, 'Cinema Hub Landmark 81',     'TP.HCM',  '720A Điện Biên Phủ, Bình Thạnh, TP.HCM', '02838889999', 10.79490000, 106.72180000, 'Bãi xe hầm B1 & B2 tòa nhà Landmark 81', b'1', b'0');

INSERT IGNORE INTO rooms (id, cinema_id, name, room_type, capacity, is_active, is_deleted) VALUES
  (1, 1, 'Phòng chiếu 1', '2D',   16, b'1', b'0'),
  (2, 1, 'Phòng chiếu 2', 'IMAX', 16, b'1', b'0'),
  (3, 2, 'Phòng chiếu 1', '2D',   16, b'1', b'0'),
  (4, 2, 'Phòng chiếu 2', '3D',   16, b'1', b'0');

-- 9. Seats (4 rooms x 16 seats = 64 seats; rows A-B Standard, C VIP, D Couple)
INSERT IGNORE INTO seats (id, room_id, seat_row, seat_number, seat_type_id, is_active, is_deleted) VALUES
  -- Room 1 (ids 1..16)
  (1,  1, 'A', 1, 1, b'1', b'0'), (2,  1, 'A', 2, 1, b'1', b'0'), (3,  1, 'A', 3, 1, b'1', b'0'), (4,  1, 'A', 4, 1, b'1', b'0'),
  (5,  1, 'B', 1, 1, b'1', b'0'), (6,  1, 'B', 2, 1, b'1', b'0'), (7,  1, 'B', 3, 1, b'1', b'0'), (8,  1, 'B', 4, 1, b'1', b'0'),
  (9,  1, 'C', 1, 2, b'1', b'0'), (10, 1, 'C', 2, 2, b'1', b'0'), (11, 1, 'C', 3, 2, b'1', b'0'), (12, 1, 'C', 4, 2, b'1', b'0'),
  (13, 1, 'D', 1, 3, b'1', b'0'), (14, 1, 'D', 2, 3, b'1', b'0'), (15, 1, 'D', 3, 3, b'1', b'0'), (16, 1, 'D', 4, 3, b'1', b'0'),
  -- Room 2 (ids 17..32)
  (17, 2, 'A', 1, 1, b'1', b'0'), (18, 2, 'A', 2, 1, b'1', b'0'), (19, 2, 'A', 3, 1, b'1', b'0'), (20, 2, 'A', 4, 1, b'1', b'0'),
  (21, 2, 'B', 1, 1, b'1', b'0'), (22, 2, 'B', 2, 1, b'1', b'0'), (23, 2, 'B', 3, 1, b'1', b'0'), (24, 2, 'B', 4, 1, b'1', b'0'),
  (25, 2, 'C', 1, 2, b'1', b'0'), (26, 2, 'C', 2, 2, b'1', b'0'), (27, 2, 'C', 3, 2, b'1', b'0'), (28, 2, 'C', 4, 2, b'1', b'0'),
  (29, 2, 'D', 1, 3, b'1', b'0'), (30, 2, 'D', 2, 3, b'1', b'0'), (31, 2, 'D', 3, 3, b'1', b'0'), (32, 2, 'D', 4, 3, b'1', b'0'),
  -- Room 3 (ids 33..48)
  (33, 3, 'A', 1, 1, b'1', b'0'), (34, 3, 'A', 2, 1, b'1', b'0'), (35, 3, 'A', 3, 1, b'1', b'0'), (36, 3, 'A', 4, 1, b'1', b'0'),
  (37, 3, 'B', 1, 1, b'1', b'0'), (38, 3, 'B', 2, 1, b'1', b'0'), (39, 3, 'B', 3, 1, b'1', b'0'), (40, 3, 'B', 4, 1, b'1', b'0'),
  (41, 3, 'C', 1, 2, b'1', b'0'), (42, 3, 'C', 2, 2, b'1', b'0'), (43, 3, 'C', 3, 2, b'1', b'0'), (44, 3, 'C', 4, 2, b'1', b'0'),
  (45, 3, 'D', 1, 3, b'1', b'0'), (46, 3, 'D', 2, 3, b'1', b'0'), (47, 3, 'D', 3, 3, b'1', b'0'), (48, 3, 'D', 4, 3, b'1', b'0'),
  -- Room 4 (ids 49..64)
  (49, 4, 'A', 1, 1, b'1', b'0'), (50, 4, 'A', 2, 1, b'1', b'0'), (51, 4, 'A', 3, 1, b'1', b'0'), (52, 4, 'A', 4, 1, b'1', b'0'),
  (53, 4, 'B', 1, 1, b'1', b'0'), (54, 4, 'B', 2, 1, b'1', b'0'), (55, 4, 'B', 3, 1, b'1', b'0'), (56, 4, 'B', 4, 1, b'1', b'0'),
  (57, 4, 'C', 1, 2, b'1', b'0'), (58, 4, 'C', 2, 2, b'1', b'0'), (59, 4, 'C', 3, 2, b'1', b'0'), (60, 4, 'C', 4, 2, b'1', b'0'),
  (61, 4, 'D', 1, 3, b'1', b'0'), (62, 4, 'D', 2, 3, b'1', b'0'), (63, 4, 'D', 3, 3, b'1', b'0'), (64, 4, 'D', 4, 3, b'1', b'0');

-- 10. Price Configs
INSERT IGNORE INTO price_configs (id, seat_type_id, hall_type, day_type, time_slot, surcharge_amount) VALUES
  (1, 1, '2D',   'WEEKDAY', 'MORNING',   0),
  (2, 1, '2D',   'WEEKDAY', 'EVENING',   10000),
  (3, 2, '2D',   'WEEKEND', 'EVENING',   30000),
  (4, 1, '3D',   'WEEKEND', 'AFTERNOON', 25000),
  (5, 1, 'IMAX', 'WEEKDAY', 'EVENING',   45000),
  (6, 2, 'IMAX', 'WEEKEND', 'EVENING',   65000);

-- 11. Upcoming Showtimes (8 scheduled showtimes across next 3 days)
INSERT IGNORE INTO showtimes (id, movie_id, room_id, start_time, end_time, base_price, status, created_at) VALUES
  (1, 1, 1, CONCAT(DATE_ADD(CURDATE(), INTERVAL 1 DAY), ' 10:00:00'), CONCAT(DATE_ADD(CURDATE(), INTERVAL 1 DAY), ' 12:30:00'), 85000,  'SCHEDULED', NOW(6)),
  (2, 1, 2, CONCAT(DATE_ADD(CURDATE(), INTERVAL 1 DAY), ' 19:00:00'), CONCAT(DATE_ADD(CURDATE(), INTERVAL 1 DAY), ' 21:30:00'), 130000, 'SCHEDULED', NOW(6)),
  (3, 2, 2, CONCAT(DATE_ADD(CURDATE(), INTERVAL 2 DAY), ' 15:00:00'), CONCAT(DATE_ADD(CURDATE(), INTERVAL 2 DAY), ' 17:50:00'), 140000, 'SCHEDULED', NOW(6)),
  (4, 2, 4, CONCAT(DATE_ADD(CURDATE(), INTERVAL 2 DAY), ' 20:00:00'), CONCAT(DATE_ADD(CURDATE(), INTERVAL 2 DAY), ' 22:50:00'), 120000, 'SCHEDULED', NOW(6)),
  (5, 3, 1, CONCAT(DATE_ADD(CURDATE(), INTERVAL 1 DAY), ' 14:00:00'), CONCAT(DATE_ADD(CURDATE(), INTERVAL 1 DAY), ' 16:05:00'), 80000,  'SCHEDULED', NOW(6)),
  (6, 3, 3, CONCAT(DATE_ADD(CURDATE(), INTERVAL 3 DAY), ' 16:30:00'), CONCAT(DATE_ADD(CURDATE(), INTERVAL 3 DAY), ' 18:35:00'), 85000,  'SCHEDULED', NOW(6)),
  (7, 4, 3, CONCAT(DATE_ADD(CURDATE(), INTERVAL 1 DAY), ' 18:30:00'), CONCAT(DATE_ADD(CURDATE(), INTERVAL 1 DAY), ' 20:25:00'), 90000,  'SCHEDULED', NOW(6)),
  (8, 4, 4, CONCAT(DATE_ADD(CURDATE(), INTERVAL 3 DAY), ' 19:30:00'), CONCAT(DATE_ADD(CURDATE(), INTERVAL 3 DAY), ' 21:25:00'), 105000, 'SCHEDULED', NOW(6));

-- Pre-populate showtime_seats idempotently for all 8 showtimes (8 x 16 = 128 seats)
INSERT IGNORE INTO showtime_seats (showtime_id, seat_id, price, status)
SELECT st.id, s.id, st.base_price + sty.extra_price, 'AVAILABLE'
FROM showtimes st
JOIN seats s ON s.room_id = st.room_id
JOIN seat_types sty ON sty.id = s.seat_type_id
WHERE st.id IN (1,2,3,4,5,6,7,8);

-- 12. Concessions / Combos
INSERT IGNORE INTO concessions (id, name, description, price, image_url, category, stock, is_active) VALUES
  (1, 'Combo Solo Bắp Nước',    '1 Bắp ngọt cỡ vừa + 1 Coca-Cola lớn',                  79000,  NULL, 'COMBO',   100, b'1'),
  (2, 'Combo Couple Đôi',       '1 Bắp caramel cỡ lớn + 2 nước ngọt cỡ lớn',           119000, NULL, 'COMBO',   80,  b'1'),
  (3, 'Bắp Rang Bơ Phô Mai',    'Hộp bắp giòn rụm phủ bột phô mai đậm vị',              55000,  NULL, 'POPCORN', 120, b'1'),
  (4, 'Trà Đào Cam Sả',         'Ly lớn mát lạnh giải nhiệt',                            45000,  NULL, 'DRINK',   150, b'1'),
  (5, 'Khoai Tây Lắc Rong Biển','Phần snack giòn ăn kèm sốt mayo cay nhẹ',              49000,  NULL, 'SNACK',   60,  b'1');

-- 13. Promotions
INSERT IGNORE INTO promotions (
  id, code, description, discount_type, discount_value, min_order_value, max_discount,
  usage_limit, used_count, start_time, end_time, is_active, created_at, version
) VALUES
  (1, 'WELCOME2026', 'Giảm 20.000đ cho khách hàng mới (đơn từ 100.000đ)',   'FIXED_AMOUNT', 20000, 100000, 20000, 500, 0, DATE_SUB(NOW(6), INTERVAL 1 DAY), DATE_ADD(NOW(6), INTERVAL 90 DAY), b'1', NOW(6), 0),
  (2, 'CINEMA10',    'Giảm 10% tối đa 50.000đ cho mọi đơn đặt vé',          'PERCENT',      10,    0,      50000, 1000,0, DATE_SUB(NOW(6), INTERVAL 1 DAY), DATE_ADD(NOW(6), INTERVAL 90 DAY), b'1', NOW(6), 0),
  (3, 'WEEKEND50K',  'Giảm 50.000đ cho đơn vé cuối tuần từ 300.000đ',       'FIXED_AMOUNT', 50000, 300000, 50000, 200, 0, DATE_SUB(NOW(6), INTERVAL 1 DAY), DATE_ADD(NOW(6), INTERVAL 90 DAY), b'1', NOW(6), 0),
  (4, 'VIP20',       'Giảm 20% tối đa 80.000đ khi đặt ghế VIP / Couple',    'PERCENT',      20,    200000, 80000, 100, 0, DATE_SUB(NOW(6), INTERVAL 1 DAY), DATE_ADD(NOW(6), INTERVAL 60 DAY), b'1', NOW(6), 0);

-- 14. News Posts
INSERT IGNORE INTO news_posts (
  id, title, slug, summary, content, thumbnail_url, category, is_published, view_count, author_id, created_at
) VALUES
  (1, 'Dune: Part Two trở lại định dạng IMAX với âm thanh bùng nổ',
      'dune-part-two-tro-lai-imax',
      'Trải nghiệm trọn vẹn hành tinh Arrakis với suất chiếu IMAX đặc biệt cuối tuần này.',
      '<p>Khán giả yêu điện ảnh sẽ được thưởng thức <strong>Dune: Part Two</strong> trên màn hình IMAX cực đại cùng hệ thống âm thanh vòm sống động tại Cinema Hub Vincom Bà Triệu.</p>',
      NULL, 'NEWS', b'1', 120, 1, NOW(6)),
  (2, 'Đánh giá Suzume: Bữa tiệc thị giác và cảm xúc từ Makoto Shinkai',
      'danh-gia-suzume-makoto-shinkai',
      'Một hành trình chữa lành đầy chất thơ đi qua những cánh cửa ký ức của Nhật Bản.',
      '<p>Makoto Shinkai tiếp tục chinh phục khán giả với phần hình ảnh mãn nhãn, âm nhạc giàu cảm xúc và câu chuyện nhân văn về sự kết nối con người.</p>',
      NULL, 'REVIEW', b'1', 85, 1, NOW(6)),
  (3, 'Ưu đãi thành viên mới: Nhập mã WELCOME2026 giảm ngay 20.000đ',
      'uu-dai-thanh-vien-moi-welcome2026',
      'Áp dụng cho đơn đặt vé và combo từ 100.000đ trên toàn hệ thống Cinema Hub.',
      '<p>Đăng ký tài khoản ngay hôm nay và nhập mã <strong>WELCOME2026</strong> ở bước thanh toán để nhận ngay ưu đãi giảm 20.000đ.</p>',
      NULL, 'EVENT', b'1', 210, 1, NOW(6));
