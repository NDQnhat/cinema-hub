-- ============================================================
-- INSERT DATA: CINEMA_BOOKING_ENTERPRISE
-- Dữ liệu thực tế năm 2026
-- ============================================================

USE cinema_booking_enterprise;

SET FOREIGN_KEY_CHECKS = 0;
SET NAMES utf8mb4;

-- ============================================================
-- 1. ROLES
-- ============================================================
INSERT INTO roles (id, name, slug, description) VALUES
                                                    (1, 'Admin',    'admin',    'Quản trị viên hệ thống'),
                                                    (2, 'Manager',  'manager',  'Quản lý rạp chiếu phim'),
                                                    (3, 'Staff',    'staff',    'Nhân viên bán vé / quầy lễ tân'),
                                                    (4, 'Customer', 'customer', 'Khách hàng đặt vé trực tuyến'),
                                                    (5, 'Editor',   'editor',   'Biên tập viên nội dung tin tức');

-- ============================================================
-- 2. PERMISSIONS
-- ============================================================
INSERT INTO permissions (id, name, slug, description) VALUES
                                                          (1,  'booking.view',    'booking-view',    'Xem danh sách đặt vé'),
                                                          (2,  'booking.create',  'booking-create',  'Tạo đặt vé mới'),
                                                          (3,  'booking.cancel',  'booking-cancel',  'Hủy đặt vé'),
                                                          (4,  'movie.view',      'movie-view',      'Xem danh sách phim'),
                                                          (5,  'movie.create',    'movie-create',    'Thêm phim mới'),
                                                          (6,  'movie.edit',      'movie-edit',      'Chỉnh sửa thông tin phim'),
                                                          (7,  'movie.delete',    'movie-delete',    'Xóa phim'),
                                                          (8,  'user.view',       'user-view',       'Xem danh sách người dùng'),
                                                          (9,  'user.edit',       'user-edit',       'Chỉnh sửa người dùng'),
                                                          (10, 'report.view',     'report-view',     'Xem báo cáo doanh thu'),
                                                          (11, 'showtime.manage', 'showtime-manage', 'Quản lý suất chiếu'),
                                                          (12, 'ticket.scan',     'ticket-scan',     'Quét vé điện tử'),
                                                          (13, 'news.create',     'news-create',     'Tạo bài viết tin tức'),
                                                          (14, 'news.edit',       'news-edit',       'Chỉnh sửa bài viết'),
                                                          (15, 'promo.manage',    'promo-manage',    'Quản lý khuyến mãi');

-- ============================================================
-- 3. ROLE_PERMISSIONS
-- ============================================================
-- Admin: tất cả quyền
INSERT INTO role_permissions (role_id, permission_id) VALUES
                                                          (1,1),(1,2),(1,3),(1,4),(1,5),(1,6),(1,7),(1,8),(1,9),(1,10),(1,11),(1,12),(1,13),(1,14),(1,15);
-- Manager
INSERT INTO role_permissions (role_id, permission_id) VALUES
                                                          (2,1),(2,2),(2,3),(2,4),(2,6),(2,8),(2,10),(2,11),(2,12),(2,15);
-- Staff
INSERT INTO role_permissions (role_id, permission_id) VALUES
                                                          (3,1),(3,4),(3,12);
-- Customer
INSERT INTO role_permissions (role_id, permission_id) VALUES
                                                          (4,2),(4,3),(4,4);
-- Editor
INSERT INTO role_permissions (role_id, permission_id) VALUES
                                                          (5,4),(5,13),(5,14);

-- ============================================================
-- 4. USERS (30 người dùng)
-- ============================================================
INSERT INTO users (id, email, phone, password_hash, full_name, date_of_birth, gender, role_id, is_active, email_verified_at, last_login_at) VALUES
                                                                                                                                                (1,  'admin@cineplex.vn',       '0901000001', '$2y$12$hashedpw001', 'Nguyễn Văn Admin',      '1985-03-10', 'male',   1, 1, '2025-01-01 00:00:00', '2026-05-14 08:30:00'),
                                                                                                                                                (2,  'manager.hcm@cineplex.vn', '0901000002', '$2y$12$hashedpw002', 'Trần Thị Lan',          '1990-07-22', 'female', 2, 1, '2025-01-01 00:00:00', '2026-05-14 09:00:00'),
                                                                                                                                                (3,  'manager.hn@cineplex.vn',  '0901000003', '$2y$12$hashedpw003', 'Lê Minh Tuấn',          '1988-11-05', 'male',   2, 1, '2025-01-01 00:00:00', '2026-05-13 17:00:00'),
                                                                                                                                                (4,  'staff01@cineplex.vn',     '0901000004', '$2y$12$hashedpw004', 'Phạm Thị Hoa',          '1999-04-18', 'female', 3, 1, '2025-06-01 00:00:00', '2026-05-15 07:45:00'),
                                                                                                                                                (5,  'staff02@cineplex.vn',     '0901000005', '$2y$12$hashedpw005', 'Vũ Quang Huy',          '2000-08-30', 'male',   3, 1, '2025-06-01 00:00:00', '2026-05-15 08:00:00'),
                                                                                                                                                (6,  'staff03@cineplex.vn',     '0901000006', '$2y$12$hashedpw006', 'Hoàng Thị Mai',         '2001-01-15', 'female', 3, 1, '2025-07-01 00:00:00', '2026-05-14 20:30:00'),
                                                                                                                                                (7,  'editor@cineplex.vn',      '0901000007', '$2y$12$hashedpw007', 'Đặng Thành Long',       '1993-09-27', 'male',   5, 1, '2025-02-01 00:00:00', '2026-05-14 14:00:00'),
                                                                                                                                                (8,  'nguyen.anh@gmail.com',    '0912345678', '$2y$12$hashedpw008', 'Nguyễn Thành Anh',      '1995-02-14', 'male',   4, 1, '2025-03-10 10:00:00', '2026-05-14 21:00:00'),
                                                                                                                                                (9,  'le.thu@gmail.com',        '0923456789', '$2y$12$hashedpw009', 'Lê Thị Thu',            '1998-06-20', 'female', 4, 1, '2025-04-05 11:00:00', '2026-05-15 10:30:00'),
                                                                                                                                                (10, 'tran.duc@gmail.com',      '0934567890', '$2y$12$hashedpw010', 'Trần Đức Mạnh',         '1992-10-08', 'male',   4, 1, '2025-05-12 09:00:00', '2026-05-13 19:00:00'),
                                                                                                                                                (11, 'pham.linh@gmail.com',     '0945678901', '$2y$12$hashedpw011', 'Phạm Thị Linh',         '2000-03-25', 'female', 4, 1, '2025-06-20 08:00:00', '2026-05-15 11:00:00'),
                                                                                                                                                (12, 'hoang.nam@gmail.com',     '0956789012', '$2y$12$hashedpw012', 'Hoàng Văn Nam',         '1997-12-01', 'male',   4, 1, '2025-07-15 07:00:00', '2026-05-12 22:00:00'),
                                                                                                                                                (13, 'do.huong@gmail.com',      '0967890123', '$2y$12$hashedpw013', 'Đỗ Thị Hương',          '2002-05-17', 'female', 4, 1, '2025-08-01 06:00:00', '2026-05-14 18:00:00'),
                                                                                                                                                (14, 'bui.kiet@gmail.com',      '0978901234', '$2y$12$hashedpw014', 'Bùi Chí Kiệt',          '1996-09-09', 'male',   4, 1, '2025-09-10 12:00:00', '2026-05-11 20:30:00'),
                                                                                                                                                (15, 'vo.ngoc@gmail.com',       '0989012345', '$2y$12$hashedpw015', 'Võ Thị Ngọc',           '2001-07-04', 'female', 4, 1, '2025-10-05 15:00:00', '2026-05-15 09:00:00'),
                                                                                                                                                (16, 'dinh.phong@gmail.com',    '0990123456', '$2y$12$hashedpw016', 'Đinh Văn Phong',        '1993-04-30', 'male',   4, 1, '2025-11-01 14:00:00', '2026-05-10 21:00:00'),
                                                                                                                                                (17, 'mai.trang@gmail.com',     '0901123456', '$2y$12$hashedpw017', 'Mai Thị Trang',         '1999-11-22', 'female', 4, 1, '2025-11-15 13:00:00', '2026-05-14 16:00:00'),
                                                                                                                                                (18, 'ngo.tuan@gmail.com',      '0912234567', '$2y$12$hashedpw018', 'Ngô Quốc Tuấn',         '1994-08-16', 'male',   4, 1, '2025-12-01 10:00:00', '2026-05-13 22:30:00'),
                                                                                                                                                (19, 'dang.my@gmail.com',       '0923345678', '$2y$12$hashedpw019', 'Đặng Thị Mỹ',           '2003-01-31', 'female', 4, 1, '2026-01-10 09:00:00', '2026-05-15 08:45:00'),
                                                                                                                                                (20, 'luong.duc@gmail.com',     '0934456789', '$2y$12$hashedpw020', 'Lương Đức Hải',         '1991-06-12', 'male',   4, 1, '2026-01-20 08:00:00', '2026-05-09 19:00:00'),
                                                                                                                                                (21, 'thi.oanh@gmail.com',      '0945567890', '$2y$12$hashedpw021', 'Thị Kim Oanh',          '1997-03-28', 'female', 4, 1, '2026-02-01 07:00:00', '2026-05-14 20:00:00'),
                                                                                                                                                (22, 'vu.binh@gmail.com',       '0956678901', '$2y$12$hashedpw022', 'Vũ Trọng Bình',         '2000-10-19', 'male',   4, 1, '2026-02-15 06:00:00', '2026-05-13 18:00:00'),
                                                                                                                                                (23, 'nguyen.khanh@gmail.com',  '0967789012', '$2y$12$hashedpw023', 'Nguyễn Nhật Khánh',     '1998-02-07', 'male',   4, 1, '2026-03-01 12:00:00', '2026-05-12 21:00:00'),
                                                                                                                                                (24, 'cao.thuy@gmail.com',      '0978890123', '$2y$12$hashedpw024', 'Cao Thị Thủy',          '2002-09-14', 'female', 4, 1, '2026-03-10 11:00:00', '2026-05-15 10:00:00'),
                                                                                                                                                (25, 'phan.long@gmail.com',     '0989901234', '$2y$12$hashedpw025', 'Phan Thanh Long',       '1995-12-25', 'male',   4, 1, '2026-03-20 10:00:00', '2026-05-14 17:30:00'),
                                                                                                                                                (26, 'le.quynh@gmail.com',      '0901234560', '$2y$12$hashedpw026', 'Lê Thị Quỳnh',          '2001-05-08', 'female', 4, 1, '2026-04-01 09:00:00', '2026-05-13 16:00:00'),
                                                                                                                                                (27, 'trinh.vinh@gmail.com',    '0912345670', '$2y$12$hashedpw027', 'Trịnh Quang Vinh',      '1996-07-21', 'male',   4, 1, '2026-04-10 08:00:00', '2026-05-11 23:00:00'),
                                                                                                                                                (28, 'ha.nhi@gmail.com',        '0923456780', '$2y$12$hashedpw028', 'Hà Thị Nhị',            '2003-11-03', 'female', 4, 1, '2026-04-20 07:00:00', '2026-05-15 07:30:00'),
                                                                                                                                                (29, 'tong.minh@gmail.com',     '0934567800', '$2y$12$hashedpw029', 'Tống Quang Minh',       '1990-01-18', 'male',   4, 1, '2026-05-01 06:00:00', '2026-05-14 19:00:00'),
                                                                                                                                                (30, 'truong.bich@gmail.com',   '0945678900', '$2y$12$hashedpw030', 'Trương Thị Bích',       '1999-08-26', 'female', 4, 1, '2026-05-05 05:00:00', '2026-05-15 06:00:00');

-- ============================================================
-- 5. LOYALTY_POINTS
-- ============================================================
INSERT INTO loyalty_points (user_id, current_points, total_earned, tier) VALUES
                                                                             (8,  1250, 3200, 'GOLD'),
                                                                             (9,  380,  980,  'SILVER'),
                                                                             (10, 2800, 6100, 'PLATINUM'),
                                                                             (11, 640,  1450, 'SILVER'),
                                                                             (12, 1750, 4300, 'GOLD'),
                                                                             (13, 220,  520,  'SILVER'),
                                                                             (14, 3100, 7800, 'PLATINUM'),
                                                                             (15, 890,  2100, 'GOLD'),
                                                                             (16, 160,  310,  'SILVER'),
                                                                             (17, 1400, 3500, 'GOLD'),
                                                                             (18, 590,  1200, 'SILVER'),
                                                                             (19, 50,   50,   'SILVER'),
                                                                             (20, 2200, 5500, 'PLATINUM'),
                                                                             (21, 730,  1800, 'SILVER'),
                                                                             (22, 410,  870,  'SILVER'),
                                                                             (23, 1100, 2900, 'GOLD'),
                                                                             (24, 90,   130,  'SILVER'),
                                                                             (25, 1900, 4700, 'GOLD'),
                                                                             (26, 300,  620,  'SILVER'),
                                                                             (27, 670,  1550, 'SILVER');

-- ============================================================
-- 6. GENRES
-- ============================================================
INSERT INTO genres (id, name, slug) VALUES
                                        (1,  'Hành Động',       'hanh-dong'),
                                        (2,  'Kinh Dị',         'kinh-di'),
                                        (3,  'Tình Cảm',        'tinh-cam'),
                                        (4,  'Hài Hước',        'hai-huoc'),
                                        (5,  'Khoa Học Viễn Tưởng', 'khoa-hoc-vien-tuong'),
                                        (6,  'Hoạt Hình',       'hoat-hinh'),
                                        (7,  'Phiêu Lưu',       'phieu-luu'),
                                        (8,  'Tội Phạm',        'toi-pham'),
                                        (9,  'Lịch Sử',         'lich-su'),
                                        (10, 'Tâm Lý',          'tam-ly'),
                                        (11, 'Gia Đình',        'gia-dinh'),
                                        (12, 'Nhạc Kịch',       'nhac-kich'),
                                        (13, 'Kinh Điển',       'kinh-dien'),
                                        (14, 'Siêu Anh Hùng',   'sieu-anh-hung');

