package booking

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/httpx"
)

const (
	// MaxSubscribersPerShowtime mirrors SeatEventPublisher.MAX_EMITTERS_PER_SHOWTIME.
	MaxSubscribersPerShowtime = 500
	// MaxTotalSubscribers mirrors SeatEventPublisher.MAX_TOTAL_EMITTERS.
	MaxTotalSubscribers = 5000
	// MaxSubscribersPerIP limits concurrent public SSE streams per remote client IP.
	MaxSubscribersPerIP = 20
	// DefaultStreamTimeout mirrors SeatEventPublisher's 5-minute SseEmitter timeout.
	DefaultStreamTimeout = 5 * time.Minute
	// DefaultKeepaliveInterval sends SSE comment pings so dead clients clear promptly.
	DefaultKeepaliveInterval = 25 * time.Second
	// DefaultSubscriberBufferSize bounds per-client queued frames so slow clients cannot block publishers.
	DefaultSubscriberBufferSize = 32
)

const (
	ErrMsgTooManyTotalStreams    = "Too many active seat stream connections. Please retry shortly."
	ErrMsgTooManyShowtimeStreams = "Too many active viewers for this showtime stream."
	ErrMsgTooManyPerIPStreams    = "Too many active seat stream connections from your IP address."
)

// HubOption customizes SeatEventHub limits and timers (useful for deterministic tests).
type HubOption func(*SeatEventHub)

// WithHubLimits overrides per-showtime and global connection caps when values are > 0.
func WithHubLimits(perShowtime, total int) HubOption {
	return func(h *SeatEventHub) {
		if perShowtime > 0 {
			h.maxPerShowtime = perShowtime
		}
		if total > 0 {
			h.maxTotal = total
		}
	}
}

// WithHubTimers overrides stream timeout and keepalive interval when values are > 0.
func WithHubTimers(streamTimeout, keepaliveInterval time.Duration) HubOption {
	return func(h *SeatEventHub) {
		if streamTimeout > 0 {
			h.streamTimeout = streamTimeout
		}
		if keepaliveInterval > 0 {
			h.keepaliveInterval = keepaliveInterval
		}
	}
}

// WithHubBufferSize overrides the per-subscriber frame buffer size when > 0.
func WithHubBufferSize(size int) HubOption {
	return func(h *SeatEventHub) {
		if size > 0 {
			h.bufferSize = size
		}
	}
}

// Subscriber represents one active SSE connection subscribed to a showtime.
type Subscriber struct {
	showtimeID int64
	clientIP   string
	ch         chan []byte
	done       chan struct{}
	closeOnce  sync.Once
}

func (s *Subscriber) signalDone() {
	s.closeOnce.Do(func() {
		close(s.done)
	})
}

// Events returns the read-only SSE frame channel for this subscriber.
func (s *Subscriber) Events() <-chan []byte {
	return s.ch
}

// Done returns a channel closed when the hub evicts or shuts down this subscriber.
func (s *Subscriber) Done() <-chan struct{} {
	return s.done
}

// SeatEventHub coordinates realtime SSE seat status updates across showtimes with strict
// mutex-guarded capacity limits and lock-free non-blocking publishing.
type SeatEventHub struct {
	log               *slog.Logger
	maxPerShowtime    int
	maxTotal          int
	maxPerIP          int
	streamTimeout     time.Duration
	keepaliveInterval time.Duration
	bufferSize        int

	mu         sync.RWMutex
	byShowtime map[int64]map[*Subscriber]struct{}
	byIP       map[string]int
	total      int
	closed     bool
}

// NewSeatEventHub constructs a SeatEventHub with production defaults matching SeatEventPublisher.java.
func NewSeatEventHub(log *slog.Logger, opts ...HubOption) *SeatEventHub {
	if log == nil {
		log = slog.Default()
	}
	h := &SeatEventHub{
		log:               log,
		maxPerShowtime:    MaxSubscribersPerShowtime,
		maxTotal:          MaxTotalSubscribers,
		maxPerIP:          MaxSubscribersPerIP,
		streamTimeout:     DefaultStreamTimeout,
		keepaliveInterval: DefaultKeepaliveInterval,
		bufferSize:        DefaultSubscriberBufferSize,
		byShowtime:        make(map[int64]map[*Subscriber]struct{}),
		byIP:              make(map[string]int),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(h)
		}
	}
	return h
}

