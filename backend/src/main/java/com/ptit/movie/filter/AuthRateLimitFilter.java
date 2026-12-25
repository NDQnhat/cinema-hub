package com.ptit.movie.filter;

import jakarta.servlet.FilterChain;
import jakarta.servlet.ServletException;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import org.springframework.http.HttpStatus;
import org.springframework.http.MediaType;
import org.springframework.web.filter.OncePerRequestFilter;

import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.time.Instant;
import java.util.ArrayDeque;
import java.util.Deque;
import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;

/**
 * Lightweight per-IP sliding-window rate limiter for authentication endpoints.
 */
public class AuthRateLimitFilter extends OncePerRequestFilter {

    private static final long WINDOW_MILLIS = 60_000L;
    private static final int MAX_BUCKETS = 10_000;

    private final Map<String, Deque<Long>> requestWindows = new ConcurrentHashMap<>();

    @Override
    protected void doFilterInternal(
            HttpServletRequest request,
            HttpServletResponse response,
            FilterChain filterChain) throws ServletException, IOException {
        int limit = resolveLimit(request);
        if (limit <= 0) {
            filterChain.doFilter(request, response);
            return;
        }

        String clientKey = request.getRemoteAddr() + "|" + request.getServletPath();
        long now = System.currentTimeMillis();

        if (requestWindows.size() > MAX_BUCKETS) {
            requestWindows.entrySet().removeIf(entry -> {
                synchronized (entry.getValue()) {
                    evictExpired(entry.getValue(), now);
                    return entry.getValue().isEmpty();
                }
            });
        }

        Deque<Long> timestamps = requestWindows.computeIfAbsent(clientKey, k -> new ArrayDeque<>());
        boolean allowed;
        synchronized (timestamps) {
            evictExpired(timestamps, now);
            if (timestamps.size() >= limit) {
                allowed = false;
            } else {
                timestamps.addLast(now);
                allowed = true;
            }
        }

        if (!allowed) {
            response.setStatus(HttpStatus.TOO_MANY_REQUESTS.value());
            response.setCharacterEncoding(StandardCharsets.UTF_8.name());
            response.setContentType(MediaType.APPLICATION_JSON_VALUE);
            response.setHeader("Retry-After", "60");
            String body = String.format(
                    "{\"status\":429,\"error\":\"Too Many Requests\",\"message\":\"Too many authentication attempts, please try again later\",\"timestamp\":\"%s\"}",
                    Instant.now());
            response.getWriter().write(body);
            return;
        }

        filterChain.doFilter(request, response);
    }

    private int resolveLimit(HttpServletRequest request) {
        if (!"POST".equalsIgnoreCase(request.getMethod())) {
            return -1;
        }
        String path = request.getServletPath();
        if ("/auth/login".equals(path) || "/auth/google".equals(path)) {
            return 20;
        }
        if ("/auth/register".equals(path)
                || "/auth/register/send-otp".equals(path)
                || "/auth/register/verify".equals(path)
                || "/auth/forgot-password".equals(path)
                || "/auth/forgot-password/verify-otp".equals(path)
                || "/auth/reset-password".equals(path)) {
            return 10;
        }
        if ("/auth/refresh".equals(path)) {
            return 30;
        }
        return -1;
    }

    private void evictExpired(Deque<Long> timestamps, long now) {
        long threshold = now - WINDOW_MILLIS;
        while (!timestamps.isEmpty() && timestamps.peekFirst() <= threshold) {
            timestamps.pollFirst();
        }
    }
}