-- ============================================================
-- 7. MOVIES (25 phim - thực tế 2025-2026)
-- ============================================================
INSERT INTO movies (id, title, original_title, slug, description, duration_minutes, language, subtitle, director, cast, country, age_rating, release_date, end_date, status, imdb_rating, is_3d) VALUES
                                                                                                                                                                                                     (1,  'Captain America: Brave New World',
                                                                                                                                                                                                      'Captain America: Brave New World',
                                                                                                                                                                                                      'captain-america-brave-new-world',
                                                                                                                                                                                                      'Sam Wilson chính thức trở thành Captain America mới, đối mặt với âm mưu chính trị toàn cầu khi tổng thống Mỹ bị cuốn vào một vụ bê bối quốc tế.',
                                                                                                                                                                                                      118, 'Tiếng Anh', 'Phụ đề Việt', 'Julius Onah',
                                                                                                                                                                                                      'Anthony Mackie, Harrison Ford, Danny Ramirez',
                                                                                                                                                                                                      'USA', 'C13', '2025-02-14', '2025-04-10', 'STOPPED', 6.1, 1),

                                                                                                                                                                                                     (2,  'Thunderbolts*',
                                                                                                                                                                                                      'Thunderbolts*',
                                                                                                                                                                                                      'thunderbolts-2025',
                                                                                                                                                                                                      'Nhóm siêu anh hùng phản diện tập hợp để thực hiện nhiệm vụ tự sát, nhưng dần nhận ra họ có thể là hy vọng duy nhất của thế giới.',
                                                                                                                                                                                                      126, 'Tiếng Anh', 'Phụ đề Việt', 'Jake Schreier',
                                                                                                                                                                                                      'Florence Pugh, Sebastian Stan, David Harbour, Julia Louis-Dreyfus',
                                                                                                                                                                                                      'USA', 'C13', '2025-05-02', '2025-06-30', 'STOPPED', 7.3, 1),

                                                                                                                                                                                                     (3,  'Mission: Impossible – The Final Reckoning',
                                                                                                                                                                                                      'Mission: Impossible – The Final Reckoning',
                                                                                                                                                                                                      'mission-impossible-final-reckoning',
                                                                                                                                                                                                      'Ethan Hunt đối mặt với kẻ thù nguy hiểm nhất từ trước đến nay trong nhiệm vụ có thể là cuối cùng của anh.',
                                                                                                                                                                                                      169, 'Tiếng Anh', 'Phụ đề Việt', 'Christopher McQuarrie',
                                                                                                                                                                                                      'Tom Cruise, Hayley Atwell, Ving Rhames, Simon Pegg',
                                                                                                                                                                                                      'USA', 'C13', '2025-05-23', '2025-07-15', 'STOPPED', 7.8, 1),

                                                                                                                                                                                                     (4,  'Jurassic World Rebirth',
                                                                                                                                                                                                      'Jurassic World Rebirth',
                                                                                                                                                                                                      'jurassic-world-rebirth',
                                                                                                                                                                                                      'Năm năm sau thảm họa, một nhóm chuyên gia mạo hiểm vào hòn đảo hẻo lánh để thu thập mẫu gen khủng long quý hiếm.',
                                                                                                                                                                                                      119, 'Tiếng Anh', 'Phụ đề Việt', 'Gareth Edwards',
                                                                                                                                                                                                      'Scarlett Johansson, Jonathan Bailey, Mahershala Ali',
                                                                                                                                                                                                      'USA', 'C13', '2025-07-04', '2025-08-30', 'STOPPED', 6.9, 1),

                                                                                                                                                                                                     (5,  'Fantastic Four: First Steps',
                                                                                                                                                                                                      'Fantastic Four: First Steps',
                                                                                                                                                                                                      'fantastic-four-first-steps',
                                                                                                                                                                                                      'Bộ tứ siêu nhân lần đầu xuất hiện trong MCU, đối mặt với mối đe dọa vũ trụ từ Galactus.',
                                                                                                                                                                                                      130, 'Tiếng Anh', 'Phụ đề Việt', 'Matt Shakman',
                                                                                                                                                                                                      'Pedro Pascal, Vanessa Kirby, Joseph Quinn, Ebon Moss-Bachrach',
                                                                                                                                                                                                      'USA', 'C13', '2025-07-25', '2025-09-20', 'STOPPED', 7.5, 1),

                                                                                                                                                                                                     (6,  'Avengers: Doomsday',
                                                                                                                                                                                                      'Avengers: Doomsday',
                                                                                                                                                                                                      'avengers-doomsday',
                                                                                                                                                                                                      'Các Avengers đoàn kết để ngăn chặn Doom – mối đe dọa chưa từng có trong lịch sử vũ trụ Marvel.',
                                                                                                                                                                                                      150, 'Tiếng Anh', 'Phụ đề Việt', 'Anthony Russo, Joe Russo',
                                                                                                                                                                                                      'Robert Downey Jr., Chris Evans, Scarlett Johansson, Pedro Pascal',
                                                                                                                                                                                                      'USA', 'C13', '2025-10-31', '2025-12-31', 'STOPPED', 8.2, 1),

                                                                                                                                                                                                     (7,  'Wicked: For Good',
                                                                                                                                                                                                      'Wicked: For Good',
                                                                                                                                                                                                      'wicked-for-good',
                                                                                                                                                                                                      'Phần kết mãn nhãn của bộ phim nhạc kịch được yêu thích, hé lộ số phận cuối cùng của Elphaba và Glinda.',
                                                                                                                                                                                                      145, 'Tiếng Anh', 'Phụ đề Việt', 'Jon M. Chu',
                                                                                                                                                                                                      'Cynthia Erivo, Ariana Grande, Jonathan Bailey',
                                                                                                                                                                                                      'USA', 'P', '2025-11-21', '2026-01-31', 'STOPPED', 7.9, 0),

                                                                                                                                                                                                     (8,  'Avatar: Fire and Ash',
                                                                                                                                                                                                      'Avatar: Fire and Ash',
                                                                                                                                                                                                      'avatar-fire-and-ash',
                                                                                                                                                                                                      'Jake Sully và gia đình phải đối mặt với bộ lạc Ash People nguy hiểm nhất trên Pandora.',
                                                                                                                                                                                                      165, 'Tiếng Anh', 'Phụ đề Việt', 'James Cameron',
                                                                                                                                                                                                      'Sam Worthington, Zoe Saldana, Sigourney Weaver, Kate Winslet',
                                                                                                                                                                                                      'USA', 'C13', '2025-12-19', '2026-03-15', 'STOPPED', 7.6, 1),

                                                                                                                                                                                                     (9,  'Ne Zha 2',
                                                                                                                                                                                                      '哪吒之魔童闹海',
                                                                                                                                                                                                      'ne-zha-2',
                                                                                                                                                                                                      'Tiếp nối hành trình của Né Tra – đứa trẻ ma quỷ trở thành anh hùng trong thần thoại phong thần.',
                                                                                                                                                                                                      144, 'Tiếng Trung', 'Phụ đề Việt', 'Jiaozi',
                                                                                                                                                                                                      'Lồng tiếng: Lữ Trung Luân, Jiang Guangtao',
                                                                                                                                                                                                      'China', 'P', '2025-01-29', '2026-03-30', 'STOPPED', 8.5, 1),

                                                                                                                                                                                                     (10, 'Paddington in Peru',
                                                                                                                                                                                                      'Paddington in Peru',
                                                                                                                                                                                                      'paddington-in-peru',
                                                                                                                                                                                                      'Chú gấu Paddington trở về Peru tìm kiếm người thân, khởi đầu chuyến phiêu lưu đầy bất ngờ.',
                                                                                                                                                                                                      107, 'Tiếng Anh', 'Phụ đề Việt', 'Dougal Wilson',
                                                                                                                                                                                                      'Ben Whishaw, Antonio Banderas, Olivia Colman',
                                                                                                                                                                                                      'UK', 'P', '2025-11-08', '2026-01-15', 'STOPPED', 7.1, 0),

                                                                                                                                                                                                     (11, 'Lilo & Stitch (Live-Action)',
                                                                                                                                                                                                      'Lilo & Stitch',
                                                                                                                                                                                                      'lilo-and-stitch-2026',
                                                                                                                                                                                                      'Phiên bản người thật của bộ đôi Lilo và Stitch – một cô bé Hawaii kết bạn với sinh vật ngoài hành tinh kỳ lạ.',
                                                                                                                                                                                                      108, 'Tiếng Anh', 'Phụ đề Việt', 'Dean Fleischer Camp',
                                                                                                                                                                                                      'Maia Kealoha, Sydney Agudong, Zach Galifianakis',
                                                                                                                                                                                                      'USA', 'P', '2026-05-23', NULL, 'COMING_SOON', NULL, 0),

                                                                                                                                                                                                     (12, 'Superman (2025)',
                                                                                                                                                                                                      'Superman',
                                                                                                                                                                                                      'superman-2025',
                                                                                                                                                                                                      'James Gunn khởi động lại vũ trụ DC với Superman mới – trẻ trung, lạc quan và đầy nhân văn.',
                                                                                                                                                                                                      130, 'Tiếng Anh', 'Phụ đề Việt', 'James Gunn',
                                                                                                                                                                                                      'David Corenswet, Rachel Brosnahan, Nicholas Hoult',
                                                                                                                                                                                                      'USA', 'C13', '2025-07-11', '2025-09-10', 'STOPPED', 7.8, 1),

                                                                                                                                                                                                     (13, 'Bộ Tứ Báo Thù',
                                                                                                                                                                                                      'Bộ Tứ Báo Thù',
                                                                                                                                                                                                      'bo-tu-bao-thu-2026',
                                                                                                                                                                                                      'Bốn người có chung kẻ thù vô tình liên kết với nhau trong cuộc chiến sinh tử tại Sài Gòn.',
                                                                                                                                                                                                      110, 'Tiếng Việt', NULL, 'Trần Hữu Tấn',
                                                                                                                                                                                                      'Thái Hòa, Kaity Nguyễn, Gin Tuấn Kiệt, S.T Sơn Thạch',
                                                                                                                                                                                                      'Vietnam', 'C18', '2026-01-29', '2026-03-20', 'STOPPED', 7.2, 0),

                                                                                                                                                                                                     (14, 'Quỷ Cẩu',
                                                                                                                                                                                                      'Quỷ Cẩu',
                                                                                                                                                                                                      'quy-cau-2026',
                                                                                                                                                                                                      'Kinh dị lấy bối cảnh Việt Nam thập niên 80 – huyền thoại về con chó quỷ ám ảnh ngôi làng hẻo lánh.',
                                                                                                                                                                                                      95, 'Tiếng Việt', NULL, 'Lưu Thành Luân',
                                                                                                                                                                                                      'NSƯT Hữu Châu, Quang Tuấn, Diệu Nhi',
                                                                                                                                                                                                      'Vietnam', 'C16', '2026-02-14', '2026-04-01', 'STOPPED', 7.5, 0),

                                                                                                                                                                                                     (15, 'Novocaine',
                                                                                                                                                                                                      'Novocaine',
                                                                                                                                                                                                      'novocaine-2026',
                                                                                                                                                                                                      'Một người đàn ông không cảm nhận được đau đớn vô tình trở thành nhân vật chính trong vụ cướp ngân hàng.',
                                                                                                                                                                                                      110, 'Tiếng Anh', 'Phụ đề Việt', 'Dan Berk, Robert Olsen',
                                                                                                                                                                                                      'Jack Quaid, Amber Midthunder, Jacob Batalon',
                                                                                                                                                                                                      'USA', 'C16', '2026-03-14', '2026-05-01', 'STOPPED', 6.8, 0),

                                                                                                                                                                                                     (16, 'A Minecraft Movie',
                                                                                                                                                                                                      'A Minecraft Movie',
                                                                                                                                                                                                      'a-minecraft-movie-2026',
                                                                                                                                                                                                      'Bốn người bị cuốn vào thế giới Minecraft và phải tìm cách trở về thực tại.',
                                                                                                                                                                                                      101, 'Tiếng Anh', 'Phụ đề Việt', 'Jared Hess',
                                                                                                                                                                                                      'Jason Momoa, Jack Black, Emma Myers, Danielle Brooks',
                                                                                                                                                                                                      'USA', 'P', '2026-04-04', '2026-06-01', 'NOW_SHOWING', 6.4, 1),

                                                                                                                                                                                                     (17, 'Sinners',
                                                                                                                                                                                                      'Sinners',
                                                                                                                                                                                                      'sinners-2026',
                                                                                                                                                                                                      'Cặp anh em sinh đôi trở về quê nhà Mississippi sau Thế chiến I, nhưng vô tình gọi ra thứ ác quỷ còn nguy hiểm hơn.',
                                                                                                                                                                                                      137, 'Tiếng Anh', 'Phụ đề Việt', 'Ryan Coogler',
                                                                                                                                                                                                      'Michael B. Jordan, Hailee Steinfeld, Jack O\'Connell',
     'USA', 'C18', '2026-04-18', '2026-06-15', 'NOW_SHOWING', 7.9, 0),

(18, 'Final Destination: Bloodlines',
     'Final Destination: Bloodlines',
     'final-destination-bloodlines-2026',
     'Chương mới của series kinh dị huyền thoại – Thần Chết không bao giờ quên những kẻ thoát khỏi tay nó.',
     110, 'Tiếng Anh', 'Phụ đề Việt', 'Zach Lipovsky, Adam Stein',
     'Brec Bassinger, Teo Briones, Richard Harmon',
     'USA', 'C18', '2026-05-16', '2026-07-10', 'NOW_SHOWING', 6.9, 0),

(19, 'How to Train Your Dragon (Live-Action)',
     'How to Train Your Dragon',
     'httyd-live-action-2026',
     'Phiên bản người thật tái hiện câu chuyện cảm động giữa cậu bé Viking Hiccup và con rồng Toothless.',
     130, 'Tiếng Anh', 'Phụ đề Việt', 'Dean DeBlois',
     'Mason Thames, Nico Parker, Gerard Butler',
     'USA', 'P', '2026-06-13', NULL, 'COMING_SOON', NULL, 1),

