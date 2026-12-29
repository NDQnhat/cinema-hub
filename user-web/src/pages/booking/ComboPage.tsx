import React, { useEffect, useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { AlertTriangle, Clock3, Popcorn, Trash2 } from 'lucide-react';
import comboService from '../../services/comboService';
import bookingService from '../../services/bookingService';
import useBookingStore from '../../stores/bookingStore';
import useUIStore from '../../stores/uiStore';
import type { Booking, Combo } from '../../types';
import ComboCard from '../../components/booking/ComboCard';
import BookingSummary from '../../components/booking/BookingSummary';
import Button from '../../components/common/Button';
import ErrorState from '../../components/common/ErrorState';
import { SectionLoading } from '../../components/common/Loading';
import { extractError } from '../../utils/cn';

const clearStoredSepaySession = (bookingId?: string) => {
  if (!bookingId) return;
  try {
    sessionStorage.removeItem(`cinemahub_sepay_session_${bookingId}`);
  } catch {
    // ignore storage errors
  }
};

const ComboPage: React.FC = () => {
  const { bookingId } = useParams<{ bookingId: string }>();
  const navigate = useNavigate();
  const { showError } = useUIStore();
  const { selectedSeats, selectedCombos, ticketTotal, updateComboQuantity, setSelectedCombos, setComboTotal } = useBookingStore();
  const hydratedRef = React.useRef(false);
  const [combos, setCombos] = useState<Combo[]>([]);
  const [booking, setBooking] = useState<Booking | null>(null);
  const [fallbackTicketTotal, setFallbackTicketTotal] = useState<number>(0);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [remainingSeconds, setRemainingSeconds] = useState<number | null>(null);
  const [submitting, setSubmitting] = useState(false);

  const parsedBookingId = bookingId && /^\d+$/.test(bookingId) ? Number(bookingId) : null;
  const validBookingId = parsedBookingId && parsedBookingId > 0 ? parsedBookingId : null;

  useEffect(() => {
    hydratedRef.current = false;
    if (!validBookingId) {
      const invalidTimer = window.setTimeout(() => {
        setLoadError('Mã đơn đặt vé không hợp lệ');
        setLoading(false);
      }, 0);
      return () => window.clearTimeout(invalidTimer);
    }
    let cancelled = false;
    const startTimer = window.setTimeout(() => {
      if (cancelled) return;
      setLoading(true);
      setLoadError(null);
      Promise.all([
        comboService.getCombos(),
        bookingService.getBookingById(validBookingId),
      ])
        .then(([d, b]) => {
          if (cancelled) return;
          setCombos(Array.isArray(d) ? d.filter((c) => c.isAvailable) : []);
          setBooking(b);
          if (b.ticketTotal) setFallbackTicketTotal(b.ticketTotal);
          if (!hydratedRef.current) {
            hydratedRef.current = true;
            if (b.combos && b.combos.length > 0 && useBookingStore.getState().selectedCombos.length === 0) {
              setSelectedCombos(b.combos.map((c) => ({ comboId: c.comboId, quantity: c.quantity })));
            }
          }
        })
        .catch((err) => {
          if (!cancelled) setLoadError(extractError(err) || 'Không thể tải danh sách combo');
        })
        .finally(() => {
          if (!cancelled) setLoading(false);
        });
    }, 0);
    return () => {
      cancelled = true;
      window.clearTimeout(startTimer);
    };
  }, [validBookingId, setSelectedCombos]);

  useEffect(() => {
    if (!booking?.expiresAt || !['PENDING', 'CONFIRMED'].includes(booking.status)) {
      const clearTimer = window.setTimeout(() => setRemainingSeconds(null), 0);
      return () => window.clearTimeout(clearTimer);
    }
    const expiresAtMs = new Date(booking.expiresAt).getTime();
    if (Number.isNaN(expiresAtMs)) {
      const clearTimer = window.setTimeout(() => setRemainingSeconds(null), 0);
      return () => window.clearTimeout(clearTimer);
    }
    const sync = () => {
      setRemainingSeconds(Math.max(0, Math.ceil((expiresAtMs - Date.now()) / 1000)));
    };
    const initTimer = window.setTimeout(sync, 0);
    const id = window.setInterval(sync, 1000);
    return () => {
      window.clearTimeout(initTimer);
      window.clearInterval(id);
    };
  }, [booking?.expiresAt, booking?.status]);

  const effectiveTicketTotal = selectedSeats.length > 0 ? ticketTotal : fallbackTicketTotal;

  const isTerminal = Boolean(
    booking && ['PAID', 'CHECKED_IN', 'COMPLETED', 'CANCELLED', 'EXPIRED', 'REFUNDED'].includes(booking.status)
  );
  const isExpired = booking?.status === 'EXPIRED' || remainingSeconds === 0;
  const isLocked = isTerminal || isExpired || Boolean(loadError);

  const unavailableSelected = selectedCombos.filter(
    (sel) => sel.quantity > 0 && !combos.some((cb) => cb.id === sel.comboId)
  );

  // Sync combo total into store
  const comboTotal = selectedCombos.reduce((sum, c) => {
    const price = combos.find((cb) => cb.id === c.comboId)?.price || 0;
    return sum + price * c.quantity;
  }, 0);

  useEffect(() => {
    setComboTotal(comboTotal);
  }, [comboTotal, setComboTotal]);

  const handleContinue = async () => {
    if (!validBookingId || submitting || isLocked) return;
    if (unavailableSelected.length > 0) {
      showError('Vui lòng xóa các combo đã ngừng bán trước khi tiếp tục');
      return;
    }
    setSubmitting(true);
    try {
      const items = selectedCombos.filter((c) => c.quantity > 0);
      await comboService.replaceBookingCombos(validBookingId, items);
      clearStoredSepaySession(bookingId);
      navigate(`/booking/${validBookingId}/checkout`);
    } catch (err) {
      showError(extractError(err));
    } finally {
      setSubmitting(false);
    }
  };

  const handleSkip = async () => {
    if (!validBookingId || submitting || isLocked) return;
    setSubmitting(true);
    try {
      await comboService.replaceBookingCombos(validBookingId, []);
      setSelectedCombos([]);
      clearStoredSepaySession(bookingId);
      navigate(`/booking/${validBookingId}/checkout`);
    } catch (err) {
      showError(extractError(err));
    } finally {
      setSubmitting(false);
    }
  };

  const getQty = (comboId: number) => selectedCombos.find((c) => c.comboId === comboId)?.quantity || 0;
  const formattedRemaining = remainingSeconds === null
    ? null
    : `${String(Math.floor(remainingSeconds / 60)).padStart(2, '0')}:${String(remainingSeconds % 60).padStart(2, '0')}`;

  if (loadError) {
    return (
      <div className="max-w-xl mx-auto px-4 py-12">
        <ErrorState description={loadError} onRetry={() => navigate('/my-bookings')} />
      </div>
    );
  }

  return (
    <div className="flex flex-col lg:flex-row min-h-[calc(100vh-56px)]">
      {/* Main */}
      <div className="flex-1 p-4 lg:p-8">
        <div className="flex flex-wrap items-center justify-between gap-3 mb-6">
          <h2 className="text-2xl font-bold text-white inline-flex items-center gap-3"><Popcorn size={26} className="text-primary-400" aria-hidden="true" />Chọn bắp nước</h2>
          {formattedRemaining && (
            <div className={`inline-flex items-center gap-2 rounded-lg border px-3 py-1.5 text-sm font-mono font-bold ${isExpired ? 'border-red-500/40 bg-red-500/10 text-red-300' : 'border-primary-500/30 bg-primary-500/10 text-primary-300'}`}>
              <Clock3 size={15} aria-hidden="true" />
              {formattedRemaining}
            </div>
          )}
        </div>

        {isLocked && booking && (
          <div className="mb-4 rounded-xl border border-amber-500/40 bg-amber-950/30 px-4 py-3 text-sm text-amber-200 flex items-center justify-between gap-3">
            <span>Đơn đặt vé đang ở trạng thái <strong>{booking.status}</strong> hoặc đã hết hạn thanh toán, không thể chỉnh sửa combo.</span>
            <Button variant="secondary" size="sm" onClick={() => navigate(`/my-bookings/${booking.id}`)}>Xem đơn</Button>
          </div>
        )}

        {unavailableSelected.length > 0 && (
          <div className="mb-4 rounded-xl border border-red-500/40 bg-red-950/30 p-4 text-sm text-red-200 space-y-2">
            <p className="font-semibold inline-flex items-center gap-2">
              <AlertTriangle size={16} aria-hidden="true" />
              Một số combo đã chọn hiện không còn mở bán:
            </p>
            <div className="space-y-1.5">
              {unavailableSelected.map((sel) => (
                <div key={sel.comboId} className="flex items-center justify-between rounded-lg bg-black/20 px-3 py-1.5">
                  <span>Combo #{sel.comboId} (SL: {sel.quantity})</span>
                  <button
                    type="button"
                    onClick={() => updateComboQuantity(sel.comboId, 0)}
                    className="inline-flex items-center gap-1 text-xs text-red-300 hover:text-white"
                  >
                    <Trash2 size={13} aria-hidden="true" /> Xóa
                  </button>
                </div>
              ))}
            </div>
          </div>
        )}

        {loading ? <SectionLoading /> : combos.length === 0 ? (
          <div className="text-dark-400 text-center py-12">Hiện không có combo nào</div>
        ) : (
          <div className="space-y-3">
            {combos.map((combo) => (
              <ComboCard
                key={combo.id}
                combo={combo}
                quantity={getQty(combo.id)}
                onIncrease={() => !isLocked && updateComboQuantity(combo.id, getQty(combo.id) + 1)}
                onDecrease={() => !isLocked && updateComboQuantity(combo.id, getQty(combo.id) - 1)}
              />
            ))}
          </div>
        )}
      </div>

      {/* Sidebar */}
      <div className="lg:w-80 p-4 lg:p-6 border-t lg:border-t-0 lg:border-l border-white/5">
        <BookingSummary
          selectedSeats={selectedSeats}
          selectedCombos={selectedCombos}
          combos={combos}
          ticketTotal={effectiveTicketTotal}
          comboTotal={comboTotal}
          totalPrice={effectiveTicketTotal + comboTotal}
          onContinue={handleContinue}
          continueLabel="Tiếp tục đến Thanh toán"
          continueLoading={submitting}
          continueDisabled={loading || submitting || isLocked || unavailableSelected.length > 0}
          extraActions={
            <Button variant="ghost" size="sm" fullWidth onClick={handleSkip} disabled={loading || submitting || isLocked} className="text-dark-400 mt-2">
              Bỏ qua combo
            </Button>
          }
        />
      </div>
    </div>
  );
};

export default ComboPage;
