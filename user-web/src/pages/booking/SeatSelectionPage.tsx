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
  const isMountedRef = useRef(true);
  const sseRetryCountRef = useRef(0);

  const loadSeats = useCallback(async (stId: number) => {
    try {
      const data = await seatService.getSeatsByShowtime(stId);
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

  const connectSSERef = useRef<(stId: number) => void>(() => {});

  // Khởi tạo SSE với cơ chế retry và fallback polling
  const connectSSE = useCallback((stId: number) => {
    if (!isMountedRef.current) return;
    if (eventSourceRef.current) {
      eventSourceRef.current.close();
    }

    const es = new EventSource(`${BASE_URL}/seats/showtime/${stId}/stream`, { withCredentials: true });
    eventSourceRef.current = es;

    es.addEventListener('seat-update', applySeatUpdate);

    es.addEventListener('connected', () => {
      sseRetryCountRef.current = 0;
      if (fallbackPollingRef.current) {
        clearInterval(fallbackPollingRef.current);
        fallbackPollingRef.current = null;
      }
    });

    es.onerror = () => {
      es.close();
      if (!isMountedRef.current) return;
      sseRetryCountRef.current += 1;

      if (sseRetryCountRef.current >= SSE_MAX_RETRIES) {
        if (!fallbackPollingRef.current) {
          fallbackPollingRef.current = setInterval(() => loadSeats(stId), FALLBACK_POLL_INTERVAL);
        }
      } else {
        if (reconnectTimerRef.current) {
          clearTimeout(reconnectTimerRef.current);
        }
        reconnectTimerRef.current = setTimeout(() => {
          reconnectTimerRef.current = null;
          if (isMountedRef.current) connectSSERef.current(stId);
        }, 3000);
      }
    };
  }, [applySeatUpdate, loadSeats]);

  useEffect(() => {
    connectSSERef.current = connectSSE;
  }, [connectSSE]);

  useEffect(() => {
    if (!showtimeId) return;
    isMountedRef.current = true;
    sseRetryCountRef.current = 0;
    resetBooking();
    setShowtimeId(Number(showtimeId));

    Promise.all([
      showtimeService.getShowtimeById(Number(showtimeId)).catch(() => null),
      seatService.getSeatsByShowtime(Number(showtimeId)),
    ]).then(([st, seatData]) => {
      if (!isMountedRef.current) return;
      if (st) setShowtime(st);
      setSeats(Array.isArray(seatData) ? seatData : []);
    }).catch(() => {
      if (isMountedRef.current) setError('Không thể tải sơ đồ ghế');
    }).finally(() => {
      if (isMountedRef.current) setLoading(false);
    });

    connectSSE(Number(showtimeId));

    return () => {
      isMountedRef.current = false;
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
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [showtimeId]);

  const gapCheck = useMemo(
    () => validateNoSingleSeatGap(seats, selectedSeats),
    [seats, selectedSeats]
  );

  const handleContinue = async () => {
    if (!selectedSeats.length) { showError('Vui lòng chọn ít nhất 1 ghế'); return; }
    if (!gapCheck.valid) {
      showError(gapCheck.message || 'Không được để trống 1 ghế lẻ khi chọn ghế');
      return;
    }
    setSubmitting(true);
    try {
      const booking = await bookingService.createBooking({
        showtimeId: Number(showtimeId),
        seatIds: selectedSeats.map((s) => s.id),
      });
      setBookingId(booking.id);
      navigate(`/booking/${booking.id}/combos`);
    } catch (err) {
      showError(extractError(err));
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
          continueDisabled={selectedSeats.length === 0 || !gapCheck.valid}
        />
      </div>
    </div>
  );
};

export default SeatSelectionPage;
