package com.ptit.movie.service;

import java.util.List;
import java.util.Map;
import java.time.LocalDate;

public interface AdminAnalyticsService {
    List<Map<String, Object>> getRevenue(LocalDate from, LocalDate to);
    List<Map<String, Object>> getTickets(String period);
    List<Map<String, Object>> getTopMovies(int limit);
    Map<String, Object> getUserStats();
}
