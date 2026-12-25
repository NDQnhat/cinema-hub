package com.ptit.movie.service;

import java.util.List;
import java.util.Map;
import java.time.LocalDate;

public interface AdminAnalyticsService {
    List<Map<String, Object>> getRevenue(LocalDate from, LocalDate to);
    /** @deprecated Stub chưa triển khai — sẽ xóa trong phên bản tiếp theo */
    @Deprecated(since = "v1.0", forRemoval = true)
    List<Map<String, Object>> getTickets(String period);
    List<Map<String, Object>> getTopMovies(int limit);
    /** @deprecated Stub chưa triển khai — sẽ xóa trong phên bản tiếp theo */
    @Deprecated(since = "v1.0", forRemoval = true)
    Map<String, Object> getUserStats();
}
