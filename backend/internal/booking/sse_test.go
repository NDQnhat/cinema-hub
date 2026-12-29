package booking

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/domain"
)

func TestSeatEventHubLimitsAtomicAndCleanup(t *testing.T) {
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))
	hub := NewSeatEventHub(silent, WithHubLimits(2, 3))
	defer hub.Close()

	s1, err := hub.Subscribe(10)
	if err != nil {
		t.Fatalf("s1 subscribe failed: %v", err)
	}
	s2, err := hub.Subscribe(10)
	if err != nil {
		t.Fatalf("s2 subscribe failed: %v", err)
	}
	if _, err := hub.Subscribe(10); err == nil || !strings.Contains(err.Error(), ErrMsgTooManyShowtimeStreams) {
		t.Fatalf("expected showtime limit error, got %v", err)
	}

	s3, err := hub.Subscribe(20)
	if err != nil {
		t.Fatalf("s3 subscribe failed: %v", err)
	}
	if _, err := hub.Subscribe(30); err == nil || !strings.Contains(err.Error(), ErrMsgTooManyTotalStreams) {
		t.Fatalf("expected total limit error, got %v", err)
	}

	// Idempotent unsubscribe must not underflow counters.
	hub.Unsubscribe(s1)
	hub.Unsubscribe(s1)
	if hub.TotalSubscribers() != 2 || hub.ShowtimeSubscribers(10) != 1 {
		t.Fatalf("unexpected counts after idempotent unsubscribe: total=%d s10=%d", hub.TotalSubscribers(), hub.ShowtimeSubscribers(10))
	}

	hub.Unsubscribe(s2)
	hub.Unsubscribe(s3)
	if hub.TotalSubscribers() != 0 || hub.ShowtimeSubscribers(10) != 0 || hub.ShowtimeSubscribers(20) != 0 {
		t.Fatalf("expected zero subscribers after cleanup, got total=%d", hub.TotalSubscribers())
	}
}

func TestSeatEventHubDefaultLimitsMatchJava(t *testing.T) {
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))
	hub := NewSeatEventHub(silent)
	defer hub.Close()

	if hub.maxPerShowtime != 500 || hub.maxTotal != 5000 || hub.streamTimeout != 5*time.Minute {
		t.Fatalf("unexpected default hub settings: perShowtime=%d total=%d timeout=%s",
			hub.maxPerShowtime, hub.maxTotal, hub.streamTimeout)
	}
}

func TestSeatEventHubPublishPayloadUsesSeatEntityID(t *testing.T) {
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))
	hub := NewSeatEventHub(silent)
	defer hub.Close()

	sub, err := hub.Subscribe(7)
	if err != nil {
		t.Fatalf("subscribe: %v", err)
	}
	defer hub.Unsubscribe(sub)

	hub.Publish(7, 42, domain.ShowtimeSeatStatusHeld)
	select {
	case raw := <-sub.Events():
		frame := string(raw)
		if !strings.HasPrefix(frame, "event: seat-update\ndata: ") || !strings.HasSuffix(frame, "\n\n") {
			t.Fatalf("unexpected SSE frame: %q", frame)
		}
		jsonLine := strings.TrimSuffix(strings.TrimPrefix(frame, "event: seat-update\ndata: "), "\n\n")
		var ev SeatStatusEvent
		if err := json.Unmarshal([]byte(jsonLine), &ev); err != nil {
			t.Fatalf("unmarshal event: %v (raw=%q)", err, jsonLine)
		}
		if ev.ShowtimeID != 7 || ev.SeatID != 42 || ev.Status != domain.ShowtimeSeatStatusHeld {
			t.Fatalf("unexpected event payload: %+v", ev)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for seat-update frame")
	}
}

func TestSeatEventHubSlowClientEviction(t *testing.T) {
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))
	hub := NewSeatEventHub(silent, WithHubBufferSize(1))
	defer hub.Close()

	slow, err := hub.Subscribe(1)
	if err != nil {
		t.Fatalf("subscribe: %v", err)
	}

	// Fill buffer with 1 frame, second publish must evict slow subscriber cleanly without blocking.
	hub.Publish(1, 100, domain.ShowtimeSeatStatusHeld)
	hub.Publish(1, 101, domain.ShowtimeSeatStatusBooked)

	if hub.TotalSubscribers() != 0 {
		t.Fatalf("expected slow subscriber to be evicted, total=%d", hub.TotalSubscribers())
	}
	select {
	case <-slow.Done():
	case <-time.After(time.Second):
		t.Fatal("expected slow subscriber done channel to be closed")
	}
}