// Subscribe atomically checks capacity limits and registers a subscriber for showtimeID.
func (h *SeatEventHub) Subscribe(showtimeID int64) (*Subscriber, error) {
	return h.subscribeWithIP(showtimeID, "")
}

func (h *SeatEventHub) subscribeWithIP(showtimeID int64, clientIP string) (*Subscriber, error) {
	if showtimeID <= 0 {
		return nil, domain.NewBusinessException("Invalid showtimeId")
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	if h.closed {
		return nil, domain.NewTooManyRequestsException(ErrMsgTooManyTotalStreams)
	}
	if h.total >= h.maxTotal {
		return nil, domain.NewTooManyRequestsException(ErrMsgTooManyTotalStreams)
	}
	if clientIP != "" && h.maxPerIP > 0 && h.byIP[clientIP] >= h.maxPerIP {
		return nil, domain.NewTooManyRequestsException(ErrMsgTooManyPerIPStreams)
	}
	showtimeSubs := h.byShowtime[showtimeID]
	if len(showtimeSubs) >= h.maxPerShowtime {
		return nil, domain.NewTooManyRequestsException(ErrMsgTooManyShowtimeStreams)
	}

	sub := &Subscriber{
		showtimeID: showtimeID,
		clientIP:   clientIP,
		ch:         make(chan []byte, h.bufferSize),
		done:       make(chan struct{}),
	}
	if showtimeSubs == nil {
		showtimeSubs = make(map[*Subscriber]struct{})
		h.byShowtime[showtimeID] = showtimeSubs
	}
	showtimeSubs[sub] = struct{}{}
	if clientIP != "" {
		h.byIP[clientIP]++
	}
	h.total++
	return sub, nil
}

// Unsubscribe idempotently removes sub and signals its done channel.
func (h *SeatEventHub) Unsubscribe(sub *Subscriber) {
	if sub == nil {
		return
	}
	h.mu.Lock()
	h.removeLocked(sub)
	h.mu.Unlock()
	sub.signalDone()
}

func (h *SeatEventHub) removeLocked(sub *Subscriber) {
	showtimeSubs := h.byShowtime[sub.showtimeID]
	if showtimeSubs == nil {
		return
	}
	if _, exists := showtimeSubs[sub]; exists {
		delete(showtimeSubs, sub)
		if h.total > 0 {
			h.total--
		}
		if sub.clientIP != "" {
			if n := h.byIP[sub.clientIP]; n <= 1 {
				delete(h.byIP, sub.clientIP)
			} else {
				h.byIP[sub.clientIP] = n - 1
			}
		}
		if len(showtimeSubs) == 0 {
			delete(h.byShowtime, sub.showtimeID)
		}
	}
}

// Publish broadcasts a seat-update SSE frame to all subscribers of showtimeID.
// seatEntityID MUST be seats.id (matching ShowtimeSeatResponse.seat_id and user-web adapters.ts).
// Never blocks on slow clients and never holds the hub lock during network I/O.
func (h *SeatEventHub) Publish(showtimeID, seatEntityID int64, status domain.ShowtimeSeatStatus) {
	if h == nil || showtimeID <= 0 || seatEntityID <= 0 || !status.IsValid() {
		return
	}

	payload, err := json.Marshal(SeatStatusEvent{
		ShowtimeID: showtimeID,
		SeatID:     seatEntityID,
		Status:     status,
	})
	if err != nil {
		h.log.Error("Failed to serialize SeatStatusEvent", "showtime_id", showtimeID, "error", err)
		return
	}
	frame := formatSSEEvent("seat-update", payload)

	var slow []*Subscriber
	h.mu.RLock()
	showtimeSubs := h.byShowtime[showtimeID]
	for sub := range showtimeSubs {
		select {
		case sub.ch <- frame:
		default:
			slow = append(slow, sub)
		}
	}
	h.mu.RUnlock()

	if len(slow) > 0 {
		h.mu.Lock()
		for _, sub := range slow {
			h.log.Debug("Evicting slow SSE subscriber", "showtime_id", showtimeID)
			h.removeLocked(sub)
		}
		h.mu.Unlock()
		for _, sub := range slow {
			sub.signalDone()
		}
	}
}

// Close marks the hub closed, disconnects all subscribers, and clears internal maps
// so http.Server.Shutdown exits immediately without stalling on live SSE streams.
func (h *SeatEventHub) Close() {
	if h == nil {
		return
	}
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return
	}
	h.closed = true
	var all []*Subscriber
	for _, subs := range h.byShowtime {
		for sub := range subs {
			all = append(all, sub)
		}
	}
	clear(h.byShowtime)
	h.total = 0
	h.mu.Unlock()

	for _, sub := range all {
		sub.signalDone()
	}
}