(20, 'Thám Tử Kiều',
     'Thám Tử Kiều',
     'tham-tu-kieu-2026',
     'Nữ thám tử nghiệp dư Kiều phá giải vụ án bí ẩn trong tòa nhà chung cư cũ ở Hà Nội.',
     105, 'Tiếng Việt', NULL, 'Bùi Thạc Chuyên',
     'Lan Phương, Hồng Đào, Quốc Khánh',
     'Vietnam', 'C13', '2026-04-25', '2026-06-20', 'NOW_SHOWING', 7.0, 0),

(21, 'Ballerina',
     'Ballerina',
     'ballerina-2026',
     'Spin-off John Wick – nữ sát thủ Raven trả thù những kẻ đã giết gia đình cô.',
     120, 'Tiếng Anh', 'Phụ đề Việt', 'Len Wiseman',
     'Ana de Armas, Keanu Reeves, Ian McShane',
     'USA', 'C18', '2026-06-06', NULL, 'COMING_SOON', NULL, 0),

(22, 'F1 (The Movie)',
     'F1',
     'f1-movie-2026',
     'Tài xế đua xe kỳ cựu trở lại đường đua F1 để dìu dắt tay đua trẻ, bất chấp nguy hiểm tính mạng.',
     135, 'Tiếng Anh', 'Phụ đề Việt', 'Joseph Kosinski',
     'Brad Pitt, Damson Idris, Kerry Condon, Javier Bardem',
     'USA/UK', 'C13', '2026-06-27', NULL, 'COMING_SOON', NULL, 1),

(23, 'Hành Trình Rồng Vàng',
     'Hành Trình Rồng Vàng',
     'hanh-trinh-rong-vang-2026',
     'Phim hoạt hình Việt Nam đầu tiên về truyền thuyết Rồng Vàng, dành cho cả gia đình.',
     90, 'Tiếng Việt', NULL, 'Nguyễn Hoàng Anh',
     'Lồng tiếng: Trường Giang, Khả Như, Jun Phạm',
     'Vietnam', 'P', '2026-05-01', '2026-07-01', 'NOW_SHOWING', 6.7, 1),

(24, 'Kẻ Trộm Mặt Trăng 4',
     'Despicable Me 4',
     'despicable-me-4-vi',
     'Gru và gia đình tiếp tục những cuộc phiêu lưu hài hước cùng binh đoàn Minion đáng yêu.',
     95, 'Tiếng Anh', 'Phụ đề Việt', 'Chris Renaud',
     'Steve Carell, Kristen Wiig, Joey King',
     'USA', 'P', '2025-07-03', '2025-09-01', 'STOPPED', 6.5, 1),

(25, 'Warfare',
     'Warfare',
     'warfare-2026',
     'Bộ phim chiến tranh tái hiện chân thực trận đánh của lính SEAL Mỹ tại Mosul năm 2006.',
     95, 'Tiếng Anh', 'Phụ đề Việt', 'Alex Garland, Ray Mendoza',
     'D\'Pharaoh Woon-A-Tai, Will Poulter, Joseph Quinn',
                                                                                                                                                                                                      'USA', 'C18', '2026-04-11', '2026-06-01', 'NOW_SHOWING', 8.0, 0);

-- ============================================================
-- 8. MOVIE_GENRES
-- ============================================================
INSERT INTO movie_genres (movie_id, genre_id) VALUES
                                                  (1,1),(1,14),(1,7),
                                                  (2,1),(2,14),(2,10),
                                                  (3,1),(3,7),(3,10),
                                                  (4,1),(4,7),(4,5),
                                                  (5,1),(5,14),(5,5),
                                                  (6,1),(6,14),(6,5),
                                                  (7,12),(7,3),
                                                  (8,5),(8,7),(8,1),
                                                  (9,1),(9,6),(9,7),
                                                  (10,7),(10,6),(10,11),
                                                  (11,6),(11,11),(11,4),
                                                  (12,1),(12,14),(12,5),
                                                  (13,1),(13,8),(13,10),
                                                  (14,2),(14,10),
                                                  (15,1),(15,4),(15,8),
                                                  (16,7),(16,4),(16,6),
                                                  (17,2),(17,1),(17,9),
                                                  (18,2),(18,10),
                                                  (19,7),(19,6),(19,11),
                                                  (20,8),(20,10),
                                                  (21,1),(21,8),
                                                  (22,1),(22,7),
                                                  (23,6),(23,7),(23,11),
                                                  (24,6),(24,4),(24,11),
                                                  (25,1),(25,9),(25,10);

-- ============================================================
-- 9. CINEMAS (5 thương hiệu lớn tại VN)
-- ============================================================
INSERT INTO cinemas (id, name, slug, description, is_active) VALUES
                                                                 (1, 'CGV Cinemas',    'cgv-cinemas',    'Chuỗi rạp chiếu phim số 1 Hàn Quốc tại Việt Nam',                    1),
                                                                 (2, 'Lotte Cinema',   'lotte-cinema',   'Chuỗi rạp chiếu phim của tập đoàn Lotte Hàn Quốc',                   1),
                                                                 (3, 'Galaxy Cinema',  'galaxy-cinema',  'Chuỗi rạp chiếu phim thuần Việt với hệ thống hiện đại',               1),
                                                                 (4, 'BHD Star',       'bhd-star',       'Chuỗi rạp cao cấp của BHD – trải nghiệm điện ảnh đẳng cấp',          1),
                                                                 (5, 'Cinestar',       'cinestar',       'Chuỗi rạp bình dân phủ rộng toàn quốc với giá vé hợp lý',            1);

-- ============================================================
-- 10. CINEMA_BRANCHES (20 chi nhánh)
-- ============================================================
INSERT INTO cinema_branches (id, cinema_id, name, slug, address, city, district, latitude, longitude, phone, is_active) VALUES
                                                                                                                            (1,  1, 'CGV Vincom Center Bà Triệu',   'cgv-vincom-ba-trieu',
                                                                                                                             '191 Bà Triệu, Hai Bà Trưng', 'Hà Nội', 'Hai Bà Trưng', 21.01276600, 105.84736500, '1900 6017', 1),
                                                                                                                            (2,  1, 'CGV Vincom Mega Mall Royal City', 'cgv-royal-city',
                                                                                                                             '72A Nguyễn Trãi, Thanh Xuân', 'Hà Nội', 'Thanh Xuân', 20.99782100, 105.81948700, '1900 6017', 1),
                                                                                                                            (3,  1, 'CGV Vincom Center Đồng Khởi',  'cgv-dong-khoi',
                                                                                                                             '72 Lê Thánh Tôn, Q.1', 'TP. Hồ Chí Minh', 'Quận 1', 10.77695300, 106.70230800, '1900 6017', 1),
                                                                                                                            (4,  1, 'CGV Crescent Mall',            'cgv-crescent-mall',
                                                                                                                             '101 Tôn Dật Tiên, Q.7', 'TP. Hồ Chí Minh', 'Quận 7', 10.73010400, 106.72029600, '1900 6017', 1),
                                                                                                                            (5,  1, 'CGV Aeon Mall Long Biên',      'cgv-aeon-long-bien',
                                                                                                                             'Số 27 Cổ Linh, Long Biên', 'Hà Nội', 'Long Biên', 21.04321000, 105.90178000, '1900 6017', 1),
                                                                                                                            (6,  2, 'Lotte Cinema Landmark 81',     'lotte-landmark-81',
                                                                                                                             '720A Điện Biên Phủ, Bình Thạnh', 'TP. Hồ Chí Minh', 'Bình Thạnh', 10.79543200, 106.72133500, '1900 6002', 1),
                                                                                                                            (7,  2, 'Lotte Cinema Cantavil',        'lotte-cantavil',
                                                                                                                             '13 Đường D5, Bình Thạnh', 'TP. Hồ Chí Minh', 'Bình Thạnh', 10.80253000, 106.70895000, '1900 6002', 1),
                                                                                                                            (8,  2, 'Lotte Cinema Hà Đông',         'lotte-ha-dong',
                                                                                                                             'Trung tâm TTTM Lotte Mart Hà Đông', 'Hà Nội', 'Hà Đông', 20.96989000, 105.77835000, '1900 6002', 1),
                                                                                                                            (9,  3, 'Galaxy Nguyễn Du',             'galaxy-nguyen-du',
                                                                                                                             '116 Nguyễn Du, Q.1', 'TP. Hồ Chí Minh', 'Quận 1', 10.77924000, 106.69324000, '028 3823 4567', 1),
                                                                                                                            (10, 3, 'Galaxy Tân Bình',              'galaxy-tan-binh',
                                                                                                                             'Tầng 4, SC VivoCity, 1058 Nguyễn Văn Linh, Q.7', 'TP. Hồ Chí Minh', 'Quận 7', 10.72786000, 106.71532000, '028 3823 4567', 1),
                                                                                                                            (11, 3, 'Galaxy Mipec Long Biên',       'galaxy-mipec-long-bien',
                                                                                                                             'Tầng 5, Mipec Mall, 122 Minh Khai, Long Biên', 'Hà Nội', 'Long Biên', 21.03568000, 105.86975000, '024 3975 6789', 1),
                                                                                                                            (12, 4, 'BHD Star Phạm Ngọc Thạch',    'bhd-star-pham-ngoc-thach',
                                                                                                                             'Tầng 3, 284 Nam Kỳ Khởi Nghĩa, Q.3', 'TP. Hồ Chí Minh', 'Quận 3', 10.78145000, 106.68932000, '028 7100 2288', 1),
                                                                                                                            (13, 4, 'BHD Star Phú Mỹ Hưng',        'bhd-star-phu-my-hung',
                                                                                                                             'Tầng 5, SC VivoCity, Q.7', 'TP. Hồ Chí Minh', 'Quận 7', 10.72900000, 106.71600000, '028 7100 2288', 1),
                                                                                                                            (14, 5, 'Cinestar Hai Bà Trưng',        'cinestar-hai-ba-trung',
                                                                                                                             '135 Hai Bà Trưng, Q.1', 'TP. Hồ Chí Minh', 'Quận 1', 10.78862000, 106.69423000, '028 3823 5888', 1),
                                                                                                                            (15, 5, 'Cinestar Quốc Thanh',          'cinestar-quoc-thanh',
                                                                                                                             '271 Nguyễn Trãi, Q.1', 'TP. Hồ Chí Minh', 'Quận 1', 10.75942000, 106.68456000, '028 3920 1234', 1),
                                                                                                                            (16, 1, 'CGV Vincom Plaza Bắc Từ Liêm', 'cgv-vincom-bac-tu-liem',
                                                                                                                             'Vincom Plaza Bắc Từ Liêm, Hà Nội', 'Hà Nội', 'Bắc Từ Liêm', 21.05982000, 105.74521000, '1900 6017', 1),
                                                                                                                            (17, 2, 'Lotte Cinema Đà Nẵng',         'lotte-da-nang',
                                                                                                                             'Lotte Mart Đà Nẵng, 6 Nại Nam', 'Đà Nẵng', 'Hải Châu', 16.06178000, 108.22082000, '1900 6002', 1),
                                                                                                                            (18, 3, 'Galaxy Cần Thơ',               'galaxy-can-tho',
                                                                                                                             'Vincom Cần Thơ, Tầng 5', 'Cần Thơ', 'Ninh Kiều', 10.03019000, 105.77815000, '0292 3812 678', 1),
                                                                                                                            (19, 4, 'BHD Star Bitexco',             'bhd-star-bitexco',
                                                                                                                             'Tầng 3, Tòa nhà Times Square, 22-36 Nguyễn Huệ, Q.1', 'TP. Hồ Chí Minh', 'Quận 1', 10.77189000, 106.70358000, '028 7100 2288', 1),
                                                                                                                            (20, 5, 'Cinestar Đà Lạt',              'cinestar-da-lat',
                                                                                                                             'Big C Đà Lạt, 02 Nguyễn Văn Cừ', 'Đà Lạt', 'Phường 1', 11.93676000, 108.44239000, '0263 3510 345', 1);

-- ============================================================
-- 11. HALLS (25 phòng chiếu)
-- ============================================================
INSERT INTO halls (id, branch_id, name, hall_type, total_seats, status) VALUES
                                                                            (1,  3, 'Phòng 1 - Số 1',    '2D',         120, 'ACTIVE'),
                                                                            (2,  3, 'Phòng 2 - IMAX',    'IMAX',        80, 'ACTIVE'),
                                                                            (3,  3, 'Phòng 3 - 4DX',     '4DX',         60, 'ACTIVE'),
                                                                            (4,  3, 'Phòng 4 - Gold',    'GOLD_CLASS',  40, 'ACTIVE'),
                                                                            (5,  4, 'Phòng 1',           '2D',         100, 'ACTIVE'),
                                                                            (6,  4, 'Phòng 2 - 3D',      '3D',          80, 'ACTIVE'),
                                                                            (7,  6, 'Phòng 1 - IMAX',    'IMAX',        90, 'ACTIVE'),
                                                                            (8,  6, 'Phòng 2',           '2D',         110, 'ACTIVE'),
                                                                            (9,  6, 'Phòng 3 - 3D',      '3D',          80, 'ACTIVE'),
                                                                            (10, 9, 'Phòng 1',           '2D',          90, 'ACTIVE'),
                                                                            (11, 9, 'Phòng 2 - 3D',      '3D',          70, 'ACTIVE'),
                                                                            (12, 12,'Phòng 1 - IMAX',    'IMAX',        85, 'ACTIVE'),
                                                                            (13, 12,'Phòng 2',           '2D',         100, 'ACTIVE'),
                                                                            (14, 12,'Phòng 3 - 4DX',     '4DX',         55, 'ACTIVE'),
                                                                            (15, 14,'Phòng 1',           '2D',          80, 'ACTIVE'),
                                                                            (16, 14,'Phòng 2',           '2D',          80, 'ACTIVE'),
                                                                            (17, 1, 'Phòng 1',           '2D',         100, 'ACTIVE'),
                                                                            (18, 1, 'Phòng 2 - IMAX',    'IMAX',        75, 'ACTIVE'),
                                                                            (19, 2, 'Phòng 1',           '2D',         110, 'ACTIVE'),
                                                                            (20, 2, 'Phòng 2 - 3D',      '3D',          80, 'ACTIVE'),
                                                                            (21, 5, 'Phòng 1',           '2D',         100, 'ACTIVE'),
                                                                            (22, 5, 'Phòng 2 - 3D',      '3D',          75, 'ACTIVE'),
                                                                            (23, 7, 'Phòng 1',           '2D',          90, 'ACTIVE'),
                                                                            (24, 11,'Phòng 1',           '2D',         100, 'ACTIVE'),
                                                                            (25, 13,'Phòng 1 - Gold',    'GOLD_CLASS',  40, 'ACTIVE');

