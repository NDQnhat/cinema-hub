package com.ptit.movie.service;

import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.ptit.movie.entity.enums.ShowtimeSeatStatus;
import com.ptit.movie.event.SeatStatusEvent;
import com.ptit.movie.exception.BusinessException;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.stereotype.Service;
import org.springframework.web.servlet.mvc.method.annotation.SseEmitter;

import java.io.IOException;
import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.CopyOnWriteArrayList;
import java.util.concurrent.atomic.AtomicInteger;

@Service
@RequiredArgsConstructor
@Slf4j
public class SeatEventPublisher {

    private static final int MAX_EMITTERS_PER_SHOWTIME = 500;
    private static final int MAX_TOTAL_EMITTERS = 5_000;

    private final ObjectMapper objectMapper;

    private final Map<Long, CopyOnWriteArrayList<SseEmitter>> emitters = new ConcurrentHashMap<>();
    private final AtomicInteger totalEmitters = new AtomicInteger(0);

    public SseEmitter subscribe(Long showtimeId) {
        if (totalEmitters.get() >= MAX_TOTAL_EMITTERS) {
            throw new BusinessException("Too many active seat stream connections. Please retry shortly.");
        }

        CopyOnWriteArrayList<SseEmitter> list = emitters.computeIfAbsent(showtimeId, k -> new CopyOnWriteArrayList<>());
        if (list.size() >= MAX_EMITTERS_PER_SHOWTIME) {
            throw new BusinessException("Too many active viewers for this showtime stream.");
        }

        SseEmitter emitter = new SseEmitter(5 * 60 * 1000L);
        list.add(emitter);
        totalEmitters.incrementAndGet();

        Runnable cleanup = () -> removeEmitter(showtimeId, emitter);
        emitter.onCompletion(cleanup);
        emitter.onTimeout(cleanup);
        emitter.onError(e -> cleanup.run());

        try {
            emitter.send(SseEmitter.event().name("connected").data("OK"));
        } catch (IOException e) {
            log.debug("Failed to send initial SSE event for showtime {}", showtimeId);
            removeEmitter(showtimeId, emitter);
            emitter.completeWithError(e);
        }

        return emitter;
    }

    public void publish(Long showtimeId, Long seatId, ShowtimeSeatStatus status) {
        if (showtimeId == null || seatId == null || status == null) {
            return;
        }
        CopyOnWriteArrayList<SseEmitter> list = emitters.get(showtimeId);
        if (list == null || list.isEmpty()) return;

        SeatStatusEvent event = new SeatStatusEvent(showtimeId, seatId, status);
        String json;
        try {
            json = objectMapper.writeValueAsString(event);
        } catch (JsonProcessingException e) {
            log.error("Failed to serialize SeatStatusEvent", e);
            return;
        }

        for (SseEmitter emitter : list) {
            try {
                emitter.send(SseEmitter.event().name("seat-update").data(json));
            } catch (IOException ex) {
                log.debug("Removing dead emitter for showtime {}", showtimeId);
                removeEmitter(showtimeId, emitter);
            }
        }
    }

    private void removeEmitter(Long showtimeId, SseEmitter emitter) {
        emitters.computeIfPresent(showtimeId, (key, list) -> {
            if (list.remove(emitter)) {
                totalEmitters.updateAndGet(current -> Math.max(0, current - 1));
            }
            return list.isEmpty() ? null : list;
        });
    }
}