func TestSeatEventHubServeSSEDefeatsWriteTimeoutAndStreams(t *testing.T) {
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))
	hub := NewSeatEventHub(silent, WithHubTimers(5*time.Second, 500*time.Millisecond))
	defer hub.Close()

	ts := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hub.ServeSSE(w, r, 99)
	}))
	// Intentionally tiny WriteTimeout to prove SetWriteDeadline(time.Time{}) works over real TCP.
	ts.Config.WriteTimeout = 60 * time.Millisecond
	ts.Start()
	defer ts.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ts.URL, nil)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatalf("GET SSE failed: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream; charset=UTF-8" {
		t.Fatalf("Content-Type = %q", ct)
	}
	if cc := resp.Header.Get("Cache-Control"); cc != "no-cache" {
		t.Fatalf("Cache-Control = %q", cc)
	}
	if xab := resp.Header.Get("X-Accel-Buffering"); xab != "no" {
		t.Fatalf("X-Accel-Buffering = %q", xab)
	}

	reader := bufio.NewReader(resp.Body)
	evLine, err := reader.ReadString('\n')
	if err != nil || evLine != "event: connected\n" {
		t.Fatalf("expected connected event, got %q (err=%v)", evLine, err)
	}
	dataLine, err := reader.ReadString('\n')
	if err != nil || dataLine != "data: OK\n" {
		t.Fatalf("expected raw OK data, got %q (err=%v)", dataLine, err)
	}
	if sep, err := reader.ReadString('\n'); err != nil || sep != "\n" {
		t.Fatalf("expected blank separator, got %q (err=%v)", sep, err)
	}

	// Wait longer than WriteTimeout (60ms) before publishing to verify deadline was cleared.
	time.Sleep(130 * time.Millisecond)
	hub.Publish(99, 55, domain.ShowtimeSeatStatusBooked)

	ev2, err := reader.ReadString('\n')
	if err != nil || ev2 != "event: seat-update\n" {
		t.Fatalf("expected seat-update after WriteTimeout window, got %q (err=%v)", ev2, err)
	}
	d2, err := reader.ReadString('\n')
	if err != nil || !strings.Contains(d2, `"seat_id":55`) || !strings.Contains(d2, `"BOOKED"`) {
		t.Fatalf("unexpected seat-update data: %q (err=%v)", d2, err)
	}

	cancel()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if hub.TotalSubscribers() == 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("expected subscriber cleanup after ctx cancel, total=%d", hub.TotalSubscribers())
}

func TestSeatEventHubServeSSELimitReturns400JSON(t *testing.T) {
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))
	hub := NewSeatEventHub(silent, WithHubLimits(1, 5))
	defer hub.Close()

	first, err := hub.Subscribe(12)
	if err != nil {
		t.Fatalf("first subscribe: %v", err)
	}
	defer hub.Unsubscribe(first)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/seats/showtime/12/stream", nil)
	hub.ServeSSE(rec, req, 12)

	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), ErrMsgTooManyShowtimeStreams) {
		t.Fatalf("body = %s, want limit error message", rec.Body.String())
	}
}

func TestSeatEventHubServeSSETimeoutAndClose(t *testing.T) {
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))
	hub := NewSeatEventHub(silent, WithHubTimers(40*time.Millisecond, 200*time.Millisecond))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/stream", nil)
	start := time.Now()
	hub.ServeSSE(rec, req, 1)
	if time.Since(start) > time.Second {
		t.Fatal("ServeSSE did not exit on stream timeout")
	}
	if hub.TotalSubscribers() != 0 {
		t.Fatalf("expected cleanup on timeout, total=%d", hub.TotalSubscribers())
	}

	// Verify Close disconnects live subscriber promptly.
	hub2 := NewSeatEventHub(silent, WithHubTimers(5*time.Second, time.Second))
	sub, err := hub2.Subscribe(2)
	if err != nil {
		t.Fatalf("subscribe: %v", err)
	}
	hub2.Close()
	hub2.Close() // idempotent
	select {
	case <-sub.Done():
	default:
		t.Fatal("expected Close to signal subscriber done")
	}
	if _, err := hub2.Subscribe(2); err == nil {
		t.Fatal("expected closed hub to reject new subscribers")
	}
}

func TestSeatEventHubConcurrentRaceSafety(t *testing.T) {
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))
	hub := NewSeatEventHub(silent, WithHubLimits(20, 40), WithHubBufferSize(8))
	defer hub.Close()

	var accepted atomic.Int64
	var wg sync.WaitGroup
	for g := range 60 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			showtimeID := int64((id % 3) + 1)
			sub, err := hub.Subscribe(showtimeID)
			if err != nil {
				return
			}
			accepted.Add(1)
			for i := range 25 {
				hub.Publish(showtimeID, int64(i+1), domain.ShowtimeSeatStatusHeld)
				select {
				case <-sub.Events():
				default:
				}
			}
			hub.Unsubscribe(sub)
			hub.Unsubscribe(sub)
		}(g)
	}
	wg.Wait()

	if accepted.Load() == 0 {
		t.Fatal("expected at least some subscribers to succeed")
	}
	if hub.TotalSubscribers() != 0 {
		t.Fatalf("leaked subscribers after concurrent stress test: %d", hub.TotalSubscribers())
	}
}
