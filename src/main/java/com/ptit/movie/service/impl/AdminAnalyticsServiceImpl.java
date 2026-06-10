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

        Map<String, Object> revenueByDate = new HashMap<>();
        for (Object[] row : rows) {
            if (row[0] != null) {
                revenueByDate.put(row[0].toString(), row[1] != null ? row[1] : 0);
            }
        }

        List<Map<String, Object>> result = new ArrayList<>();
        LocalDate current = from;
        while (!current.isAfter(to)) {
            String date = current.toString();
            Map<String, Object> item = new HashMap<>();
            item.put("date", date);
            item.put("revenue", revenueByDate.getOrDefault(date, 0));
            result.add(item);
            current = current.plusDays(1);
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
        if (rows.isEmpty()) {
            rows = bookingDetailRepository.findTopMoviesByBookingCount(limit);
        }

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
