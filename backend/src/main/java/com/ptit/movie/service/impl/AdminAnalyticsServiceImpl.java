package com.ptit.movie.service.impl;

import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.repository.BookingDetailRepository;
import com.ptit.movie.repository.PaymentRepository;
import com.ptit.movie.service.AdminAnalyticsService;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;

import java.time.LocalDate;
import java.time.LocalDateTime;
import java.time.LocalTime;
import java.time.temporal.ChronoUnit;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

@Service
@RequiredArgsConstructor
public class AdminAnalyticsServiceImpl implements AdminAnalyticsService {

    private static final long MAX_REVENUE_DAYS = 366;
    private static final int MAX_TOP_MOVIES_LIMIT = 100;

    private final PaymentRepository paymentRepository;
    private final BookingDetailRepository bookingDetailRepository;

    @Override
    public List<Map<String, Object>> getRevenue(LocalDate from, LocalDate to) {
        if (from == null || to == null) {
            throw new BusinessException("from and to dates are required");
        }
        if (from.isAfter(to)) {
            throw new BusinessException("from date must not be after to date");
        }
        if (ChronoUnit.DAYS.between(from, to) > MAX_REVENUE_DAYS) {
            throw new BusinessException("Date range must not exceed " + MAX_REVENUE_DAYS + " days");
        }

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
    @Deprecated(since = "v1.0", forRemoval = true)
    public List<Map<String, Object>> getTickets(String period) {
        return List.of();
    }

    @Override
    public List<Map<String, Object>> getTopMovies(int limit) {
        int safeLimit = Math.max(1, Math.min(limit, MAX_TOP_MOVIES_LIMIT));
        List<Object[]> rows = bookingDetailRepository.findTopMoviesByTicketCount(safeLimit);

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
    @Deprecated(since = "v1.0", forRemoval = true)
    public Map<String, Object> getUserStats() {
        return Map.of();
    }
}