-- ============================================================
-- 12. SEAT_TYPES
-- ============================================================
INSERT INTO seat_types (id, name, extra_price) VALUES
                                                   (1, 'NORMAL',     0),
                                                   (2, 'VIP',        30000),
                                                   (3, 'COUPLE',     50000),
                                                   (4, 'SWEETBOX',   80000);

-- ============================================================
-- 13. SEATS (40 ghế mẫu cho Hall 1 & 2)
-- ============================================================
INSERT INTO seats (id, hall_id, seat_row, seat_number, seat_code, seat_type_id, is_active) VALUES
-- Hall 1 (2D, 120 ghế) - liệt kê 20 ghế mẫu
(1,  1,'A',1,'A1',1,1),(2,  1,'A',2,'A2',1,1),(3,  1,'A',3,'A3',1,1),(4,  1,'A',4,'A4',1,1),
(5,  1,'B',1,'B1',1,1),(6,  1,'B',2,'B2',1,1),(7,  1,'B',3,'B3',1,1),(8,  1,'B',4,'B4',1,1),
(9,  1,'C',1,'C1',2,1),(10, 1,'C',2,'C2',2,1),(11, 1,'C',3,'C3',2,1),(12, 1,'C',4,'C4',2,1),
(13, 1,'D',1,'D1',2,1),(14, 1,'D',2,'D2',2,1),(15, 1,'D',3,'D3',2,1),(16, 1,'D',4,'D4',2,1),
(17, 1,'E',1,'E1',3,1),(18, 1,'E',2,'E2',3,1),(19, 1,'F',1,'F1',3,1),(20, 1,'F',2,'F2',3,1),
-- Hall 2 (IMAX, 80 ghế) - 20 ghế mẫu
(21, 2,'A',1,'A1',1,1),(22, 2,'A',2,'A2',1,1),(23, 2,'A',3,'A3',1,1),(24, 2,'A',4,'A4',1,1),
(25, 2,'B',1,'B1',1,1),(26, 2,'B',2,'B2',1,1),(27, 2,'B',3,'B3',1,1),(28, 2,'B',4,'B4',1,1),
(29, 2,'C',1,'C1',2,1),(30, 2,'C',2,'C2',2,1),(31, 2,'C',3,'C3',2,1),(32, 2,'C',4,'C4',2,1),
(33, 2,'D',1,'D1',2,1),(34, 2,'D',2,'D2',2,1),(35, 2,'D',3,'D3',2,1),(36, 2,'D',4,'D4',2,1),
(37, 2,'E',1,'E1',3,1),(38, 2,'E',2,'E2',3,1),(39, 2,'F',1,'F1',4,1),(40, 2,'F',2,'F2',4,1);

-- ============================================================
-- 14. PRICE_CONFIGS (Ma trận giá vé)
-- ============================================================
INSERT INTO price_configs (id, day_type, time_slot, seat_type_id, hall_type, surcharge_amount) VALUES
-- 2D Weekday
(1, 'WEEKDAY','MORNING',  1,'2D', 0),
(2, 'WEEKDAY','AFTERNOON',1,'2D', 10000),
(3, 'WEEKDAY','EVENING',  1,'2D', 20000),
(4, 'WEEKDAY','NIGHT',    1,'2D', 30000),
-- 2D Weekend
(5, 'WEEKEND','MORNING',  1,'2D', 20000),
(6, 'WEEKEND','AFTERNOON',1,'2D', 30000),
(7, 'WEEKEND','EVENING',  1,'2D', 50000),
(8, 'WEEKEND','NIGHT',    1,'2D', 50000),
-- VIP 2D
(9, 'WEEKDAY','EVENING',  2,'2D', 50000),
(10,'WEEKEND','EVENING',  2,'2D', 80000),
-- IMAX
(11,'WEEKDAY','MORNING',  1,'IMAX',30000),
(12,'WEEKDAY','EVENING',  1,'IMAX',60000),
(13,'WEEKEND','EVENING',  1,'IMAX',90000),
-- 4DX
(14,'WEEKDAY','EVENING',  1,'4DX', 80000),
(15,'WEEKEND','EVENING',  1,'4DX',110000),
-- GOLD CLASS
(16,'WEEKDAY','EVENING',  2,'IMAX',150000),
(17,'WEEKEND','EVENING',  2,'IMAX',200000),
-- Holiday
(18,'HOLIDAY','EVENING',  1,'2D',  60000),
(19,'HOLIDAY','EVENING',  1,'IMAX',100000),
(20,'HOLIDAY','EVENING',  1,'4DX', 130000);

-- ============================================================
-- 15. SHOWTIMES (30 suất chiếu)
-- ============================================================
INSERT INTO showtimes (id, movie_id, hall_id, start_time, end_time, base_price, status) VALUES
-- Final Destination (NOW_SHOWING) - Hall 1
(1, 18, 1, '2026-05-15 09:00:00', '2026-05-15 10:50:00', 85000,  'OPEN'),
(2, 18, 1, '2026-05-15 13:00:00', '2026-05-15 14:50:00', 95000,  'OPEN'),
(3, 18, 1, '2026-05-15 18:00:00', '2026-05-15 19:50:00', 115000, 'OPEN'),
(4, 18, 1, '2026-05-15 21:00:00', '2026-05-15 22:50:00', 115000, 'OPEN'),
-- Final Destination IMAX - Hall 2
(5, 18, 2, '2026-05-15 10:30:00', '2026-05-15 12:20:00', 145000, 'OPEN'),
(6, 18, 2, '2026-05-15 19:30:00', '2026-05-15 21:20:00', 175000, 'OPEN'),
-- Sinners (NOW_SHOWING) - Hall 1
(7, 17, 1, '2026-05-15 11:00:00', '2026-05-15 13:17:00', 95000,  'OPEN'),
(8, 17, 1, '2026-05-15 15:00:00', '2026-05-15 17:17:00', 95000,  'OPEN'),
(9, 17, 1, '2026-05-16 19:00:00', '2026-05-16 21:17:00', 115000, 'OPEN'),
-- A Minecraft Movie - Hall 3 (4DX)
(10,16, 3, '2026-05-15 10:00:00', '2026-05-15 11:41:00', 195000, 'OPEN'),
(11,16, 3, '2026-05-15 14:00:00', '2026-05-15 15:41:00', 195000, 'OPEN'),
(12,16, 3, '2026-05-16 10:00:00', '2026-05-16 11:41:00', 195000, 'OPEN'),
-- Warfare - Hall 1
(13,25, 1, '2026-05-15 16:00:00', '2026-05-15 17:35:00', 90000,  'OPEN'),
(14,25, 1, '2026-05-16 20:00:00', '2026-05-16 21:35:00', 115000, 'OPEN'),
-- Thám Tử Kiều - Hall 10
(15,20,10, '2026-05-15 09:30:00', '2026-05-15 11:15:00', 80000,  'OPEN'),
(16,20,10, '2026-05-15 14:00:00', '2026-05-15 15:45:00', 90000,  'OPEN'),
(17,20,10, '2026-05-15 20:00:00', '2026-05-15 21:45:00', 110000, 'OPEN'),
-- Hành Trình Rồng Vàng (hoạt hình VN) - Hall 15
(18,23,15, '2026-05-15 09:00:00', '2026-05-15 10:30:00', 80000,  'OPEN'),
(19,23,15, '2026-05-15 11:00:00', '2026-05-15 12:30:00', 80000,  'OPEN'),
(20,23,15, '2026-05-16 10:00:00', '2026-05-16 11:30:00', 80000,  'OPEN'),
-- Final Destination - Chi nhánh Hà Nội Hall 17
(21,18,17, '2026-05-15 09:00:00', '2026-05-15 10:50:00', 85000,  'OPEN'),
(22,18,17, '2026-05-15 19:00:00', '2026-05-15 20:50:00', 115000, 'OPEN'),
-- Sinners IMAX - Hall 18
(23,17,18, '2026-05-15 19:30:00', '2026-05-15 21:47:00', 165000, 'OPEN'),
(24,17,18, '2026-05-16 20:00:00', '2026-05-16 22:17:00', 165000, 'OPEN'),
-- A Minecraft Movie - Hall 19
(25,16,19, '2026-05-15 13:00:00', '2026-05-15 14:41:00', 90000,  'OPEN'),
(26,16,19, '2026-05-16 15:00:00', '2026-05-16 16:41:00', 90000,  'OPEN'),
-- Final Destination - Hall 5 HCM Crescent
(27,18, 5, '2026-05-15 20:00:00', '2026-05-15 21:50:00', 110000, 'OPEN'),
(28,25, 5, '2026-05-15 17:00:00', '2026-05-15 18:35:00', 90000,  'OPEN'),
-- Warfare - Hall 12 (BHD IMAX)
(29,25,12, '2026-05-16 19:00:00', '2026-05-16 20:35:00', 155000, 'OPEN'),
-- Sinners - Hall 13
(30,17,13, '2026-05-16 18:00:00', '2026-05-16 20:17:00', 100000, 'OPEN');

-- ============================================================
-- 16. SHOWTIME_SEATS (40 bản ghi trạng thái ghế)
-- ============================================================
INSERT INTO showtime_seats (id, showtime_id, seat_id, status, price, booked_at) VALUES
-- Suất 1 (Final Destination, Hall 1, sáng 15/5)
(1,  1, 1,  'BOOKED',    85000,  '2026-05-14 20:15:00'),
(2,  1, 2,  'BOOKED',    85000,  '2026-05-14 20:15:00'),
(3,  1, 3,  'AVAILABLE', 85000,  NULL),
(4,  1, 4,  'AVAILABLE', 85000,  NULL),
(5,  1, 9,  'BOOKED',    115000, '2026-05-14 21:30:00'),
(6,  1, 10, 'AVAILABLE', 115000, NULL),
(7,  1, 17, 'BOOKED',    135000, '2026-05-14 22:00:00'),
(8,  1, 18, 'BOOKED',    135000, '2026-05-14 22:00:00'),
-- Suất 3 (Final Destination, Hall 1, tối 15/5)
(9,  3, 1,  'BOOKED',    115000, '2026-05-15 08:00:00'),
(10, 3, 2,  'BOOKED',    115000, '2026-05-15 08:00:00'),
(11, 3, 3,  'BOOKED',    115000, '2026-05-15 09:00:00'),
(12, 3, 5,  'BOOKED',    115000, '2026-05-15 07:30:00'),
(13, 3, 6,  'BOOKED',    115000, '2026-05-15 07:30:00'),
(14, 3, 9,  'BOOKED',    145000, '2026-05-15 10:00:00'),
(15, 3, 13, 'HELD',      145000, NULL),
(16, 3, 17, 'AVAILABLE', 165000, NULL),
-- Suất 5 (Final Destination, IMAX)
(17, 5, 21, 'BOOKED',    145000, '2026-05-14 19:00:00'),
(18, 5, 22, 'BOOKED',    145000, '2026-05-14 19:00:00'),
(19, 5, 29, 'BOOKED',    175000, '2026-05-14 20:00:00'),
(20, 5, 30, 'BOOKED',    175000, '2026-05-14 20:00:00'),
(21, 5, 37, 'BOOKED',    225000, '2026-05-14 21:00:00'),
(22, 5, 39, 'BOOKED',    275000, '2026-05-14 21:30:00'),
-- Suất 7 (Sinners)
(23, 7, 1,  'BOOKED',    95000,  '2026-05-15 06:00:00'),
(24, 7, 2,  'BOOKED',    95000,  '2026-05-15 06:00:00'),
(25, 7, 9,  'AVAILABLE', 125000, NULL),
(26, 7, 13, 'AVAILABLE', 125000, NULL),
-- Suất 10 (Minecraft 4DX)
(27,10, 1,  'BOOKED',    195000, '2026-05-14 18:00:00'),
(28,10, 2,  'BOOKED',    195000, '2026-05-14 18:00:00'),
(29,10, 3,  'BOOKED',    195000, '2026-05-14 18:00:00'),
(30,10, 5,  'BOOKED',    195000, '2026-05-14 19:00:00'),
-- Suất 15 (Thám Tử Kiều)
(31,15, 1,  'BOOKED',    80000,  '2026-05-14 22:00:00'),
(32,15, 2,  'BOOKED',    80000,  '2026-05-14 22:00:00'),
(33,15, 9,  'AVAILABLE', 110000, NULL),
-- Suất 18 (Hoạt hình)
(34,18, 1,  'BOOKED',    80000,  '2026-05-15 07:00:00'),
(35,18, 2,  'BOOKED',    80000,  '2026-05-15 07:00:00'),
(36,18, 3,  'BOOKED',    80000,  '2026-05-15 07:00:00'),
(37,18, 5,  'BOOKED',    80000,  '2026-05-15 07:00:00'),
-- Suất 23 (Sinners IMAX HN)
(38,23,21,  'AVAILABLE', 165000, NULL),
(39,23,29,  'BOOKED',    195000, '2026-05-14 21:00:00'),
(40,23,39,  'AVAILABLE', 245000, NULL);

