package com.ptit.movie.config;

import jakarta.annotation.PostConstruct;
import com.ptit.movie.entity.enums.MovieType;
import java.time.LocalDateTime;
import java.util.Arrays;
import java.util.stream.Collectors;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.boot.autoconfigure.condition.ConditionalOnProperty;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.stereotype.Component;
import org.springframework.transaction.annotation.Transactional;

@Component
@ConditionalOnProperty(prefix = "app.data-seeder", name = "enabled", havingValue = "true")
@RequiredArgsConstructor
@Slf4j
public class DataSeeder {

    private final JdbcTemplate jdbc;

    @PostConstruct
    @Transactional
    public void seed() {
        repairInvalidMovieTypes();
        seedIfEmpty();
        repairPromotionCounters();
        ensureSeedPromotions();
        ensureFutureShowtimes();
    }

    private void repairInvalidMovieTypes() {
        String allowedTypes = Arrays.stream(MovieType.values())
                .map(type -> "'" + type.name() + "'")
                .collect(Collectors.joining(", "));

        int updated = jdbc.update("UPDATE movies SET type = 'DRAMA' " +
                "WHERE type IS NOT NULL AND (TRIM(type) = '' OR type NOT IN (" + allowedTypes + "))");
        if (updated > 0) {
            log.warn("Repaired {} invalid movies.type values to DRAMA", updated);
        }
    }

    private void seedIfEmpty() {
        Long movieCount = jdbc.queryForObject("SELECT COUNT(*) FROM movies", Long.class);
        if (movieCount != null && movieCount > 0) {
            return;
        }

        log.info("Seeding database with test data...");

        jdbc.update("INSERT IGNORE INTO directors (id, avatar_url, full_name) VALUES (1, NULL, 'Christopher Nolan'), (2, NULL, 'Nguyen Quang Dung')");
        jdbc.update("INSERT IGNORE INTO genres (id, name, slug) VALUES (1, 'Hanh dong', 'hanh-dong'), (2, 'Hoat hinh', 'hoat-hinh')");
        jdbc.update("INSERT IGNORE INTO actors (id, avatar_url, bio, full_name) VALUES (1, NULL, 'Dien vien noi tieng', 'Leonardo DiCaprio'), (2, NULL, 'Dien vien hai', 'Hoai Linh')");
        jdbc.update("INSERT IGNORE INTO seat_types (id, extra_price, name) VALUES (1, 0, 'Standard'), (2, 30000, 'VIP')");
        jdbc.update("INSERT IGNORE INTO roles (id, name, slug, description) VALUES (1, 'Admin', 'ROLE_ADMIN', 'Admin'), (2, 'Staff', 'ROLE_STAFF', 'Staff'), (3, 'Customer', 'ROLE_USER', 'Customer')");
        jdbc.update("INSERT IGNORE INTO users (id, date_of_birth, is_active, created_at, email_verified_at, last_login_at, updated_at, phone, full_name, avatar_url, email, gender, password_hash) VALUES " +
                "(1, '1990-01-01', 1, NOW(), NOW(), NOW(), NULL, '0901000001', 'Admin', NULL, 'admin@cineplex.vn', 'MALE', '$2a$10$.xOyMJMtwUE83V7MrlJpr.vLGqfPAJ06FTLeOvWk54HgbWeBj5Vti')," +
                "(3, '2000-08-20', 1, NOW(), NULL, NULL, NULL, '0901000003', 'Nguyen Van A', NULL, 'customer@gmail.com', 'MALE', '$2a$10$.xOyMJMtwUE83V7MrlJpr.vLGqfPAJ06FTLeOvWk54HgbWeBj5Vti')");
        jdbc.update("INSERT IGNORE INTO user_roles (role_id, user_id) VALUES (1, 1), (3, 3)");
        jdbc.update("INSERT IGNORE INTO cinemas (id, is_active, latitude, longitude, phone, city, name, address, parking_info) VALUES " +
                "(1, 1, 21.02851100, 105.80481700, '02438267888', 'Ha Noi', 'CGV Vincom', '191 Ba Trieu', 'B2 tang ham')");
        jdbc.update("INSERT IGNORE INTO rooms (id, capacity, is_active, is_deleted, cinema_id, deleted_at, room_type, name) VALUES " +
                "(1, 120, 1, 0, 1, NULL, '2D', 'Phong chieu 1')," +
                "(2, 80, 1, 0, 1, NULL, '3D', 'Phong chieu 2')");
        jdbc.update("INSERT IGNORE INTO seats (id, is_active, is_deleted, seat_number, deleted_at, seat_row, room_id, seat_type_id) VALUES " +
                "(1, 1, 0, 1, NULL, 'A', 1, 1)," +
                "(2, 1, 0, 2, NULL, 'A', 1, 2)," +
                "(3, 1, 0, 3, NULL, 'B', 1, 1)," +
                "(4, 1, 0, 1, NULL, 'A', 2, 1)," +
                "(5, 1, 0, 2, NULL, 'A', 2, 2)");
        LocalDateTime now = LocalDateTime.now();
        jdbc.update("INSERT IGNORE INTO movies (id, age_limit, duration_minutes, end_date, is_3d, release_date, created_at, director_id, language, subtitle, country, original_title, title, slug, description, type, status, poster_url, banner_url, trailer_url) VALUES " +
                "(1, 13, 148, '" + now.plusMonths(1).toString().substring(0, 10) + "', 0, '" + now.minusDays(10).toString().substring(0, 10) + "', NOW(), 1, 'Tieng Anh', 'Tieng Viet', 'My', 'Inception', 'Inception', 'inception', 'A thief who steals secrets from dreams.', 'SCI_FI', 'NOW_SHOWING', 'https://m.media-amazon.com/images/M/MV5BMjAxMzY3NjcxNF5BMl5BanBnXkFtZTcwNTI5OTM0Mw@@._V1_.jpg', 'https://images.squarespace-cdn.com/content/v1/5c2e399589df0b33b006a8f7/1592329320641-X5A7HQLHTY3F3V5W28GZ/inception.jpg', 'https://www.youtube.com/watch?v=YoHD9XEInc0')");
        jdbc.update("INSERT IGNORE INTO movie_genres_mapping (genre_id, movie_id) VALUES (1, 1)");
        jdbc.update("INSERT IGNORE INTO movie_actors (id, actor_id, movie_id, character_name) VALUES (1, 1, 1, 'Dom Cobb')");
        jdbc.update("INSERT IGNORE INTO price_configs (id, surcharge_amount, seat_type_id, hall_type, day_type, time_slot) VALUES " +
                "(1, 0, 1, '2D', 'WEEKDAY', 'MORNING')," +
                "(2, 10000, 2, '2D', 'WEEKEND', 'EVENING')");

        String showDate = now.plusDays(1).toString().substring(0, 10);
        jdbc.update("INSERT IGNORE INTO showtimes (id, base_price, created_at, end_time, movie_id, room_id, start_time, status) VALUES " +
                "(1, 90000, NOW(), '" + showDate + " 14:30:00', 1, 1, '" + showDate + " 12:00:00', 'SCHEDULED')," +
                "(2, 120000, NOW(), '" + showDate + " 16:30:00', 1, 2, '" + showDate + " 14:00:00', 'SCHEDULED')");
        jdbc.update("INSERT IGNORE INTO showtime_seats (id, price, booked_at, held_by, held_until, seat_id, showtime_id, status) VALUES " +
                "(1, 90000, NULL, NULL, NULL, 1, 1, 'AVAILABLE')," +
                "(2, 120000, NULL, NULL, NULL, 2, 1, 'AVAILABLE')," +
                "(3, 90000, NULL, NULL, NULL, 3, 1, 'AVAILABLE')," +
                "(4, 90000, NULL, NULL, NULL, 1, 2, 'AVAILABLE')," +
                "(5, 150000, NULL, NULL, NULL, 2, 2, 'AVAILABLE')");
    }