// TotalSubscribers returns the active global subscriber count.
func (h *SeatEventHub) TotalSubscribers() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.total
}

// ShowtimeSubscribers returns the active subscriber count for showtimeID.
func (h *SeatEventHub) ShowtimeSubscribers(showtimeID int64) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.byShowtime[showtimeID])
}

// ServeSSE upgrades GET /api/v1/seats/showtime/{showtimeId}/stream into a live SSE stream.
// Enforces capacity caps before sending HTTP 200 and clears http.Server.WriteTimeout so
// 5-minute streams are not terminated after 30s.
func (h *SeatEventHub) ServeSSE(w http.ResponseWriter, r *http.Request, showtimeID int64) {
	sub, err := h.subscribeWithIP(showtimeID, sseClientIP(r))
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	defer h.Unsubscribe(sub)

	flusher, ok := w.(http.Flusher)
	if !ok {
		httpx.WriteError(w, r, h.log, fmt.Errorf("streaming unsupported by response writer"))
		return
	}

	// Clear net/http WriteTimeout (30s in cmd/server) so SSE streams stay alive for 5m.
	if err := http.NewResponseController(w).SetWriteDeadline(time.Time{}); err != nil {
		h.log.Debug("Unable to clear SSE write deadline", "showtime_id", showtimeID, "error", err)
	}

	hdr := w.Header()
	hdr.Set("Content-Type", "text/event-stream; charset=UTF-8")
	hdr.Set("Cache-Control", "no-cache")
	hdr.Set("Pragma", "no-cache")
	hdr.Set("Connection", "keep-alive")
	hdr.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	if _, err := w.Write(formatSSEEvent("connected", []byte("OK"))); err != nil {
		return
	}
	flusher.Flush()

	timeout := time.NewTimer(h.streamTimeout)
	defer timeout.Stop()

	keepalive := time.NewTicker(h.keepaliveInterval)
	defer keepalive.Stop()

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case <-sub.done:
			return
		case <-timeout.C:
			return
		case <-keepalive.C:
			if _, err := w.Write([]byte(": ping\n\n")); err != nil {
				return
			}
			flusher.Flush()
		case frame := <-sub.ch:
			if _, err := w.Write(frame); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

func sseClientIP(r *http.Request) string {
	if r == nil {
		return ""
	}
	raw := strings.TrimSpace(r.RemoteAddr)
	if host, _, err := net.SplitHostPort(raw); err == nil && host != "" {
		return host
	}
	return raw
}

func formatSSEEvent(eventName string, data []byte) []byte {
	buf := make([]byte, 0, len(eventName)+len(data)+16)
	buf = append(buf, "event: "...)
	buf = append(buf, eventName...)
	buf = append(buf, "\ndata: "...)
	buf = append(buf, data...)
	buf = append(buf, "\n\n"...)
	return buf
}
