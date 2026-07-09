import random
import datetime

def generate():
    sql = []
    sql.append("-- ============================================================")
    sql.append("-- 🎬 MOVIE BACKEND SERVICE - INITIAL DATA (FULL BẢN)")
    sql.append("-- LƯU Ý: Chạy file này SAU KHI Hibernate đã tạo schema (Code-First)")
    sql.append("-- ============================================================\n")
    
    sql.append("USE cinema_db;\n")
    sql.append("SET FOREIGN_KEY_CHECKS = 0;")
    sql.append("SET NAMES utf8mb4;\n")
    
    # TRUNCATE ALL
    tables = [
        "roles", "permissions", "role_permissions", "users", "user_roles",
        "cinemas", "rooms", "seats", "genres", "movies", "movie_genres_mapping",
        "concessions", "showtimes", "showtime_seats", "promotions"
    ]
    for t in tables:
        sql.append(f"TRUNCATE TABLE {t};")
    sql.append("\n")

    # 1. ROLES
    sql.append("-- 1. ROLES")
    sql.append("INSERT INTO roles (id, name, slug, description) VALUES")
    roles = [
        "(1, 'Admin', 'ROLE_ADMIN', 'Quản trị viên hệ thống')",
        "(2, 'Manager', 'ROLE_MANAGER', 'Quản lý cụm rạp')",
        "(3, 'Staff', 'ROLE_STAFF', 'Nhân viên bán vé/check-in')",
        "(4, 'Customer', 'ROLE_USER', 'Khách hàng đặt vé')"
    ]
    sql.append(",\n".join(roles) + ";\n")

    # 2. PERMISSIONS
    sql.append("-- 2. PERMISSIONS")
    sql.append("INSERT INTO permissions (id, name, slug, description) VALUES")
    perms = [
        "(1, 'booking.view', 'booking-view', 'Xem đặt vé')",
        "(2, 'booking.create', 'booking-create', 'Tạo đặt vé')",
        "(3, 'movie.manage', 'movie-manage', 'Quản lý phim')",
        "(4, 'cinema.manage', 'cinema-manage', 'Quản lý rạp')"
    ]
    sql.append(",\n".join(perms) + ";\n")

    # 3. ROLE_PERMISSIONS
    sql.append("-- 3. ROLE_PERMISSIONS")
    sql.append("INSERT INTO role_permissions (role_id, permission_id) VALUES")
    role_perms = [
        "(1,1),(1,2),(1,3),(1,4)",
        "(2,1),(2,2),(2,4)",
        "(3,1),(3,2)",
        "(4,1),(4,2)"
    ]
    sql.append(",\n".join(role_perms) + ";\n")

    # 4. USERS
    sql.append("-- 4. USERS (Pass: 123456)")
    pw_hash = "'$2a$10$B.bJ1wB.N4n/qZ3jN.53w.mO6PqN6O6A44/u.aU/fA24/8k0l2fG6'"
    sql.append("INSERT INTO users (id, email, phone, password_hash, full_name, date_of_birth, gender, is_active, created_at) VALUES")
    users = [
        f"(1, 'admin@cineplex.vn', '0901000001', {pw_hash}, 'Hệ Thống Admin', '1990-01-01', 'MALE', 1, NOW())",
        f"(2, 'manager.hn@cineplex.vn', '0901000002', {pw_hash}, 'Quản Lý Hà Nội', '1992-05-15', 'FEMALE', 1, NOW())",
        f"(3, 'staff.cgv@cineplex.vn', '0901000003', {pw_hash}, 'Nhân Viên CGV', '1998-10-20', 'MALE', 1, NOW())",
    ]
    for i in range(4, 25):
        users.append(f"({i}, 'user{i}@gmail.com', '09123456{i:02d}', {pw_hash}, 'Khách Hàng {i}', '1995-02-14', 'MALE', 1, NOW())")
    sql.append(",\n".join(users) + ";\n")

    # 5. USER_ROLES
    sql.append("-- 5. USER_ROLES")
    sql.append("INSERT INTO user_roles (user_id, role_id) VALUES")
    ur = ["(1,1)", "(2,2)", "(3,3)"]
    for i in range(4, 25):
        ur.append(f"({i}, 4)")
    sql.append(",\n".join(ur) + ";\n")

    # 6. CINEMAS
    sql.append("-- 6. CINEMAS")
    sql.append("INSERT INTO cinemas (id, name, address, city, phone, parking_info, latitude, longitude, is_active) VALUES")
    cinemas = [
        "(1, 'Cineplex Landmark 81', '772 Điện Biên Phủ', 'Hồ Chí Minh', '19001111', 'Hầm B2, B3', 10.7952, 106.7218, 1)",
        "(2, 'Cineplex Vincom Bà Triệu', '191 Bà Triệu', 'Hà Nội', '19002222', 'Hầm B1, B2', 21.0116, 105.8495, 1)",
        "(3, 'Cineplex GigaMall', '240 Phạm Văn Đồng', 'Hồ Chí Minh', '19003333', 'Khu xe máy GigaMall', 10.8275, 106.7225, 1)",
        "(4, 'Cineplex Lotte Center', '54 Liễu Giai', 'Hà Nội', '19004444', 'Hầm B1 Lotte', 21.0315, 105.8122, 1)"
    ]
    sql.append(",\n".join(cinemas) + ";\n")

    # 7. ROOMS
    sql.append("-- 7. ROOMS")
    sql.append("INSERT INTO rooms (id, cinema_id, name, room_type, capacity, is_active) VALUES")
    rooms = []
    room_id = 1
    for c in range(1, 5):
        rooms.append(f"({room_id}, {c}, 'Cinema 1 - IMAX', 'IMAX', 150, 1)"); room_id += 1
        rooms.append(f"({room_id}, {c}, 'Cinema 2 - 3D', '3D', 150, 1)"); room_id += 1
        rooms.append(f"({room_id}, {c}, 'Cinema 3 - Standard', 'STANDARD', 150, 1)"); room_id += 1
        rooms.append(f"({room_id}, {c}, 'Cinema 4 - VIP', 'VIP', 50, 1)"); room_id += 1
    sql.append(",\n".join(rooms) + ";\n")

    # 8. SEATS
    sql.append("-- 8. SEATS (Mỗi phòng sinh khoảng 50-150 ghế tùy loại)")
    seats = []
    seat_id = 1
    rows = ['A','B','C','D','E','F','G','H','I','J']
    for r in range(1, room_id):
        is_vip_room = (r % 4 == 0) # Cinema 4 là VIP
        max_rows = 5 if is_vip_room else 10
        cols = 10 if is_vip_room else 15
        
        for row_idx in range(max_rows):
            row_char = rows[row_idx]
            for col in range(1, cols + 1):
                seat_type = "'STANDARD'"
                if is_vip_room:
                    seat_type = "'VIP'"
                elif row_idx >= 7:
                    seat_type = "'COUPLE'"
                elif row_idx >= 4:
                    seat_type = "'VIP'"
                
                seats.append(f"({seat_id}, {r}, '{row_char}', {col}, {seat_type}, 1)")
                seat_id += 1
                
    # Phân nhỏ lô insert seats (khoảng ~2000 ghế) để tránh lỗi query quá dài
    chunk_size = 500
    for i in range(0, len(seats), chunk_size):
        chunk = seats[i:i+chunk_size]
        sql.append("INSERT INTO seats (id, room_id, seat_row, seat_number, seat_type, is_active) VALUES")
        sql.append(",\n".join(chunk) + ";")
    sql.append("\n")

    # 9. GENRES
    sql.append("-- 9. GENRES")
    sql.append("INSERT INTO genres (id, name, slug) VALUES")
    genres = [
        "(1, 'Hành động', 'hanh-dong')",
        "(2, 'Khoa học viễn tưởng', 'khoa-hoc-vien-tuong')",
        "(3, 'Kinh dị', 'kinh-di')",
        "(4, 'Hài kịch', 'hai-kich')",
        "(5, 'Tình cảm', 'tinh-cam')"
    ]
    sql.append(",\n".join(genres) + ";\n")

    # 10. MOVIES
    sql.append("-- 10. MOVIES")
    sql.append("INSERT INTO movies (id, title, slug, original_title, description, duration_minutes, release_date, end_date, poster_url, trailer_url, age_limit, is_3d, language, subtitle, country, status, type) VALUES")
    movies = [
        "(1, 'Lật Mặt 7: Một Điều Ước', 'lat-mat-7', 'Lật Mặt 7', 'Một câu chuyện cảm động về tình cảm gia đình...', 130, '2026-04-30', '2026-06-30', 'https://example.com/poster/lm7.jpg', 'https://youtube.com/lm7', 13, 0, 'Vietnamese', 'English', 'Vietnam', 'NOW_SHOWING', 'DRAMA')",
        "(2, 'Avengers: Secret Wars', 'avengers-secret-wars', 'Avengers: Secret Wars', 'Trận chiến cuối cùng của vũ trụ Marvel...', 180, '2026-05-01', '2026-07-01', 'https://example.com/poster/avengers.jpg', 'https://youtube.com/avengers', 16, 1, 'English', 'Vietnamese', 'USA', 'NOW_SHOWING', 'ACTION')",
        "(3, 'Dune: Part Three', 'dune-part-three', 'Dune: Messiah', 'Hành trình của Paul Atreides tiếp tục...', 160, '2026-11-20', '2027-01-10', 'https://example.com/poster/dune3.jpg', 'https://youtube.com/dune3', 18, 0, 'English', 'Vietnamese', 'USA', 'COMING_SOON', 'SCI_FI')",
        "(4, 'Deadpool 3', 'deadpool-3', 'Deadpool 3', 'Sự trở lại của thánh bựa...', 120, '2026-02-14', '2026-05-30', 'https://example.com/poster/dp3.jpg', 'https://youtube.com/dp3', 18, 1, 'English', 'Vietnamese', 'USA', 'NOW_SHOWING', 'COMEDY')",
        "(5, 'Mai (Re-release)', 'mai-re', 'Mai', 'Phim tình cảm phá đảo doanh thu...', 135, '2026-01-01', '2026-05-01', 'https://example.com/poster/mai.jpg', 'https://youtube.com/mai', 18, 0, 'Vietnamese', 'English', 'Vietnam', 'ENDED', 'ROMANCE')"
    ]
    sql.append(",\n".join(movies) + ";\n")

    # 11. MOVIE_GENRES_MAPPING
    sql.append("-- 11. MOVIE_GENRES_MAPPING")
    sql.append("INSERT INTO movie_genres_mapping (movie_id, genre_id) VALUES")
    mgm = ["(1,4)", "(1,5)", "(2,1)", "(2,2)", "(3,2)", "(4,1)", "(4,4)", "(5,5)"]
    sql.append(",\n".join(mgm) + ";\n")

    # 12. CONCESSIONS
    sql.append("-- 12. CONCESSIONS")
    sql.append("INSERT INTO concessions (id, name, description, price, image_url, category, stock, is_active) VALUES")
    concessions = [
        "(1, 'Combo 1 Big', '1 Bắp lớn + 1 Nước ngọt lớn', 89000, 'combo1.jpg', 'COMBO', 1000, 1)",
        "(2, 'Combo 2 Big', '1 Bắp lớn + 2 Nước ngọt lớn', 109000, 'combo2.jpg', 'COMBO', 1000, 1)",
        "(3, 'Bắp Rang Phô Mai', 'Bắp rang bơ phô mai size lớn', 55000, 'popcorn_cheese.jpg', 'POPCORN', 500, 1)",
        "(4, 'Coca Cola Lớn', 'Ly nước ngọt size L', 35000, 'coca.jpg', 'DRINK', 500, 1)",
        "(5, 'Snack Khoai Tây', 'Khoai tây chiên giòn', 45000, 'snack.jpg', 'SNACK', 300, 1)"
    ]
    sql.append(",\n".join(concessions) + ";\n")

    # 13. SHOWTIMES & SHOWTIME_SEATS
    sql.append("-- 13. SHOWTIMES & SHOWTIME_SEATS")
    
    showtimes = []
    showtime_seats = []
    showtime_id = 1
    sts_id = 1
    
    # Generate for next 7 days, 2 movies (1 & 2) in Room 1, 2, 3 of Cinema 1 & 2
    import datetime
    today = datetime.datetime.now()
    
    for c_id in [1, 2]: # Cinema 1 & 2
        for r_id_offset in [1, 2, 3]: # Room 1,2,3 for this cinema
            r_id = (c_id - 1) * 4 + r_id_offset
            
            for m_id in [1, 2]: # Movie 1 & 2
                for day_offset in range(3): # Today and next 2 days
                    dt = today + datetime.timedelta(days=day_offset)
                    # 2 slots per day
                    for hour in [14, 19]: # 2PM and 7PM
                        start_time = dt.replace(hour=hour, minute=0, second=0)
                        end_time = start_time + datetime.timedelta(minutes=150)
                        
                        start_str = start_time.strftime('%Y-%m-%d %H:%M:%S')
                        end_str = end_time.strftime('%Y-%m-%d %H:%M:%S')
                        
                        price = 100000 if hour == 14 else 120000
                        showtimes.append(f"({showtime_id}, {m_id}, {r_id}, '{start_str}', '{end_str}', {price}, 'SCHEDULED', NOW())")
                        
                        # Add seats for this showtime (fetch seats from this room)
                        # Room has standard 150 seats: 10 rows x 15 cols. IDs are known because they are sequential.
                        # We will just write a SQL query to dynamically insert showtime_seats for this showtime.
                        
                        showtime_id += 1

    sql.append("INSERT INTO showtimes (id, movie_id, room_id, start_time, end_time, base_price, status, created_at) VALUES")
    sql.append(",\n".join(showtimes) + ";\n")

    # Dynamically generate showtime_seats using INSERT INTO ... SELECT
    sql.append("-- Insert showtime_seats based on the seats mapped to the room of the showtime")
    sql.append("INSERT INTO showtime_seats (showtime_id, seat_id, status, price)")
    sql.append("SELECT sh.id, s.id, 'AVAILABLE',")
    sql.append("  CASE")
    sql.append("    WHEN s.seat_type = 'VIP' THEN sh.base_price + 20000")
    sql.append("    WHEN s.seat_type = 'COUPLE' THEN sh.base_price * 2 + 10000")
    sql.append("    ELSE sh.base_price")
    sql.append("  END as price")
    sql.append("FROM showtimes sh")
    sql.append("JOIN seats s ON s.room_id = sh.room_id;\n")

    # 14. PROMOTIONS
    sql.append("-- 14. PROMOTIONS")
    sql.append("INSERT INTO promotions (id, code, description, discount_type, discount_value, min_order_value, max_discount, usage_limit, used_count, start_time, end_time, is_active, created_at, version) VALUES")
    promotions = [
        "(1, 'WELCOME2026', 'Mừng khách mới', 'FIXED_AMOUNT', 20000, 100000, 20000, 100, 0, NOW(), DATE_ADD(NOW(), INTERVAL 30 DAY), 1, NOW(), 0)",
        "(2, 'VNPAY50', 'Giảm qua VNPAY', 'PERCENT', 10, 0, 50000, NULL, 0, NOW(), DATE_ADD(NOW(), INTERVAL 15 DAY), 1, NOW(), 0)"
    ]
    sql.append(",\n".join(promotions) + ";\n")

    sql.append("SET FOREIGN_KEY_CHECKS = 1;")
    sql.append("-- ============================================================")
    sql.append("-- ✅ DONE.")
    sql.append("-- ============================================================\n")

    with open('f:/CNTT/HK I/PTIT/LTHuongDichVu/backendService/MovieBackendSerivceRESTFULLAPI/src/main/resources/db/db_insert.sql', 'w', encoding='utf-8') as f:
        f.write("\n".join(sql))
    
    print("Generated src/main/resources/db/db_insert.sql successfully!")

if __name__ == '__main__':
    generate()