    private void repairPromotionCounters() {
        int repairedVersions = jdbc.update("UPDATE promotions SET version = 0 WHERE version IS NULL");
        int repairedUsedCounts = jdbc.update("UPDATE promotions SET used_count = 0 WHERE used_count IS NULL");
        if (repairedVersions > 0 || repairedUsedCounts > 0) {
            log.warn("Repaired promotion counters: version={}, usedCount={}", repairedVersions, repairedUsedCounts);
        }
    }

    private void ensureSeedPromotions() {
        Long promotionCount = jdbc.queryForObject("SELECT COUNT(*) FROM promotions", Long.class);
        if (promotionCount != null && promotionCount > 0) {
            return;
        }

        jdbc.update("INSERT IGNORE INTO promotions " +
                "(id, code, description, discount_type, discount_value, min_order_value, max_discount, usage_limit, used_count, start_time, end_time, is_active, created_at, version) VALUES " +
                "(1, 'WELCOME2026', 'Mung khach moi', 'FIXED_AMOUNT', 20000, 100000, 20000, 100, 0, NOW(), DATE_ADD(NOW(), INTERVAL 30 DAY), 1, NOW(), 0)," +
                "(2, 'VNPAY50', 'Giam qua VNPAY', 'PERCENT', 10, 0, 50000, NULL, 0, NOW(), DATE_ADD(NOW(), INTERVAL 15 DAY), 1, NOW(), 0)");
    }

    private void ensureFutureShowtimes() {
        Long futureCount = jdbc.queryForObject(
                "SELECT COUNT(*) FROM showtimes WHERE status = 'SCHEDULED' AND start_time > NOW()",
                Long.class);
        if (futureCount != null && futureCount > 0) {
            return;
        }

        Long bookingCount = jdbc.queryForObject("SELECT COUNT(*) FROM bookings", Long.class);
        if (bookingCount != null && bookingCount > 0) {
            log.info("No future showtimes found, but bookings exist; skipping demo showtime reset.");
            return;
        }

        log.info("No future showtimes found, updating existing ones to tomorrow...");
        String tomorrow = LocalDateTime.now().plusDays(1).toString().substring(0, 10);
        jdbc.update("UPDATE showtimes SET " +
                "start_time = CONCAT('" + tomorrow + "', ' ', TIME(start_time)), " +
                "end_time = CONCAT('" + tomorrow + "', ' ', TIME(end_time)), " +
                "created_at = NOW() " +
                "WHERE id IN (1, 2)");
        jdbc.update("UPDATE showtime_seats SET booked_at = NULL, held_by = NULL, held_until = NULL, status = 'AVAILABLE' " +
                "WHERE showtime_id IN (1, 2)");
        log.info("Showtimes moved to {}", tomorrow);
    }
}