-- ============================================================
-- 17. CONCESSIONS (đồ ăn thức uống - 20 sản phẩm)
-- ============================================================
INSERT INTO concessions (id, name, description, price, category, is_active) VALUES
                                                                                (1,  'Combo 1 (Bắp M + Nước M)',         '1 bắp rang cỡ M + 1 nước ngọt cỡ M',                  89000,  'COMBO',   1),
                                                                                (2,  'Combo 2 (Bắp L + Nước L)',         '1 bắp rang cỡ L + 1 nước ngọt cỡ L',                  119000, 'COMBO',   1),
                                                                                (3,  'Combo 3 (Bắp L + 2 Nước M)',       '1 bắp rang cỡ L + 2 nước ngọt cỡ M',                  149000, 'COMBO',   1),
                                                                                (4,  'Combo 4 (2 Bắp M + 2 Nước M)',     '2 bắp rang cỡ M + 2 nước ngọt cỡ M',                  169000, 'COMBO',   1),
                                                                                (5,  'Combo Gia Đình',                   '1 bắp XXL + 4 nước M + 1 snack nhỏ',                   269000, 'COMBO',   1),
                                                                                (6,  'Bắp Rang Bơ Cỡ S',                'Bắp rang bơ thơm giòn, cỡ nhỏ',                        35000,  'POPCORN', 1),
                                                                                (7,  'Bắp Rang Bơ Cỡ M',                'Bắp rang bơ thơm giòn, cỡ vừa',                        49000,  'POPCORN', 1),
                                                                                (8,  'Bắp Rang Bơ Cỡ L',                'Bắp rang bơ thơm giòn, cỡ lớn',                        59000,  'POPCORN', 1),
                                                                                (9,  'Bắp Caramel Cỡ M',                'Bắp rang caramel ngọt ngào cỡ M',                       55000,  'POPCORN', 1),
                                                                                (10, 'Bắp Phô Mai Cỡ M',                'Bắp rang phô mai cỡ M',                                55000,  'POPCORN', 1),
                                                                                (11, 'Pepsi Cỡ M',                       'Pepsi lon cỡ M, lạnh sảng khoái',                       29000,  'DRINK',   1),
                                                                                (12, 'Pepsi Cỡ L',                       'Pepsi lon cỡ L',                                        39000,  'DRINK',   1),
                                                                                (13, '7Up Cỡ M',                         '7Up lon cỡ M',                                          29000,  'DRINK',   1),
                                                                                (14, 'Trà Xanh Không Độ Cỡ M',          'Trà xanh đóng chai 350ml',                              29000,  'DRINK',   1),
                                                                                (15, 'Nước Suối 500ml',                  'Nước lọc tinh khiết',                                   15000,  'DRINK',   1),
                                                                                (16, 'Cà Phê Đen Đá',                    'Cà phê pha phin truyền thống',                          39000,  'DRINK',   1),
                                                                                (17, 'Snack Khoai Tây Chiên',            'Khoai tây chiên giòn, gói vừa',                         35000,  'SNACK',   1),
                                                                                (18, 'Xúc Xích Chiên',                   '2 xúc xích chiên giòn kèm tương ớt',                   45000,  'SNACK',   1),
                                                                                (19, 'Bánh Mì Nóng',                     'Bánh mì kẹp thịt nóng hổi',                            55000,  'SNACK',   1),
                                                                                (20, 'Kem Dây Tây',                       'Kem vị dây tây mát lạnh',                              25000,  'SNACK',   1);

-- ============================================================
-- 18. PROMOTIONS (20 mã khuyến mãi)
-- ============================================================
INSERT INTO promotions (id, code, description, discount_type, discount_value, min_order_value, max_discount, usage_limit, used_count, start_time, end_time, is_active) VALUES
                                                                                                                                                                           (1,  'WELCOME2026',  'Chào mừng năm 2026 - Giảm 20%',             'PERCENT',      20, 100000, 50000,  1000, 847,  '2026-01-01 00:00:00', '2026-03-31 23:59:59', 0),
                                                                                                                                                                           (2,  'TET2026',      'Khuyến mãi Tết Bính Ngọ - Giảm 30%',        'PERCENT',      30, 150000, 90000,  500,  498,  '2026-01-25 00:00:00', '2026-02-10 23:59:59', 0),
                                                                                                                                                                           (3,  'VADAY2026',    'Ngày Valentine - Giảm 50k',                  'FIXED_AMOUNT', 50000, 200000, NULL, 300,  287,  '2026-02-14 00:00:00', '2026-02-14 23:59:59', 0),
                                                                                                                                                                           (4,  'STUDENT15',    'Học sinh sinh viên giảm 15%',                'PERCENT',      15, 80000,  40000,  NULL, 1253, '2026-01-01 00:00:00', '2026-12-31 23:59:59', 1),
                                                                                                                                                                           (5,  'GOLD20',       'Thành viên GOLD giảm 20%',                   'PERCENT',      20, 100000, 60000,  NULL, 562,  '2026-01-01 00:00:00', '2026-12-31 23:59:59', 1),
                                                                                                                                                                           (6,  'PLATINUM25',   'Thành viên PLATINUM giảm 25%',               'PERCENT',      25, 100000, 80000,  NULL, 189,  '2026-01-01 00:00:00', '2026-12-31 23:59:59', 1),
                                                                                                                                                                           (7,  'MOMO30K',      'Thanh toán MoMo giảm 30k',                   'FIXED_AMOUNT', 30000, 150000, NULL, 2000, 1644, '2026-03-01 00:00:00', '2026-06-30 23:59:59', 1),
                                                                                                                                                                           (8,  'ZALO20K',      'Thanh toán ZaloPay giảm 20k',                'FIXED_AMOUNT', 20000, 100000, NULL, 3000, 2108, '2026-03-01 00:00:00', '2026-06-30 23:59:59', 1),
                                                                                                                                                                           (9,  'VNPAY15K',     'Thanh toán VNPay giảm 15k',                  'FIXED_AMOUNT', 15000, 80000,  NULL, 5000, 3267, '2026-01-01 00:00:00', '2026-12-31 23:59:59', 1),
                                                                                                                                                                           (10, 'BIRTHDAYFREE', 'Sinh nhật tặng 1 vé miễn phí (tối đa 150k)', 'FIXED_AMOUNT',150000, 150000, NULL, NULL, 43,  '2026-01-01 00:00:00', '2026-12-31 23:59:59', 1),
                                                                                                                                                                           (11, 'LADIES50K',    'Thứ Ba dành riêng phụ nữ giảm 50k',          'FIXED_AMOUNT', 50000, 100000, NULL, NULL, 788,  '2026-01-01 00:00:00', '2026-12-31 23:59:59', 1),
                                                                                                                                                                           (12, 'IMAX30K',      'Giảm 30k suất chiếu IMAX',                   'FIXED_AMOUNT', 30000, 145000, NULL, 1000, 421,  '2026-04-01 00:00:00', '2026-06-30 23:59:59', 1),
                                                                                                                                                                           (13, 'COMBO10',      'Mua combo tặng thêm 10% điểm thưởng',        'PERCENT',      10, 200000, 30000,  500,  156,  '2026-05-01 00:00:00', '2026-05-31 23:59:59', 1),
                                                                                                                                                                           (14, 'LABOURDAY',    'Ngày Quốc tế Lao động giảm 25%',             'PERCENT',      25, 100000, 70000,  800,  623,  '2026-05-01 00:00:00', '2026-05-04 23:59:59', 0),
                                                                                                                                                                           (15, 'SUMMER2026',   'Hè rực rỡ giảm 20% tất cả suất chiếu',       'PERCENT',      20, 80000,  60000,  NULL, 0,    '2026-06-01 00:00:00', '2026-08-31 23:59:59', 1),
                                                                                                                                                                           (16, 'NEWMEMBER',    'Thành viên mới giảm 50k đơn đầu tiên',       'FIXED_AMOUNT', 50000, 100000, NULL, NULL, 312,  '2026-01-01 00:00:00', '2026-12-31 23:59:59', 1),
                                                                                                                                                                           (17, '4DX50K',       'Giảm 50k suất chiếu 4DX',                    'FIXED_AMOUNT', 50000, 195000, NULL, 500,  178,  '2026-04-01 00:00:00', '2026-06-30 23:59:59', 1),
                                                                                                                                                                           (18, 'CGVAPP',       'Đặt vé qua App CGV giảm 10%',                'PERCENT',      10, 100000, 40000,  NULL, 2341, '2026-01-01 00:00:00', '2026-12-31 23:59:59', 1),
                                                                                                                                                                           (19, 'CHILDREN',     'Trẻ em dưới 3 tuổi miễn phí (tối đa 80k)',   'FIXED_AMOUNT', 80000, 80000,  NULL, NULL, 89,   '2026-01-01 00:00:00', '2026-12-31 23:59:59', 1),
                                                                                                                                                                           (20, 'FLASHSALE',    'Flash sale thứ 6 - Giảm 40%',                'PERCENT',      40, 100000, 100000, 200,  187,  '2026-05-15 10:00:00', '2026-05-15 12:00:00', 1);

-- ============================================================
-- 19. BOOKINGS (25 đặt vé)
-- ============================================================
INSERT INTO bookings (id, booking_code, user_id, showtime_id, subtotal_ticket, subtotal_food, discount_amount, final_amount, status, expires_at) VALUES
                                                                                                                                                     (1,  'CGV20260501001', 8,  1, 200000, 119000, 30000, 289000, 'SUCCESS',   '2026-05-14 20:25:00'),
                                                                                                                                                     (2,  'CGV20260501002', 10, 3, 345000, 169000, 50000, 464000, 'SUCCESS',   '2026-05-15 08:10:00'),
                                                                                                                                                     (3,  'CGV20260501003', 12, 5, 320000,  89000,     0, 409000, 'SUCCESS',   '2026-05-14 19:10:00'),
                                                                                                                                                     (4,  'CGV20260501004', 14, 5, 550000, 149000, 80000, 619000, 'SUCCESS',   '2026-05-14 21:40:00'),
                                                                                                                                                     (5,  'CGV20260501005', 9,  7, 190000,  89000, 20000, 259000, 'SUCCESS',   '2026-05-15 06:10:00'),
                                                                                                                                                     (6,  'CGV20260501006', 11,10, 390000, 169000,     0, 559000, 'SUCCESS',   '2026-05-14 18:10:00'),
                                                                                                                                                     (7,  'CGV20260501007', 15,10, 390000,  89000, 30000, 449000, 'SUCCESS',   '2026-05-14 19:10:00'),
                                                                                                                                                     (8,  'CGV20260501008', 17,15, 160000,      0,     0, 160000, 'SUCCESS',   '2026-05-14 22:10:00'),
                                                                                                                                                     (9,  'CGV20260501009', 19,18, 320000, 119000, 50000, 389000, 'SUCCESS',   '2026-05-15 07:10:00'),
                                                                                                                                                     (10, 'CGV20260501010', 21, 3, 230000,  55000,     0, 285000, 'SUCCESS',   '2026-05-15 10:10:00'),
                                                                                                                                                     (11, 'CGV20260501011', 23, 3, 115000,  89000, 15000, 189000, 'SUCCESS',   '2026-05-15 09:05:00'),
                                                                                                                                                     (12, 'CGV20260501012', 25, 6, 350000, 149000, 50000, 449000, 'SUCCESS',   '2026-05-14 20:05:00'),
                                                                                                                                                     (13, 'CGV20260501013', 8, 23, 330000, 119000, 30000, 419000, 'SUCCESS',   '2026-05-14 21:05:00'),
                                                                                                                                                     (14, 'CGV20260501014', 10, 6, 700000, 269000, 80000, 889000, 'SUCCESS',   '2026-05-14 21:10:00'),
                                                                                                                                                     (15, 'CGV20260501015', 12,13, 190000,  89000,     0, 279000, 'SUCCESS',   '2026-05-15 05:10:00'),
                                                                                                                                                     (16, 'CGV20260501016', 14,13, 575000, 149000, 50000, 674000, 'SUCCESS',   '2026-05-14 22:10:00'),
                                                                                                                                                     (17, 'CGV20260501017', 16,17, 220000,      0,     0, 220000, 'SUCCESS',   '2026-05-14 20:10:00'),
                                                                                                                                                     (18, 'CGV20260501018', 18,21, 170000,  89000, 20000, 239000, 'SUCCESS',   '2026-05-15 07:10:00'),
                                                                                                                                                     (19, 'CGV20260501019', 20,22, 230000, 119000,     0, 349000, 'SUCCESS',   '2026-05-14 19:10:00'),
                                                                                                                                                     (20, 'CGV20260501020', 22,25, 180000,  89000, 30000, 239000, 'SUCCESS',   '2026-05-15 06:10:00'),
                                                                                                                                                     (21, 'CGV20260501021', 24,27, 110000,  55000,     0, 165000, 'CANCELLED', '2026-05-15 08:10:00'),
                                                                                                                                                     (22, 'CGV20260501022', 26,28, 180000,  89000, 20000, 249000, 'SUCCESS',   '2026-05-15 09:05:00'),
                                                                                                                                                     (23, 'CGV20260501023', 28, 2, 190000, 119000,     0, 309000, 'PENDING',   '2026-05-15 13:15:00'),
                                                                                                                                                     (24, 'CGV20260501024', 29, 4, 115000,  89000, 30000, 174000, 'PENDING',   '2026-05-15 21:15:00'),
                                                                                                                                                     (25, 'CGV20260501025', 30, 8, 690000, 269000, 80000, 879000, 'SUCCESS',   '2026-05-14 22:05:00');

-- ============================================================
-- 20. BOOKING_DETAILS
-- ============================================================
INSERT INTO booking_details (id, booking_id, showtime_seat_id, ticket_price) VALUES
                                                                                 (1,  1, 1,  85000),
                                                                                 (2,  1, 2,  85000),
                                                                                 (3,  2, 9,  115000),
                                                                                 (4,  2, 10, 115000),
                                                                                 (5,  2, 11, 115000),
                                                                                 (6,  3, 17, 145000),
                                                                                 (7,  3, 18, 145000),
                                                                                 (8,  4, 21, 145000),
                                                                                 (9,  4, 19, 145000),
                                                                                 (10, 4, 20, 145000),
                                                                                 (11, 4, 22, 145000),
                                                                                 (12, 5, 23, 95000),
                                                                                 (13, 5, 24, 95000),
                                                                                 (14, 6, 27, 195000),
                                                                                 (15, 6, 28, 195000),
                                                                                 (16, 7, 29, 195000),
                                                                                 (17, 7, 30, 195000),
                                                                                 (18, 8, 31, 80000),
                                                                                 (19, 8, 32, 80000),
                                                                                 (20, 9, 34, 80000),
                                                                                 (21, 9, 35, 80000),
                                                                                 (22, 9, 36, 80000),
                                                                                 (23, 9, 37, 80000),
                                                                                 (24, 10,12, 115000),
                                                                                 (25, 10,14, 145000),
                                                                                 (26, 11, 5, 115000),
                                                                                 (27, 12,39, 275000),
                                                                                 (28, 13,38, 165000),
                                                                                 (29, 14,37, 225000),
                                                                                 (30, 14,22, 145000);

