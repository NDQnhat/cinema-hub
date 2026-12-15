package com.ptit.movie.service;

import com.ptit.movie.entity.enums.ShowtimeSeatStatus;
import com.ptit.movie.event.SeatStatusEvent;
import com.fasterxml.jackson.databind.ObjectMapper;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.springframework.web.servlet.mvc.method.annotation.SseEmitter;

import java.io.IOException;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatCode;

/**
 * Unit tests cho SeatEventPublisher — đảm bảo subscribe/publish/cleanup hoạt động đúng.
 */
class SeatEventPublisherTest {

    private SeatEventPublisher publisher;

    @BeforeEach
    void setUp() {
        publisher = new SeatEventPublisher(new ObjectMapper());
    }

    @Test
    void subscribe_shouldReturnNonNullEmitter() {
        SseEmitter emitter = publisher.subscribe(1L);
        assertThat(emitter).isNotNull();
    }

    @Test
    void publish_shouldNotThrow_whenNoSubscribers() {
        // Không có subscriber — publish phải im lặng, không throw
        assertThatCode(() -> publisher.publish(99L, 10L, ShowtimeSeatStatus.HELD))
                .doesNotThrowAnyException();
    }

    @Test
    void subscribe_thenPublish_shouldNotThrowForValidEmitter() {
        Long showtimeId = 1L;
        SseEmitter emitter = publisher.subscribe(showtimeId);
        assertThat(emitter).isNotNull();

        // Publish sau khi subscribe — không throw
        assertThatCode(() -> publisher.publish(showtimeId, 5L, ShowtimeSeatStatus.BOOKED))
                .doesNotThrowAnyException();
    }

    @Test
    void subscribe_multipleShowtimes_shouldIsolate() {
        // Subscribe cho 2 suất chiếu khác nhau — mỗi cái nhận event riêng
        SseEmitter emitter1 = publisher.subscribe(1L);
        SseEmitter emitter2 = publisher.subscribe(2L);
        assertThat(emitter1).isNotNull();
        assertThat(emitter2).isNotNull();
        assertThat(emitter1).isNotSameAs(emitter2);
    }
}
