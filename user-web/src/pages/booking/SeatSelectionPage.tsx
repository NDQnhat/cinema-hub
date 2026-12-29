import React, { useEffect, useState, useRef, useCallback, useMemo } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import seatService from '../../services/seatService';
import showtimeService from '../../services/showtimeService';
import bookingService from '../../services/bookingService';
import useBookingStore from '../../stores/bookingStore';
import useUIStore from '../../stores/uiStore';
import type { Seat, Showtime, SeatStatus } from '../../types';
import SeatMap from '../../components/booking/SeatMap';
import BookingSummary from '../../components/booking/BookingSummary';
import { PageLoading } from '../../components/common/Loading';
import ErrorState from '../../components/common/ErrorState';
import { formatTime, formatDate, extractError } from '../../utils/cn';
import { validateNoSingleSeatGap } from '../../utils/seatGapRule';
import { AlertTriangle, CalendarDays, Clapperboard, Clock3, MapPin, Monitor } from 'lucide-react';

const BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api/v1';
const SSE_MAX_RETRIES = 3;
const FALLBACK_POLL_INTERVAL = 30_000; // 30s fallback polling khi SSE thất bại

const SeatSelectionPage: React.FC = () => {
  const { showtimeId } = useParams<{ showtimeId: string }>();
  const navigate = useNavigate();
  const { showError } = useUIStore();
  const { selectedSeats, ticketTotal, totalPrice, setShowtimeId, setBookingId, toggleSeat, resetBooking } = useBookingStore();

  const [showtime, setShowtime] = useState<Showtime | null>(null);
  const [seats, setSeats] = useState<Seat[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [submitting, setSubmitting] = useState(false);

  const eventSourceRef = useRef<EventSource | null>(null);
  const fallbackPollingRef = useRef<ReturnType<typeof setInterval> | null>(null);
  const reconnectTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const sseRetryCountRef = useRef(0);

  const parsedShowtimeId = showtimeId && /^\d+$/.test(showtimeId) ? Number(showtimeId) : null;
  const validShowtimeId = parsedShowtimeId && parsedShowtimeId > 0 ? parsedShowtimeId : null;
  const [mountTimeMs] = useState(() => Date.now());

  const isShowtimeUnavailable = useMemo(() => {
    if (!showtime) return false;
    if (showtime.status === 'CANCELLED' || showtime.status === 'ENDED' || showtime.status === 'ONGOING') {
      return true;
    }
    const startMs = showtime.startTime ? new Date(showtime.startTime).getTime() : NaN;
    return !Number.isNaN(startMs) && startMs <= mountTimeMs;
  }, [showtime, mountTimeMs]);

  const loadSeats = useCallback(async (stId: number, isCancelled?: () => boolean) => {
    try {
      const data = await seatService.getSeatsByShowtime(stId);
      if (isCancelled?.()) return;
      const list = Array.isArray(data) ? data : [];
      setSeats(list);
      const byId = new Map(list.map((s) => [s.id, s]));
      const currentSelected = useBookingStore.getState().selectedSeats;
      for (const sel of currentSelected) {
        const fresh = byId.get(sel.id);
        if (!fresh || fresh.status !== 'AVAILABLE') {
          useBookingStore.getState().toggleSeat(sel);
        }
      }
    } catch { /* silent */ }
  }, []);

  // Cập nhật trạng thái MỘT ghế từ SSE event (hỗ trợ cả snake_case và camelCase)
  const applySeatUpdate = useCallback((event: MessageEvent) => {
    try {
      const update = JSON.parse(event.data) as {
        showtime_id?: number;
        showtimeId?: number;
        seat_id?: number;
        seatId?: number;
        status: SeatStatus;
      };
      const targetSeatId = update.seat_id ?? update.seatId;
      if (targetSeatId == null) return;

      setSeats((prev) =>
        prev.map((seat) =>
          seat.id === targetSeatId ? { ...seat, status: update.status } : seat
        )
      );

      if (update.status !== 'AVAILABLE') {
        const currentSelected = useBookingStore.getState().selectedSeats;
        const conflicting = currentSelected.find((s) => s.id === targetSeatId);
        if (conflicting) {
          useBookingStore.getState().toggleSeat(conflicting);
        }
      }
    } catch { /* silent */ }
  }, []);

  useEffect(() => {
    if (!validShowtimeId) {
      const invalidTimer = window.setTimeout(() => {
        setShowtime(null);
        setSeats([]);
        setError('Mã suất chiếu không hợp lệ');
        setLoading(false);
      }, 0);
      return () => window.clearTimeout(invalidTimer);
    }

    let cancelled = false;
    sseRetryCountRef.current = 0;
    const initTimer = window.setTimeout(() => {
      if (cancelled) return;
      setLoading(true);
      setError('');
      setShowtime(null);
      setSeats([]);
      resetBooking();
      setShowtimeId(validShowtimeId);
    }, 0);

    const openSSE = () => {
      if (cancelled) return;
      if (eventSourceRef.current) {
        eventSourceRef.current.close();
      }
      const es = new EventSource(`${BASE_URL}/seats/showtime/${validShowtimeId}/stream`, { withCredentials: true });
      eventSourceRef.current = es;
      es.addEventListener('seat-update', (event) => {
        if (!cancelled) applySeatUpdate(event as MessageEvent);
      });
      es.addEventListener('connected', () => {
        if (cancelled) return;
        sseRetryCountRef.current = 0;
        if (fallbackPollingRef.current) {
          clearInterval(fallbackPollingRef.current);
          fallbackPollingRef.current = null;
        }
      });
      es.onerror = () => {
        es.close();
        if (cancelled) return;
        sseRetryCountRef.current += 1;
        if (sseRetryCountRef.current >= SSE_MAX_RETRIES) {
          if (!fallbackPollingRef.current) {
            fallbackPollingRef.current = setInterval(() => {
              void loadSeats(validShowtimeId, () => cancelled);
            }, FALLBACK_POLL_INTERVAL);
          }
        } else {
          if (reconnectTimerRef.current) clearTimeout(reconnectTimerRef.current);
          reconnectTimerRef.current = setTimeout(() => {
            reconnectTimerRef.current = null;
            if (!cancelled) openSSE();
          }, 3000);
        }
      };
    };

    Promise.all([
      showtimeService.getShowtimeById(validShowtimeId).catch(() => null),
      seatService.getSeatsByShowtime(validShowtimeId),
    ]).then(([st, seatData]) => {
      if (cancelled) return;
      if (st) setShowtime(st);
      setSeats(Array.isArray(seatData) ? seatData : []);
    }).catch(() => {
      if (!cancelled) setError('Không thể tải sơ đồ ghế');
    }).finally(() => {
      if (!cancelled) setLoading(false);
    });

    openSSE();

    return () => {
      cancelled = true;
      window.clearTimeout(initTimer);
      if (reconnectTimerRef.current) {
        clearTimeout(reconnectTimerRef.current);
        reconnectTimerRef.current = null;
      }
      if (eventSourceRef.current) {
        eventSourceRef.current.close();
        eventSourceRef.current = null;
      }
      if (fallbackPollingRef.current) {
        clearInterval(fallbackPollingRef.current);
        fallbackPollingRef.current = null;
      }
    };
  }, [validShowtimeId, applySeatUpdate, loadSeats, resetBooking, setShowtimeId]);

  const gapCheck = useMemo(
    () => validateNoSingleSeatGap(seats, selectedSeats),
    [seats, selectedSeats]
  );

  const handleContinue = async () => {
    if (!validShowtimeId || submitting) return;
    if (isShowtimeUnavailable) {
      showError('Suất chiếu này đã bắt đầu, kết thúc hoặc bị hủy.');
      return;
    }
    if (!selectedSeats.length) { showError('Vui lòng chọn ít nhất 1 ghế'); return; }
    if (!gapCheck.valid) {
      showError(gapCheck.message || 'Không được để trống 1 ghế lẻ khi chọn ghế');
      return;
    }
    setSubmitting(true);
    try {
      const booking = await bookingService.createBooking({
        showtimeId: validShowtimeId,
        seatIds: selectedSeats.map((s) => s.id),
      });
      setBookingId(booking.id);
      navigate(`/booking/${booking.id}/combos`);
    } catch (err) {
      showError(extractError(err));
      await loadSeats(validShowtimeId);
    } finally {
      setSubmitting(false);
    }
  };

  if (loading) return <PageLoading />;
  if (error) return <ErrorState description={error} onRetry={() => window.location.reload()} />;

  return (
    <div className="flex flex-col lg:flex-row min-h-[calc(100vh-56px)] bg-dark-950">
      {/* Main area */}
      <div className="flex-1 p-4 lg:p-8 overflow-auto">
        {/* Showtime info */}
        {showtime && (
          <div className="glass-card p-5 mb-6 grid grid-cols-2 md:grid-cols-5 gap-4 text-sm">
            <div>
              <p className="text-dark-400 text-xs inline-flex items-center gap-1.5"><Clapperboard size={13} aria-hidden="true" />Phim</p>
              <p className="text-white font-semibold">{showtime.movieTitle || `Suất chiếu #${showtime.id}`}</p>
            </div>
            <div>
              <p className="text-dark-400 text-xs inline-flex items-center gap-1.5"><MapPin size={13} aria-hidden="true" />Rạp</p>
              <p className="text-white font-semibold">{showtime.cinemaName}</p>
            </div>
            <div>
              <p className="text-dark-400 text-xs inline-flex items-center gap-1.5"><Monitor size={13} aria-hidden="true" />Phòng</p>
              <p className="text-white font-semibold">{showtime.roomName}</p>
            </div>
            <div>
              <p className="text-dark-400 text-xs inline-flex items-center gap-1.5"><CalendarDays size={13} aria-hidden="true" />Ngày</p>
              <p className="text-white font-semibold">{formatDate(showtime.startTime)}</p>
            </div>
            <div>
              <p className="text-dark-400 text-xs inline-flex items-center gap-1.5"><Clock3 size={13} aria-hidden="true" />Giờ</p>
              <p className="text-white font-semibold">{formatTime(showtime.startTime)}</p>
            </div>
          </div>
        )}

        {seats.length === 0 ? (
          <div className="text-center text-dark-400 py-16">Không có dữ liệu ghế</div>
        ) : (
          <SeatMap seats={seats} selectedSeats={selectedSeats} onToggle={toggleSeat} />
        )}
      </div>

      {/* Sidebar */}
      <div className="lg:w-80 p-4 lg:p-6 border-t lg:border-t-0 lg:border-l border-dark-700 bg-dark-950/80 space-y-3">
        {isShowtimeUnavailable && (
          <div className="rounded-xl border border-red-500/40 bg-red-950/30 p-3 flex items-start gap-2.5 text-xs text-red-200">
            <AlertTriangle size={16} className="text-red-400 shrink-0 mt-0.5" />
            <span>Suất chiếu đã bắt đầu, kết thúc hoặc bị hủy nên không thể đặt vé.</span>
          </div>
        )}
        {!gapCheck.valid && (
          <div className="rounded-xl border border-amber-500/40 bg-amber-950/30 p-3 flex items-start gap-2.5 text-xs text-amber-200">
            <AlertTriangle size={16} className="text-amber-400 shrink-0 mt-0.5" />
            <span>{gapCheck.message}</span>
          </div>
        )}
        <BookingSummary
          movieTitle={showtime?.movieTitle}
          cinemaName={showtime?.cinemaName}
          roomName={showtime?.roomName}
          date={formatDate(showtime?.startTime)}
          time={formatTime(showtime?.startTime)}
          selectedSeats={selectedSeats}
          ticketTotal={ticketTotal}
          totalPrice={totalPrice}
          onContinue={handleContinue}
          continueLabel="Tiếp tục đến Combo"
          continueLoading={submitting}
          continueDisabled={isShowtimeUnavailable || selectedSeats.length === 0 || !gapCheck.valid}
        />
      </div>
    </div>
  );
};

export default SeatSelectionPage;