-- ============================================================
-- 21. PAYMENTS (25 giao dịch)
-- ============================================================
INSERT INTO payments (id, booking_id, provider, transaction_code, amount, status, paid_at) VALUES
                                                                                               (1,  1,  'MOMO',    'MM20260514001234', 289000, 'SUCCESS', '2026-05-14 20:17:00'),
                                                                                               (2,  2,  'ZALOPAY', 'ZP20260515001456', 464000, 'SUCCESS', '2026-05-15 08:03:00'),
                                                                                               (3,  3,  'VNPAY',   'VN20260514001678', 409000, 'SUCCESS', '2026-05-14 19:05:00'),
                                                                                               (4,  4,  'MOMO',    'MM20260514002345', 619000, 'SUCCESS', '2026-05-14 21:35:00'),
                                                                                               (5,  5,  'ZALOPAY', 'ZP20260515002567', 259000, 'SUCCESS', '2026-05-15 06:05:00'),
                                                                                               (6,  6,  'VNPAY',   'VN20260514003456', 559000, 'SUCCESS', '2026-05-14 18:05:00'),
                                                                                               (7,  7,  'MOMO',    'MM20260514003678', 449000, 'SUCCESS', '2026-05-14 19:05:00'),
                                                                                               (8,  8,  'CASH',    'CSH20260514004567',160000, 'SUCCESS', '2026-05-14 22:05:00'),
                                                                                               (9,  9,  'MOMO',    'MM20260515004789', 389000, 'SUCCESS', '2026-05-15 07:05:00'),
                                                                                               (10, 10, 'ZALOPAY', 'ZP20260515005678', 285000, 'SUCCESS', '2026-05-15 10:05:00'),
                                                                                               (11, 11, 'VNPAY',   'VN20260515005890', 189000, 'SUCCESS', '2026-05-15 09:02:00'),
                                                                                               (12, 12, 'MOMO',    'MM20260514005678', 449000, 'SUCCESS', '2026-05-14 20:02:00'),
                                                                                               (13, 13, 'ZALOPAY', 'ZP20260514006789', 419000, 'SUCCESS', '2026-05-14 21:02:00'),
                                                                                               (14, 14, 'STRIPE',  'ST20260514006890', 889000, 'SUCCESS', '2026-05-14 21:08:00'),
                                                                                               (15, 15, 'VNPAY',   'VN20260515007890', 279000, 'SUCCESS', '2026-05-15 05:05:00'),
                                                                                               (16, 16, 'MOMO',    'MM20260514007890', 674000, 'SUCCESS', '2026-05-14 22:05:00'),
                                                                                               (17, 17, 'CASH',    'CSH20260514008901',220000, 'SUCCESS', '2026-05-14 20:05:00'),
                                                                                               (18, 18, 'ZALOPAY', 'ZP20260515008901', 239000, 'SUCCESS', '2026-05-15 07:05:00'),
                                                                                               (19, 19, 'MOMO',    'MM20260514009012', 349000, 'SUCCESS', '2026-05-14 19:05:00'),
                                                                                               (20, 20, 'VNPAY',   'VN20260515009012', 239000, 'SUCCESS', '2026-05-15 06:05:00'),
                                                                                               (21, 21, 'MOMO',    'MM20260515010123', 165000, 'REFUNDED','2026-05-15 08:30:00'),
                                                                                               (22, 22, 'ZALOPAY', 'ZP20260515010234', 249000, 'SUCCESS', '2026-05-15 09:02:00'),
                                                                                               (23, 23, 'MOMO',    NULL,               309000, 'PENDING',  NULL),
                                                                                               (24, 24, 'VNPAY',   NULL,               174000, 'PENDING',  NULL),
                                                                                               (25, 25, 'STRIPE',  'ST20260514011234', 879000, 'SUCCESS', '2026-05-14 22:02:00');

-- ============================================================
-- 22. BOOKING_CONCESSIONS
-- ============================================================
INSERT INTO booking_concessions (id, booking_id, concession_id, quantity, unit_price) VALUES
                                                                                          (1,  1, 2, 1, 119000),
                                                                                          (2,  2, 4, 1, 169000),
                                                                                          (3,  3, 1, 1,  89000),
                                                                                          (4,  4, 3, 1, 149000),
                                                                                          (5,  5, 1, 1,  89000),
                                                                                          (6,  6, 4, 1, 169000),
                                                                                          (7,  7, 1, 1,  89000),
                                                                                          (8,  9, 5, 1, 269000),
                                                                                          (9,  10,9, 1,  55000),
                                                                                          (10, 11,1, 1,  89000),
                                                                                          (11, 12,3, 1, 149000),
                                                                                          (12, 13,2, 1, 119000),
                                                                                          (13, 14,5, 1, 269000),
                                                                                          (14, 15,1, 1,  89000),
                                                                                          (15, 16,3, 1, 149000),
                                                                                          (16, 18,1, 1,  89000),
                                                                                          (17, 19,2, 1, 119000),
                                                                                          (18, 20,1, 1,  89000),
                                                                                          (19, 22,1, 1,  89000),
                                                                                          (20, 25,5, 1, 269000);

-- ============================================================
-- 23. TICKETS (30 vé điện tử)
-- ============================================================
INSERT INTO tickets (id, booking_detail_id, ticket_code, qr_token, status, checked_in, checked_in_at) VALUES
                                                                                                          (1,  1,  'TK-2026-000001', 'qr_tok_a1b2c3d4e5f6001', 'USED',  1, '2026-05-15 08:55:00'),
                                                                                                          (2,  2,  'TK-2026-000002', 'qr_tok_a1b2c3d4e5f6002', 'USED',  1, '2026-05-15 08:56:00'),
                                                                                                          (3,  3,  'TK-2026-000003', 'qr_tok_a1b2c3d4e5f6003', 'USED',  1, '2026-05-15 17:55:00'),
                                                                                                          (4,  4,  'TK-2026-000004', 'qr_tok_a1b2c3d4e5f6004', 'USED',  1, '2026-05-15 17:56:00'),
                                                                                                          (5,  5,  'TK-2026-000005', 'qr_tok_a1b2c3d4e5f6005', 'USED',  1, '2026-05-15 17:57:00'),
                                                                                                          (6,  6,  'TK-2026-000006', 'qr_tok_a1b2c3d4e5f6006', 'USED',  1, '2026-05-15 10:25:00'),
                                                                                                          (7,  7,  'TK-2026-000007', 'qr_tok_a1b2c3d4e5f6007', 'USED',  1, '2026-05-15 10:26:00'),
                                                                                                          (8,  8,  'TK-2026-000008', 'qr_tok_a1b2c3d4e5f6008', 'USED',  1, '2026-05-15 10:24:00'),
                                                                                                          (9,  9,  'TK-2026-000009', 'qr_tok_a1b2c3d4e5f6009', 'USED',  1, '2026-05-15 21:25:00'),
                                                                                                          (10, 10, 'TK-2026-000010', 'qr_tok_a1b2c3d4e5f6010', 'USED',  1, '2026-05-15 10:23:00'),
                                                                                                          (11, 11, 'TK-2026-000011', 'qr_tok_a1b2c3d4e5f6011', 'USED',  1, '2026-05-15 10:22:00'),
                                                                                                          (12, 12, 'TK-2026-000012', 'qr_tok_a1b2c3d4e5f6012', 'USED',  1, '2026-05-15 10:52:00'),
                                                                                                          (13, 13, 'TK-2026-000013', 'qr_tok_a1b2c3d4e5f6013', 'USED',  1, '2026-05-15 10:53:00'),
                                                                                                          (14, 14, 'TK-2026-000014', 'qr_tok_a1b2c3d4e5f6014', 'USED',  1, '2026-05-15 09:53:00'),
                                                                                                          (15, 15, 'TK-2026-000015', 'qr_tok_a1b2c3d4e5f6015', 'USED',  1, '2026-05-15 09:54:00'),
                                                                                                          (16, 16, 'TK-2026-000016', 'qr_tok_a1b2c3d4e5f6016', 'USED',  1, '2026-05-15 13:52:00'),
                                                                                                          (17, 17, 'TK-2026-000017', 'qr_tok_a1b2c3d4e5f6017', 'USED',  1, '2026-05-15 13:53:00'),
                                                                                                          (18, 18, 'TK-2026-000018', 'qr_tok_a1b2c3d4e5f6018', 'USED',  1, '2026-05-15 08:53:00'),
                                                                                                          (19, 19, 'TK-2026-000019', 'qr_tok_a1b2c3d4e5f6019', 'USED',  1, '2026-05-15 08:54:00'),
                                                                                                          (20, 20, 'TK-2026-000020', 'qr_tok_a1b2c3d4e5f6020', 'USED',  1, '2026-05-15 08:52:00'),
                                                                                                          (21, 21, 'TK-2026-000021', 'qr_tok_a1b2c3d4e5f6021', 'USED',  1, '2026-05-15 08:51:00'),
                                                                                                          (22, 22, 'TK-2026-000022', 'qr_tok_a1b2c3d4e5f6022', 'USED',  1, '2026-05-15 08:50:00'),
                                                                                                          (23, 23, 'TK-2026-000023', 'qr_tok_a1b2c3d4e5f6023', 'USED',  1, '2026-05-15 08:55:00'),
                                                                                                          (24, 24, 'TK-2026-000024', 'qr_tok_a1b2c3d4e5f6024', 'VALID', 0, NULL),
                                                                                                          (25, 25, 'TK-2026-000025', 'qr_tok_a1b2c3d4e5f6025', 'VALID', 0, NULL),
                                                                                                          (26, 26, 'TK-2026-000026', 'qr_tok_a1b2c3d4e5f6026', 'VALID', 0, NULL),
                                                                                                          (27, 27, 'TK-2026-000027', 'qr_tok_a1b2c3d4e5f6027', 'USED',  1, '2026-05-15 10:20:00'),
                                                                                                          (28, 28, 'TK-2026-000028', 'qr_tok_a1b2c3d4e5f6028', 'USED',  1, '2026-05-15 19:25:00'),
                                                                                                          (29, 29, 'TK-2026-000029', 'qr_tok_a1b2c3d4e5f6029', 'VALID', 0, NULL),
                                                                                                          (30, 30, 'TK-2026-000030', 'qr_tok_a1b2c3d4e5f6030', 'VALID', 0, NULL);

-- ============================================================
-- 24. TICKET_SCANS (20 bản ghi quét vé)
-- ============================================================
INSERT INTO ticket_scans (id, ticket_id, staff_id, action, gate, note) VALUES
                                                                           (1,  1,  4, 'SCAN',             'Cổng A', NULL),
                                                                           (2,  2,  4, 'SCAN',             'Cổng A', NULL),
                                                                           (3,  3,  5, 'SCAN',             'Cổng B', NULL),
                                                                           (4,  4,  5, 'SCAN',             'Cổng B', NULL),
                                                                           (5,  5,  5, 'SCAN',             'Cổng B', NULL),
                                                                           (6,  6,  4, 'SCAN',             'Cổng A', NULL),
                                                                           (7,  7,  4, 'SCAN',             'Cổng A', NULL),
                                                                           (8,  8,  4, 'SCAN',             'Cổng A', NULL),
                                                                           (9,  9,  6, 'SCAN',             'Cổng C', NULL),
                                                                           (10, 10, 4, 'SCAN',             'Cổng A', NULL),
                                                                           (11, 11, 4, 'SCAN',             'Cổng A', NULL),
                                                                           (12, 12, 5, 'SCAN',             'Cổng B', NULL),
                                                                           (13, 13, 5, 'SCAN',             'Cổng B', NULL),
                                                                           (14, 14, 6, 'SCAN',             'Cổng C', NULL),
                                                                           (15, 15, 6, 'SCAN',             'Cổng C', NULL),
                                                                           (16, 16, 5, 'SCAN',             'Cổng B', NULL),
                                                                           (17, 17, 5, 'SCAN',             'Cổng B', NULL),
                                                                           (18, 18, 4, 'SCAN',             'Cổng A', NULL),
                                                                           (19, 27, 6, 'SCAN',             'Cổng C', NULL),
                                                                           (20, 28, 5, 'MANUAL_VALIDATE',  'Cổng B', 'Màn hình mờ, nhập thủ công');

-- ============================================================
-- 25. PROMOTION_USAGES
-- ============================================================
INSERT INTO promotion_usages (id, promotion_id, user_id, booking_id, used_at) VALUES
                                                                                  (1,  7,  8,  1,  '2026-05-14 20:15:00'),
                                                                                  (2,  6,  10, 2,  '2026-05-15 08:00:00'),
                                                                                  (3,  10, 14, 4,  '2026-05-14 21:30:00'),
                                                                                  (4,  8,  9,  5,  '2026-05-15 06:00:00'),
                                                                                  (5,  17, 15, 7,  '2026-05-14 19:00:00'),
                                                                                  (6,  9,  19, 9,  '2026-05-15 07:00:00'),
                                                                                  (7,  12, 23, 11, '2026-05-15 09:00:00'),
                                                                                  (8,  7,  25, 12, '2026-05-14 20:00:00'),
                                                                                  (9,  7,  8,  13, '2026-05-14 21:00:00'),
                                                                                  (10, 6,  10, 14, '2026-05-14 21:05:00'),
                                                                                  (11, 5,  12, 15, '2026-05-15 05:00:00'),
                                                                                  (12, 16, 14, 16, '2026-05-14 22:00:00'),
                                                                                  (13, 9,  18, 18, '2026-05-15 07:00:00'),
                                                                                  (14, 8,  20, 20, '2026-05-15 06:00:00'),
                                                                                  (15, 20, 30, 25, '2026-05-14 22:00:00');

