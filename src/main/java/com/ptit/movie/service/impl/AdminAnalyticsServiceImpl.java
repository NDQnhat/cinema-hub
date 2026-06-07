package com.ptit.movie.service.impl;

import com.ptit.movie.repository.BookingDetailRepository;
import com.ptit.movie.repository.PaymentRepository;
import com.ptit.movie.service.AdminAnalyticsService;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;

import java.time.LocalDate;
import java.time.LocalDateTime;
import java.time.LocalTime;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

@Service
@RequiredArgsConstructor
public class AdminAnalyticsServiceImpl implements AdminAnalyticsService {

    private final PaymentRepository paymentRepository;
    private final BookingDetailRepository bookingDetailRepository;

    @Override
    public List<Map<String, Object>> getRevenue(LocalDate from, LocalDate to) {
        LocalDateTime fromDateTime = from.atStartOfDay();
        LocalDateTime toDateTime = to.atTime(LocalTime.MAX);

        List<Object[]> rows = paymentRepository.findRevenueGroupedByDate(
                "SUCCESS", fromDateTime, toDateTime);

        List<Map<String, Object>> result = new ArrayList<>();
        for (Object[] row : rows) {
            Map<String, Object> item = new HashMap<>();
            item.put("date", row[0] != null ? row[0].toString() : null);
            item.put("revenue", row[1] != null ? row[1] : 0);
            result.add(item);
        }
        return result;
    }

    @Override
    public List<Map<String, Object>> getTickets(String period) {
        return List.of();
    }

    @Override
    public List<Map<String, Object>> getTopMovies(int limit) {
        List<Object[]> rows = bookingDetailRepository.findTopMoviesByTicketCount(limit);

        List<Map<String, Object>> result = new ArrayList<>();
        for (Object[] row : rows) {
            Map<String, Object> item = new HashMap<>();
            item.put("movieId", row[0]);
            item.put("title", row[1]);
            item.put("ticketCount", row[2]);
            item.put("revenue", row[3]);
            result.add(item);
        }
        return result;
    }

    @Override
    public Map<String, Object> getUserStats() {
        return Map.of();
    }
}
