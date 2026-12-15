package com.ptit.movie.config;

import net.javacrumbs.shedlock.core.LockProvider;
import net.javacrumbs.shedlock.provider.jdbctemplate.JdbcTemplateLockProvider;
import net.javacrumbs.shedlock.spring.annotation.EnableSchedulerLock;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.jdbc.core.JdbcTemplate;

import javax.sql.DataSource;

/**
 * Cấu hình ShedLock — đảm bảo mỗi @Scheduled job chỉ chạy trên MỘT node
 * khi hệ thống được triển khai đa tiến trình (horizontal scaling).
 * Lock state được lưu trong bảng MySQL `shedlock`.
 */
@Configuration
@EnableSchedulerLock(defaultLockAtMostFor = "10m")
public class ShedLockConfig {

    @Bean
    public LockProvider lockProvider(DataSource dataSource) {
        return new JdbcTemplateLockProvider(
                JdbcTemplateLockProvider.Configuration.builder()
                        .withJdbcTemplate(new JdbcTemplate(dataSource))
                        .usingDbTime() // Sử dụng thời gian DB — tránh lệch đồng hồ giữa các node
                        .build()
        );
    }
}