-- ============================================================
-- 26. REVIEWS (25 đánh giá phim)
-- ============================================================
INSERT INTO reviews (id, user_id, movie_id, rating, comment, is_spoiler) VALUES
                                                                             (1,  8,  17, 9, 'Phim xuất sắc! Michael B. Jordan đóng xuất thần, âm nhạc blues cực hay. Một trong những phim hay nhất 2026.', 0),
                                                                             (2,  10, 3,  8, 'Màn trình diễn stunts đỉnh cao của Tom Cruise. Dài nhưng không chán. Cảnh máy bay ấn tượng nhất từ trước đến nay.', 0),
                                                                             (3,  12, 6,  9, 'MCU đã trở lại đúng nghĩa! RDJ xuất hiện không ngờ, cốt truyện chặt chẽ. Xứng đáng điểm 9.', 1),
                                                                             (4,  14, 9,  10,'Tuyệt tác của điện ảnh Trung Quốc! Hoạt hình đẹp không kém Pixar, cảm xúc ngập tràn. Phim hay nhất của tôi năm 2025.', 0),
                                                                             (5,  9,  14, 8, 'Phim kinh dị Việt Nam tốt nhất từ trước đến nay. Bầu không khí đáng sợ, diễn xuất tự nhiên.', 0),
                                                                             (6,  11, 13, 7, 'Phim hành động Việt Nam khá ổn. Thái Hòa hài hước như thường lệ. Nhược điểm là kịch bản đôi chỗ thiếu chặt chẽ.', 0),
                                                                             (7,  15, 18, 6, 'Phần này kém hơn các phần trước. Ý tưởng không còn mới, nhưng vẫn đủ để giải trí.', 0),
                                                                             (8,  17, 25, 9, 'Chiến tranh không phải anh hùng hay phản diện. Phim quay theo phong cách tài liệu rất ấn tượng.', 0),
                                                                             (9,  20, 16, 6, 'Con nít thích lắm, người lớn thì... ok thôi. Không bằng phần gốc.', 0),
                                                                             (10, 23, 5,  8, 'Bộ Tứ Marvel hay hơn mong đợi! Pedro Pascal và Vanessa Kirby có chemistry tốt.', 0),
                                                                             (11, 25, 7,  9, 'Ariana Grande hát live tuyệt vời! Cảnh cuối khiến tôi khóc. Worthy sequel.', 0),
                                                                             (12, 26, 8,  8, 'Avatar 3 đẹp như tranh vẽ, nhưng cốt truyện vẫn đơn giản. Xem 3D là must.', 0),
                                                                             (13, 8,  2,  7, 'Thunderbolts khá bất ngờ theo hướng tốt. Florence Pugh chứng tỏ đây là thời của cô ấy.', 0),
                                                                             (14, 10, 4,  7, 'Jurassic World Rebirth tươi mát hơn phần trước. Scarlett Johansson rất hợp vai.', 0),
                                                                             (15, 12, 12, 8, 'Superman mới của DC khởi đầu đáng hứa hẹn. David Corenswet có ánh mắt của Superman thật sự.', 0),
                                                                             (16, 14, 1,  6, 'Captain America phần này hơi bị chính trị hóa quá. Nhưng Harrison Ford là điểm sáng.', 0),
                                                                             (17, 16, 10, 9, 'Paddington 3 xúc động và dễ thương như những phần trước. Phim hay cho cả gia đình.', 0),
                                                                             (18, 18, 15, 7, 'Novocaine ý tưởng độc đáo. Jack Quaid vừa hài vừa bạo lực theo cách thú vị.', 0),
                                                                             (19, 19, 20, 8, 'Thám Tử Kiều là bộ phim Việt Nam chất lượng cao, Lan Phương diễn xuất đỉnh. Mong có phần 2.', 0),
                                                                             (20, 22, 23, 8, 'Hành Trình Rồng Vàng là bước tiến lớn của hoạt hình Việt Nam. Hình ảnh đẹp, nhạc hay.', 0),
                                                                             (21, 24, 17, 8, 'Sinners có thể là phim hay nhất 2026 tính đến giờ. Ryan Coogler làm được điều không tưởng.', 0),
                                                                             (22, 27, 25, 10,'Warfare là kiệt tác của thể loại phim chiến tranh hiện đại. Không có anh hùng hay phản diện, chỉ có con người.', 0),
                                                                             (23, 29, 16, 5, 'Minecraft Movie hơi gượng gạo khi chuyển thể, nhưng Jack Black rất vui. Trẻ con sẽ thích.', 0),
                                                                             (24, 30, 14, 9, 'Quỷ Cẩu đáng sợ theo kiểu đặc trưng Việt Nam. Cảm ơn đạo diễn đã làm phim kinh dị đúng nghĩa.', 0),
                                                                             (25, 11, 9,  9, 'Ne Zha 2 vượt xa kỳ vọng. Nhân vật phát triển tốt, cảnh hành động mãn nhãn.', 0);

-- ============================================================
-- 27. NOTIFICATIONS (25 thông báo)
-- ============================================================
INSERT INTO notifications (id, user_id, title, message, type, is_read) VALUES
                                                                           (1,  8,  'Đặt vé thành công', 'Vé xem Final Destination: Bloodlines lúc 09:00 ngày 15/05/2026 đã được xác nhận. Mã đặt vé: CGV20260501001', 'BOOKING',   1),
                                                                           (2,  10, 'Đặt vé thành công', 'Vé xem Final Destination: Bloodlines lúc 18:00 ngày 15/05/2026 đã được xác nhận. Mã đặt vé: CGV20260501002', 'BOOKING',   1),
                                                                           (3,  8,  'Flash Sale hôm nay!','⚡ FLASH SALE thứ 6: Giảm 40% tất cả vé từ 10:00 - 12:00 hôm nay. Dùng mã FLASHSALE ngay!', 'PROMOTION', 0),
                                                                           (4,  9,  'Đặt vé thành công', 'Vé xem Sinners lúc 11:00 ngày 15/05/2026 đã được xác nhận. Mã đặt vé: CGV20260501005', 'BOOKING',   1),
                                                                           (5,  10, 'Tích điểm thưởng',  'Bạn vừa nhận được 464 điểm thưởng từ đơn hàng CGV20260501002. Tổng điểm hiện tại: 2800', 'SYSTEM',    0),
                                                                           (6,  14, 'Thăng hạng PLATINUM!','🏆 Chúc mừng! Bạn đã đạt hạng PLATINUM. Tận hưởng ưu đãi 25% và nhiều đặc quyền độc quyền.', 'SYSTEM',    0),
                                                                           (7,  12, 'Nhắc nhở suất chiếu','⏰ Nhắc nhở: Phim Final Destination của bạn bắt đầu lúc 10:30 hôm nay. Còn 2 giờ nữa!', 'REMINDER',  1),
                                                                           (8,  15, 'Đặt vé thành công', 'Vé xem A Minecraft Movie 4DX đã xác nhận. Mã: CGV20260501007', 'BOOKING',   1),
                                                                           (9,  19, 'Chào mừng thành viên mới!','🎉 Chào mừng bạn đến với CinePlex! Dùng mã NEWMEMBER để giảm 50k cho đơn hàng đầu tiên.', 'PROMOTION', 0),
                                                                           (10, 21, 'Khuyến mãi Ladies Tuesday','💜 Thứ Ba này - Dành riêng cho phụ nữ: Giảm 50k mỗi vé. Áp dụng mã LADIES50K.', 'PROMOTION', 0),
                                                                           (11, 25, 'Vé IMAX giảm giá',  '🎬 Tháng 5 này: Giảm 30k cho mọi suất chiếu IMAX. Mã: IMAX30K. Hạn dùng 30/06/2026.', 'PROMOTION', 0),
                                                                           (12, 8,  'Nhắc nhở suất chiếu','⏰ Phim Sinners của bạn lúc 19:30 tại CGV - Còn 3 giờ. Đừng quên đến sớm!', 'REMINDER',  0),
                                                                           (13, 23, 'Tích điểm',         'Bạn nhận được 189 điểm từ đơn CGV20260501011. Điểm hiện tại: 1100', 'SYSTEM',    1),
                                                                           (14, 10, 'Phim mới sắp chiếu','🔥 How to Train Your Dragon (Live-Action) sẽ ra mắt 13/06/2026. Đặt vé sớm để có ghế tốt!', 'SYSTEM',    0),
                                                                           (15, 20, 'Nhắc nhở điểm hết hạn','⚠️ 200 điểm của bạn sẽ hết hạn vào 31/06/2026. Sử dụng ngay kẻo mất!', 'SYSTEM',    0),
                                                                           (16, 30, 'Đặt vé thành công', 'Vé xem Sinners IMAX đã xác nhận. Mã: CGV20260501025', 'BOOKING',   1),
                                                                           (17, 28, 'Đặt vé đang chờ xử lý','⏳ Đơn hàng CGV20260501023 đang chờ thanh toán. Vui lòng hoàn tất trong 10 phút.', 'BOOKING',   0),
                                                                           (18, 24, 'Đặt vé bị hủy',    '❌ Đơn hàng CGV20260501021 đã bị hủy do hết thời gian thanh toán. Vui lòng đặt lại.', 'BOOKING',   0),
                                                                           (19, 9,  'Tích điểm thưởng', 'Bạn nhận được 259 điểm từ đơn CGV20260501005. Tổng điểm: 380', 'SYSTEM',    1),
                                                                           (20, 11, 'Combo bắp nước ưu đãi','🍿 Mua 2 combo tiết kiệm 20% trong tháng 5! Áp dụng tại quầy hoặc đặt trước qua app.', 'PROMOTION', 0),
                                                                           (21, 22, 'Đặt vé thành công', 'Vé xem A Minecraft Movie đã xác nhận. Mã: CGV20260501020', 'BOOKING',   1),
                                                                           (22, 26, 'Đặt vé thành công', 'Vé xem Warfare đã xác nhận. Mã: CGV20260501022', 'BOOKING',   1),
                                                                           (23, 17, 'Phim Việt hot!',    '🇻🇳 Thám Tử Kiều đang hot tại rạp. Đặt vé ngay trước khi hết chỗ!', 'PROMOTION', 0),
                                                                           (24, 16, 'Đặt vé thành công', 'Vé xem Hành Trình Rồng Vàng đã xác nhận. Mã: CGV20260501017', 'BOOKING',   1),
                                                                           (25, 29, 'Đặt vé đang chờ',  '⏳ Đơn hàng CGV20260501024 đang chờ thanh toán. Còn 8 phút.', 'BOOKING',   0);

-- ============================================================
-- 28. POINT_LOGS (20 lịch sử điểm)
-- ============================================================
INSERT INTO point_logs (id, user_id, booking_id, change_amount, action_type, reason) VALUES
                                                                                         (1,  8,  1,  289,  'EARN',   'Tích điểm từ đặt vé CGV20260501001'),
                                                                                         (2,  10, 2,  464,  'EARN',   'Tích điểm từ đặt vé CGV20260501002'),
                                                                                         (3,  12, 3,  409,  'EARN',   'Tích điểm từ đặt vé CGV20260501003'),
                                                                                         (4,  14, 4,  619,  'EARN',   'Tích điểm từ đặt vé CGV20260501004'),
                                                                                         (5,  9,  5,  259,  'EARN',   'Tích điểm từ đặt vé CGV20260501005'),
                                                                                         (6,  11, 6,  559,  'EARN',   'Tích điểm từ đặt vé CGV20260501006'),
                                                                                         (7,  15, 7,  449,  'EARN',   'Tích điểm từ đặt vé CGV20260501007'),
                                                                                         (8,  17, 8,  160,  'EARN',   'Tích điểm từ đặt vé CGV20260501008'),
                                                                                         (9,  19, 9,  389,  'EARN',   'Tích điểm từ đặt vé CGV20260501009'),
                                                                                         (10, 21, 10, 285,  'EARN',   'Tích điểm từ đặt vé CGV20260501010'),
                                                                                         (11, 23, 11, 189,  'EARN',   'Tích điểm từ đặt vé CGV20260501011'),
                                                                                         (12, 25, 12, 449,  'EARN',   'Tích điểm từ đặt vé CGV20260501012'),
                                                                                         (13, 8,  13, 419,  'EARN',   'Tích điểm từ đặt vé CGV20260501013'),
                                                                                         (14, 10, 14, 889,  'EARN',   'Tích điểm từ đặt vé CGV20260501014'),
                                                                                         (15, 10, NULL,-500,'SPEND',  'Đổi điểm lấy vé ưu đãi'),
                                                                                         (16, 14, NULL,300, 'REFUND', 'Hoàn điểm từ đơn hủy'),
                                                                                         (17, 20, 19, 349,  'EARN',   'Tích điểm từ đặt vé CGV20260501019'),
                                                                                         (18, 22, 20, 239,  'EARN',   'Tích điểm từ đặt vé CGV20260501020'),
                                                                                         (19, 26, 22, 249,  'EARN',   'Tích điểm từ đặt vé CGV20260501022'),
                                                                                         (20, 30, 25, 879,  'EARN',   'Tích điểm từ đặt vé CGV20260501025');

-- ============================================================
-- 29. NEWS_POSTS (20 bài viết)
-- ============================================================
INSERT INTO news_posts (id, title, slug, summary, content, category, author_id, view_count, is_published) VALUES
                                                                                                              (1,  'Review: Sinners (2026) – Ryan Coogler làm được điều không thể',
                                                                                                               'review-sinners-2026',
                                                                                                               'Sinners không chỉ là phim kinh dị – đây là kiệt tác điện ảnh về âm nhạc, chủng tộc và bản sắc người Mỹ gốc Phi.',
                                                                                                               'Sinners là bộ phim táo bạo nhất trong sự nghiệp của Ryan Coogler...', 'REVIEW', 7, 24500, 1),
                                                                                                              (2,  'Warfare – Khi chiến tranh không có anh hùng',
                                                                                                               'review-warfare-2026',
                                                                                                               'Alex Garland tiếp tục phong cách tối giản nhưng gây ám ảnh với Warfare.',
                                                                                                               'Warfare không phải phim hành động theo nghĩa thông thường...', 'REVIEW', 7, 18200, 1),
                                                                                                              (3,  'Avengers: Doomsday – Điểm lại những gì xảy ra',
                                                                                                               'lich-su-avengers-doomsday',
                                                                                                               'Cần ôn lại gì trước khi xem bom tấn Marvel cuối năm 2025?',
                                                                                                               'Sau nhiều năm xây dựng, MCU đã có câu trả lời...', 'NEWS', 7, 45600, 1),
                                                                                                              (4,  'Ne Zha 2 phá vỡ kỷ lục doanh thu phim hoạt hình toàn cầu',
                                                                                                               'ne-zha-2-ky-luc-doanh-thu',
                                                                                                               'Phim hoạt hình Trung Quốc lập kỷ lục lịch sử với doanh thu toàn cầu vượt 2 tỷ USD.',
                                                                                                               'Kỷ lục mới của điện ảnh Trung Quốc...', 'NEWS', 7, 67800, 1),
                                                                                                              (5,  'Top 10 Phim Việt Nam Hay Nhất Nửa Đầu 2026',
                                                                                                               'top-phim-viet-hay-2026',
                                                                                                               'Từ kinh dị đến hành động, điện ảnh Việt đang có bước phát triển vượt bậc.',
                                                                                                               'Năm 2026, điện ảnh Việt ghi dấu nhiều thành tựu...', 'NEWS', 7, 34500, 1),
                                                                                                              (6,  'Hướng Dẫn Đặt Vé CGV Online – Mẹo Chọn Ghế Đẹp',
                                                                                                               'huong-dan-dat-ve-cgv-online',
                                                                                                               'Hướng dẫn chi tiết đặt vé CGV trực tuyến, bí kíp chọn ghế ngon nhất.',
                                                                                                               'Đặt vé trực tuyến ngày càng phổ biến...', 'GUIDE', 7, 12300, 1),
                                                                                                              (7,  'Lịch Chiếu Phim Tháng 5/2026 – Không Bỏ Phim Nào',
                                                                                                               'lich-chieu-phim-thang-5-2026',
                                                                                                               'Tổng hợp tất cả phim đang chiếu và sắp chiếu tháng 5/2026.',
                                                                                                               'Tháng 5/2026 hứa hẹn nhiều bộ phim chất lượng...', 'NEWS', 7, 28900, 1),
                                                                                                              (8,  'Review: Final Destination Bloodlines – Thần Chết Có Lý Do Trở Lại',
                                                                                                               'review-final-destination-bloodlines',
                                                                                                               'Phần thứ 6 của series kinh dị huyền thoại có đủ để thỏa mãn fan?',
                                                                                                               'Final Destination Bloodlines mang về đúng cảm giác hồi hộp...', 'REVIEW', 7, 19800, 1),
                                                                                                              (9,  'Phim Nào Đang Hot Nhất Tháng 5/2026?',
                                                                                                               'phim-hot-thang-5-2026',
                                                                                                               'Sinners, Final Destination và A Minecraft Movie đang cạnh tranh phòng vé tháng 5.',
                                                                                                               'Cuộc chiến phòng vé tháng 5 năm nay thực sự gay cấn...', 'NEWS', 7, 41200, 1),
                                                                                                              (10, 'Lotte Cinema mở rộng thêm 5 chi nhánh mới năm 2026',
                                                                                                               'lotte-cinema-mo-rong-2026',
                                                                                                               'Lotte Cinema công bố kế hoạch mở thêm 5 rạp mới tại Hà Nội và TP.HCM.',
                                                                                                               'Lotte Cinema tiếp tục chiến lược mở rộng tại Việt Nam...', 'NEWS', 7, 8700, 1),
                                                                                                              (11, 'Ballerina – Spin-off John Wick với Ana de Armas',
                                                                                                               'preview-ballerina-2026',
                                                                                                               'Ana de Armas trở lại trong vai nữ sát thủ Raven, tiếp nối vũ trụ John Wick.',
                                                                                                               'Ballerina được kỳ vọng mang lại làn gió mới cho franchise...', 'NEWS', 7, 22400, 1),
                                                                                                              (12, 'F1 The Movie – Khi Brad Pitt Lái Xe Đua Thật',
                                                                                                               'preview-f1-movie-2026',
                                                                                                               'Joseph Kosinski đưa máy quay vào đường đua F1 thật để quay phim với Brad Pitt.',
                                                                                                               'F1 The Movie hứa hẹn trải nghiệm chân thực nhất từ trước đến nay...', 'NEWS', 7, 31500, 1),
                                                                                                              (13, 'How to Train Your Dragon Live-Action – Toothless trở lại',
                                                                                                               'preview-httyd-live-action-2026',
                                                                                                               'Dean DeBlois tự chuyển thể tác phẩm hoạt hình của mình thành phim người thật.',
                                                                                                               'Câu hỏi lớn nhất là liệu Toothless có giữ được sức hút...', 'NEWS', 7, 26700, 1),
                                                                                                              (14, 'Review: A Minecraft Movie – Bắp Rang Và Niềm Vui',
                                                                                                               'review-minecraft-movie',
                                                                                                               'A Minecraft Movie không hoàn hảo nhưng là bữa tiệc giải trí đáng đồng tiền.',
                                                                                                               'Ai đến rạp xem Minecraft đều nhận ra...', 'REVIEW', 7, 15300, 1),
                                                                                                              (15, 'Mẹo Tiết Kiệm Khi Đi Xem Phim 2026',
                                                                                                               'meo-tiet-kiem-xem-phim-2026',
                                                                                                               '10 cách tiết kiệm chi phí xem phim mà vẫn có trải nghiệm tốt nhất.',
                                                                                                               'Giá vé phim ngày càng tăng nhưng đây là cách...', 'GUIDE', 7, 19400, 1),
                                                                                                              (16, 'Trải Nghiệm IMAX vs 4DX – Nên Chọn Cái Nào?',
                                                                                                               'imax-vs-4dx-nen-chon-gi',
                                                                                                               'So sánh chi tiết hai công nghệ chiếu phim cao cấp để bạn chọn đúng.',
                                                                                                               'IMAX và 4DX đều là trải nghiệm cao cấp, nhưng rất khác nhau...', 'GUIDE', 7, 27600, 1),
                                                                                                              (17, 'Điện Ảnh Việt Nam 2026 – Năm Bứt Phá',
                                                                                                               'dien-anh-viet-nam-2026',
                                                                                                               'Nhìn lại thành tựu điện ảnh Việt Nam nửa đầu năm 2026 và triển vọng phía trước.',
                                                                                                               'Năm 2026, điện ảnh Việt thực sự có những bước tiến...', 'NEWS', 7, 14200, 1),
                                                                                                              (18, 'Wicked: For Good – Kết Thúc Ngọt Ngào Của Hai Phù Thủy',
                                                                                                               'review-wicked-for-good',
                                                                                                               'Phần 2 của Wicked mang đến kết thúc cảm xúc cho câu chuyện của Elphaba và Glinda.',
                                                                                                               'Wicked: For Good là bữa tiệc âm nhạc và cảm xúc...', 'REVIEW', 7, 33800, 1),
                                                                                                              (19, 'Superman 2025 – Khởi Đầu Mới Cho DCU',
                                                                                                               'review-superman-2025',
                                                                                                               'James Gunn thành công đặt nền móng cho Vũ trụ DC mới với Superman.',
                                                                                                               'Sau nhiều lần thất bại, DC cuối cùng có Superman đúng nghĩa...', 'REVIEW', 7, 29100, 1),
                                                                                                              (20, 'Hành Trình Rồng Vàng – Kỳ Tích Hoạt Hình Việt',
                                                                                                               'review-hanh-trinh-rong-vang',
                                                                                                               'Phim hoạt hình Việt Nam đầu tiên sử dụng hoàn toàn công nghệ 3D tiên tiến.',
                                                                                                               'Hành Trình Rồng Vàng là cột mốc của hoạt hình Việt...', 'REVIEW', 7, 11500, 1);

-- ============================================================
-- 30. AUDIT_LOGS (20 bản ghi)
-- ============================================================
INSERT INTO audit_logs (id, user_id, action, entity_name, entity_id, ip_address) VALUES
                                                                                     (1,  1, 'CREATE', 'movies',     1,  '192.168.1.100'),
                                                                                     (2,  1, 'CREATE', 'movies',     2,  '192.168.1.100'),
                                                                                     (3,  2, 'UPDATE', 'showtimes',  1,  '103.56.78.90'),
                                                                                     (4,  2, 'CREATE', 'showtimes',  5,  '103.56.78.90'),
                                                                                     (5,  3, 'UPDATE', 'showtimes',  9,  '113.161.45.67'),
                                                                                     (6,  1, 'UPDATE', 'movies',     17, '192.168.1.100'),
                                                                                     (7,  2, 'CREATE', 'promotions', 20, '103.56.78.90'),
                                                                                     (8,  4, 'UPDATE', 'tickets',    1,  '171.244.56.78'),
                                                                                     (9,  4, 'UPDATE', 'tickets',    2,  '171.244.56.78'),
                                                                                     (10, 5, 'UPDATE', 'tickets',    3,  '118.70.89.12'),
                                                                                     (11, 5, 'UPDATE', 'tickets',    4,  '118.70.89.12'),
                                                                                     (12, 6, 'UPDATE', 'tickets',    9,  '222.252.34.56'),
                                                                                     (13, 2, 'UPDATE', 'bookings',   21, '103.56.78.90'),
                                                                                     (14, 1, 'CREATE', 'promotions', 15, '192.168.1.100'),
                                                                                     (15, 1, 'UPDATE', 'cinemas',    3,  '192.168.1.100'),
                                                                                     (16, 3, 'CREATE', 'showtimes',  23, '113.161.45.67'),
                                                                                     (17, 1, 'DELETE', 'news_posts', 99, '192.168.1.100'),
                                                                                     (18, 2, 'UPDATE', 'movies',     23, '103.56.78.90'),
                                                                                     (19, 1, 'CREATE', 'movies',     25, '192.168.1.100'),
                                                                                     (20, 2, 'UPDATE', 'halls',      3,  '103.56.78.90');

-- ============================================================
-- 31. REFRESH_TOKENS (20 token)
-- ============================================================
INSERT INTO refresh_tokens (id, user_id, token_hash, device_info, ip_address, expires_at) VALUES
                                                                                              (1,  8,  'hash_tok_001abcdef1234', 'iPhone 16 Pro / iOS 18.3',       '14.161.45.67',  '2026-06-14 00:00:00'),
                                                                                              (2,  9,  'hash_tok_002bcdef2345',  'Samsung Galaxy S25 / Android 15', '118.69.78.90',  '2026-06-15 00:00:00'),
                                                                                              (3,  10, 'hash_tok_003cdef34567',  'Chrome 124 / Windows 11',         '103.56.78.90',  '2026-06-13 00:00:00'),
                                                                                              (4,  11, 'hash_tok_004def456789',  'Safari / macOS Sequoia',          '27.79.89.12',   '2026-06-15 00:00:00'),
                                                                                              (5,  12, 'hash_tok_005ef5678901',  'Firefox 126 / Ubuntu 24.04',      '171.244.56.78', '2026-06-12 00:00:00'),
                                                                                              (6,  14, 'hash_tok_006f6789012a',  'Chrome 124 / macOS Sequoia',      '113.161.45.67', '2026-06-11 00:00:00'),
                                                                                              (7,  15, 'hash_tok_007g7890123b',  'iPhone 15 / iOS 18.2',            '222.252.34.56', '2026-06-15 00:00:00'),
                                                                                              (8,  17, 'hash_tok_008h8901234c',  'Edge 124 / Windows 11',           '14.162.67.89',  '2026-06-14 00:00:00'),
                                                                                              (9,  19, 'hash_tok_009i9012345d',  'Pixel 9 / Android 15',            '118.70.89.12',  '2026-06-15 00:00:00'),
                                                                                              (10, 20, 'hash_tok_010j0123456e',  'Chrome 124 / Windows 10',         '42.112.34.56',  '2026-06-09 00:00:00'),
                                                                                              (11, 21, 'hash_tok_011k1234567f',  'iPhone 16 / iOS 18.3',            '14.161.56.78',  '2026-06-14 00:00:00'),
                                                                                              (12, 22, 'hash_tok_012l23456780',  'Samsung S25 Ultra / Android 15',  '113.162.45.67', '2026-06-13 00:00:00'),
                                                                                              (13, 23, 'hash_tok_013m3456789g',  'Chrome / Windows 11',             '171.245.67.89', '2026-06-12 00:00:00'),
                                                                                              (14, 25, 'hash_tok_014n45678901',  'Safari / iPhone 15 Pro',          '27.80.90.12',   '2026-06-14 00:00:00'),
                                                                                              (15, 27, 'hash_tok_015o56789012',  'Firefox / Linux',                 '118.71.78.90',  '2026-06-11 00:00:00'),
                                                                                              (16, 28, 'hash_tok_016p67890123',  'Chrome / Android 15',             '222.253.45.67', '2026-06-15 00:00:00'),
                                                                                              (17, 29, 'hash_tok_017q78901234',  'Edge / Windows 11',               '103.57.89.12',  '2026-06-14 00:00:00'),
                                                                                              (18, 30, 'hash_tok_018r89012345',  'iPhone 16 Pro Max / iOS 18.3',    '14.163.67.89',  '2026-06-15 00:00:00'),
                                                                                              (19, 2,  'hash_tok_019s90123456',  'Chrome / macOS Sonoma',           '192.168.1.101', '2026-06-14 00:00:00'),
                                                                                              (20, 3,  'hash_tok_020t01234567',  'Safari / macOS Sequoia',          '192.168.1.102', '2026-06-13 00:00:00');

SET FOREIGN_KEY_CHECKS = 1;

-- ============================================================
-- TỔNG KẾT SỐ DÒNG DỮ LIỆU
-- ============================================================
-- roles:               5  dòng
-- permissions:        15  dòng
-- role_permissions:   25  dòng
-- users:              30  dòng
-- loyalty_points:     20  dòng
-- genres:             14  dòng
-- movies:             25  dòng
-- movie_genres:       50  dòng
-- cinemas:             5  dòng
-- cinema_branches:    20  dòng
-- halls:              25  dòng
-- seat_types:          4  dòng
-- seats:              40  dòng
-- price_configs:      20  dòng
-- showtimes:          30  dòng
-- showtime_seats:     40  dòng
-- concessions:        20  dòng
-- promotions:         20  dòng
-- bookings:           25  dòng
-- booking_details:    30  dòng
-- payments:           25  dòng
-- booking_concessions:20  dòng
-- tickets:            30  dòng
-- ticket_scans:       20  dòng
-- promotion_usages:   15  dòng
-- reviews:            25  dòng
-- notifications:      25  dòng
-- point_logs:         20  dòng
-- news_posts:         20  dòng
-- audit_logs:         20  dòng
-- refresh_tokens:     20  dòng
-- ============================================================