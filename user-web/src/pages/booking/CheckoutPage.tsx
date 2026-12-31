import React, { useEffect, useRef, useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { Clock3, Coins, CreditCard, Gift, ReceiptText, Ticket } from 'lucide-react';
import bookingService from '../../services/bookingService';
import loyaltyService, { type LoyaltyProfile } from '../../services/loyaltyService';
import paymentService from '../../services/paymentService';
import promotionService from '../../services/promotionService';
import useBookingStore from '../../stores/bookingStore';
import usePaymentStore from '../../stores/paymentStore';
import useUIStore from '../../stores/uiStore';
import type { Booking, InitiatePaymentResponse, Promotion } from '../../types';
import PaymentMethodSelector from '../../components/booking/PaymentMethodSelector';
import VoucherBox from '../../components/booking/VoucherBox';
import QRPaymentBox from '../../components/booking/QRPaymentBox';
import Modal from '../../components/common/Modal';
import Button from '../../components/common/Button';
import { PageLoading } from '../../components/common/Loading';
import { formatCurrency, formatDate, formatTime, extractError } from '../../utils/cn';
import type { PaymentMethod } from '../../types';

const sepayStorageKey = (bookingId: string) => `cinemahub_sepay_session_${bookingId}`;

const readStoredSepaySession = (bookingId: string): InitiatePaymentResponse | null => {
  try {
    const raw = sessionStorage.getItem(sepayStorageKey(bookingId));
    if (!raw) return null;
    const parsed = JSON.parse(raw) as InitiatePaymentResponse;
    if (parsed && parsed.orderCode && parsed.qrCode) return parsed;
  } catch {
    // ignore corrupted sessionStorage entry
  }
  return null;
};

const clearStoredSepaySession = (bookingId?: string) => {
  if (!bookingId) return;
  try {
    sessionStorage.removeItem(sepayStorageKey(bookingId));
  } catch {
    // ignore storage errors
  }
};

const CheckoutPage: React.FC = () => {
  const { bookingId } = useParams<{ bookingId: string }>();
  const navigate = useNavigate();
  const { showError, showSuccess, showInfo } = useUIStore();
  const { appliedPromotion, discountAmount, setAppliedPromotion } = useBookingStore();
  const { paymentMethod, setPaymentMethod, setSepayData, orderCode, qrCode, amount, transferContent, paymentStatus, setPaymentStatus, resetPayment } = usePaymentStore();

  const [booking, setBooking] = useState<Booking | null>(null);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  const [savedPromos, setSavedPromos] = useState<Promotion[]>([]);
  const [promoLoading, setPromoLoading] = useState(false);
  const [paying, setPaying] = useState(false);
  const [cancelling, setCancelling] = useState(false);
  const [showQR, setShowQR] = useState(false);
  const [sepayPayment, setSepayPayment] = useState<InitiatePaymentResponse | null>(null);
  const [cancelModal, setCancelModal] = useState(false);
  const [remainingSeconds, setRemainingSeconds] = useState<number | null>(null);
  const [loyaltyProfile, setLoyaltyProfile] = useState<LoyaltyProfile | null>(null);
  const [pointsInput, setPointsInput] = useState('');
  const [redeemingPoints, setRedeemingPoints] = useState(false);
  const [expireRetryTick, setExpireRetryTick] = useState(0);
  const timeoutHandledRef = useRef(false);
  const timeoutBackoffTimerRef = useRef<number | null>(null);
  const isMockEnabled = import.meta.env.VITE_MOCK_PAYMENT === 'true';

  useEffect(() => {
    if (isMockEnabled && !paymentMethod) {
      setPaymentMethod('MOCK');
    }
  }, [isMockEnabled, paymentMethod, setPaymentMethod]);

  const parsedBookingId = bookingId && /^\d+$/.test(bookingId) ? Number(bookingId) : null;
  const validBookingId = parsedBookingId && parsedBookingId > 0 ? parsedBookingId : null;

  useEffect(() => {
    if (!bookingId || !validBookingId) {
      const invalidTimer = window.setTimeout(() => {
        setLoading(false);
        setLoadError('Mã đơn đặt vé không hợp lệ');
      }, 0);
      return () => window.clearTimeout(invalidTimer);
    }
    let active = true;
    const timer = window.setTimeout(() => {
      if (!active) return;
      // Reset stale payment/voucher state from any previous booking
      resetPayment();
      setAppliedPromotion(null, 0);
      setShowQR(false);
      setSepayPayment(null);
      setLoadError(null);
      timeoutHandledRef.current = false;
      if (timeoutBackoffTimerRef.current !== null) {
        window.clearTimeout(timeoutBackoffTimerRef.current);
        timeoutBackoffTimerRef.current = null;
      }
      setLoading(true);

      Promise.all([
        bookingService.getBookingById(validBookingId),
        promotionService.getSavedPromotions().catch(() => []),
        loyaltyService.getMyProfile().catch(() => null),
      ]).then(([b, promos, lp]) => {
        if (!active) return;
        setBooking(b);
        setSavedPromos(Array.isArray(promos) ? promos : []);
        setLoyaltyProfile(lp);
        if (b.status === 'PENDING' || b.status === 'CONFIRMED') {
          const saved = readStoredSepaySession(bookingId);
          if (saved?.qrCode && saved.orderCode && saved.amount === b.totalAmount) {
            setSepayData({
              qrCode: saved.qrCode,
              orderCode: saved.orderCode,
              amount: saved.amount,
              transferContent: saved.transferContent,
            });
            setSepayPayment(saved);
            setPaymentStatus('PENDING');
            setShowQR(true);
          } else if (saved) {
            clearStoredSepaySession(bookingId);
          }
        } else {
          clearStoredSepaySession(bookingId);
        }
      }).catch((err) => {
        if (active) setLoadError(extractError(err));
      }).finally(() => {
        if (active) setLoading(false);
      });
    }, 0);

    return () => {
      active = false;
      window.clearTimeout(timer);
      if (timeoutBackoffTimerRef.current !== null) {
        window.clearTimeout(timeoutBackoffTimerRef.current);
        timeoutBackoffTimerRef.current = null;
      }
      resetPayment();
    };
  }, [bookingId, validBookingId, resetPayment, setAppliedPromotion, setPaymentStatus, setSepayData]);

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

    const syncRemaining = () => {
      setRemainingSeconds(Math.max(0, Math.ceil((expiresAtMs - Date.now()) / 1000)));
    };

    const initialTimer = window.setTimeout(syncRemaining, 0);
    const intervalId = window.setInterval(syncRemaining, 1000);
    return () => {
      window.clearTimeout(initialTimer);
      window.clearInterval(intervalId);
    };
  }, [booking?.expiresAt, booking?.status]);

  useEffect(() => {
    if (!bookingId || !validBookingId || !booking || remainingSeconds !== 0 || timeoutHandledRef.current) return;
    if (booking.status !== 'PENDING' && booking.status !== 'CONFIRMED') return;

    timeoutHandledRef.current = true;
    const scheduleRetry = () => {
      if (timeoutBackoffTimerRef.current !== null) {
        window.clearTimeout(timeoutBackoffTimerRef.current);
      }
      timeoutBackoffTimerRef.current = window.setTimeout(() => {
        timeoutBackoffTimerRef.current = null;
        timeoutHandledRef.current = false;
        setExpireRetryTick((t) => t + 1);
      }, 8000);
    };

    void bookingService.expireBooking(validBookingId)
      .then(() => {
        clearStoredSepaySession(bookingId);
        setBooking((current) => current ? { ...current, status: 'EXPIRED' } : current);
        setShowQR(false);
        setPaying(false);
        showError('Booking đã quá thời gian thanh toán và đã được hủy tự động');
      })
      .catch(async () => {
        // Re-sync actual server status with backoff to avoid client clock-skew request storms (UW-2, UW-5)
        try {
          const fresh = await bookingService.getBookingById(validBookingId);
          setBooking(fresh);
          if (fresh.status === 'PAID' || fresh.status === 'CHECKED_IN' || fresh.status === 'COMPLETED') {
            clearStoredSepaySession(bookingId);
            setShowQR(false);
            setPaying(false);
            navigate(`/payment/result?bookingId=${validBookingId}`);
            return;
          }
          if (fresh.status === 'EXPIRED' || fresh.status === 'CANCELLED' || fresh.status === 'REFUNDED') {
            clearStoredSepaySession(bookingId);
            setShowQR(false);
            setPaying(false);
            if (fresh.status !== 'REFUNDED') {
              showError('Booking đã quá thời gian thanh toán và đã được hủy tự động');
            }
          } else {
            scheduleRetry();
          }
        } catch {
          scheduleRetry();
        }
      });
  }, [booking, bookingId, validBookingId, remainingSeconds, expireRetryTick, navigate, showError]);

  // Polling for VietQR status (backend provider: SePay) — sequential timeout prevents overlapping calls
  useEffect(() => {
    if (!showQR || !orderCode) return;
    let cancelled = false;
    let timerId: number | undefined;

    const poll = async () => {
      try {
        const res = await paymentService.checkSepayStatus(orderCode);
        if (cancelled) return;
        if (res.status === 'SUCCESS') {
          clearStoredSepaySession(bookingId);
          setPaymentStatus('SUCCESS');
          navigate('/payment/result?status=success&bookingId=' + bookingId);
          return;
        }
        if (res.status === 'EXPIRED') {
          clearStoredSepaySession(bookingId);
          setPaymentStatus('EXPIRED');
          setShowQR(false);
          showError('Mã QR thanh toán đã hết hạn');
          return;
        }
        if (res.status === 'FAILED') {
          setPaymentStatus('FAILED');
          return;
        }
      } catch {
        // continue polling on transient errors
      }
      if (!cancelled) {
        timerId = window.setTimeout(poll, 5000);
      }
    };

    timerId = window.setTimeout(poll, 5000);
    return () => {
      cancelled = true;
      if (timerId !== undefined) window.clearTimeout(timerId);
    };
  }, [showQR, orderCode, bookingId, navigate, setPaymentStatus, showError]);

  const clearActiveSepayQR = () => {
    clearStoredSepaySession(bookingId);
    setShowQR(false);
    setSepayPayment(null);
    resetPayment();
  };

  const handleApplyPromo = async (code: string) => {
    if (!validBookingId) return;
    setPromoLoading(true);
    try {
      const res = await promotionService.applyPromotion({ bookingId: validBookingId, code });
      clearActiveSepayQR();
      const promo = savedPromos.find((p) => p.code === code) || { id: 0, code, name: code, discountType: 'FIXED' as const, discountValue: res.discountAmount };
      const updatedBooking = await bookingService.getBookingById(validBookingId);
      setBooking(updatedBooking);
      const appliedDiscount = updatedBooking.discountAmount || res.discountAmount;
      setAppliedPromotion(promo, appliedDiscount);
      showSuccess(`Áp dụng voucher thành công! Giảm ${formatCurrency(appliedDiscount)}`);
    } catch (err) { showError(extractError(err)); throw err; }
    finally { setPromoLoading(false); }
  };

  const handleRedeemPoints = async () => {
    if (!validBookingId) return;
    const pts = Number(pointsInput);
    if (!Number.isInteger(pts) || pts <= 0) {
      showError('Vui lòng nhập số điểm hợp lệ (> 0)');
      return;
    }
    setRedeemingPoints(true);
    try {
      const res = await loyaltyService.redeemPoints(validBookingId, pts);
      clearActiveSepayQR();
      const refreshedBooking = await bookingService.getBookingById(validBookingId);
      setBooking(refreshedBooking);
      setLoyaltyProfile((prev) => prev ? { ...prev, currentPoints: res.remainingPoints } : prev);
      setPointsInput('');
      showSuccess(`Đã đổi ${res.pointsUsed} điểm, giảm ${formatCurrency(res.pointsDiscount)}!`);
    } catch (err) {
      showError(extractError(err));
    } finally {
      setRedeemingPoints(false);
    }
  };

  const handlePay = async () => {
    if (!validBookingId) return;
    if (isTerminalOrExpired) { showError('Đơn đặt vé không còn ở trạng thái chờ thanh toán'); return; }
    if (finalTotal === 0) {
      setPaying(true);
      try {
        await paymentService.confirmFreeBooking(validBookingId);
        clearStoredSepaySession(bookingId);
        navigate(`/payment/result?bookingId=${validBookingId}`);
      } catch (err) {
        showError(extractError(err));
      } finally {
        setPaying(false);
      }
      return;
    }
    if (!paymentMethod) { showError('Vui lòng chọn phương thức thanh toán'); return; }
    setPaying(true);
    try {
      if (paymentMethod === 'MOCK') {
        await paymentService.mockSuccess(validBookingId);
        clearStoredSepaySession(bookingId);
        navigate(`/payment/result?bookingId=${validBookingId}`);
        return;
      }
      if (paymentMethod === 'SEPAY') {
        const res = await paymentService.createSepayPayment({ bookingId: validBookingId });
        if (!res.qrCode) {
          showError('Không nhận được ảnh QR thanh toán từ hệ thống. Vui lòng thử lại.');
          return;
        }
        setSepayData({ qrCode: res.qrCode, orderCode: res.orderCode, amount: res.amount, transferContent: res.transferContent });
        setSepayPayment(res);
        setPaymentStatus('PENDING');
        setShowQR(true);
        if (bookingId) {
          try {
            sessionStorage.setItem(sepayStorageKey(bookingId), JSON.stringify(res));
          } catch {
            // ignore storage quota errors
          }
        }
        return;
      }
      // Napas (backend provider: payOS, internal method code: VNPAY)
      const resultUrl = `${window.location.origin}/payment/result?bookingId=${validBookingId}`;
      const res = await paymentService.initiatePayment({
        bookingId: validBookingId,
        method: 'VNPAY',
        returnUrl: resultUrl,
        cancelUrl: resultUrl,
      });
      if (!res.paymentUrl) {
        showError('Không nhận được liên kết cổng thanh toán từ hệ thống. Vui lòng thử lại.');
        return;
      }
      let parsed: URL | null = null;
      try {
        parsed = new URL(res.paymentUrl, window.location.origin);
      } catch {
        parsed = null;
      }
      if (
        parsed &&
        (parsed.protocol === 'https:' ||
          (parsed.protocol === 'http:' && (parsed.hostname === 'localhost' || parsed.hostname === '127.0.0.1')))
      ) {
        window.location.href = parsed.toString();
      } else {
        showError('URL cổng thanh toán không hợp lệ');
      }
    } catch (err) { showError(extractError(err)); }
    finally { setPaying(false); }
  };

  const handleCancel = async () => {
    if (cancelling || paying) return;
    setCancelling(true);
    try {
      await bookingService.cancelBooking(Number(bookingId));
      clearStoredSepaySession(bookingId);
      showSuccess('Đã hủy booking');
      navigate('/movies');
    } catch (err) { showError(extractError(err)); }
    finally {
      setCancelling(false);
      setCancelModal(false);
    }
  };

  if (loading) return <PageLoading />;

  if (loadError || !booking) {
    return (
      <div className="max-w-xl mx-auto px-4 py-16 text-center space-y-4">
        <p className="text-red-400 font-semibold">{loadError || 'Không tìm thấy đơn đặt vé'}</p>
        <Button variant="secondary" onClick={() => navigate('/my-bookings')}>Về danh sách vé của tôi</Button>
      </div>
    );
  }

  const effectiveDiscount = discountAmount || booking?.discountAmount || 0;
  const pointsDiscount = booking?.pointsDiscount || 0;
  const baseTotal = (booking?.ticketTotal || 0) + (booking?.comboTotal || 0);
  const finalTotal = booking?.totalAmount ?? Math.max(0, baseTotal - effectiveDiscount - pointsDiscount);
  const isTerminal = ['PAID', 'CHECKED_IN', 'COMPLETED', 'CANCELLED', 'EXPIRED', 'REFUNDED'].includes(booking.status);
  const isExpired = booking?.status === 'EXPIRED' || remainingSeconds === 0;
  const isTerminalOrExpired = isTerminal || isExpired;
  const formattedRemaining = remainingSeconds === null
    ? '--:--'
    : `${String(Math.floor(remainingSeconds / 60)).padStart(2, '0')}:${String(remainingSeconds % 60).padStart(2, '0')}`;
  const sepayQrCode = sepayPayment?.qrCode || qrCode || undefined;
  const sepayOrderCode = sepayPayment?.orderCode || orderCode || undefined;
  const sepayAmount = sepayPayment?.amount || amount || undefined;
  const sepayTransferContent = sepayPayment?.transferContent || transferContent || undefined;

  return (
    <div className="max-w-5xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <h1 className="text-2xl font-bold text-white mb-8 inline-flex items-center gap-3"><CreditCard size={26} className="text-primary-400" aria-hidden="true" />Thanh toán</h1>

      {booking && (booking.status === 'PENDING' || booking.status === 'CONFIRMED' || booking.status === 'EXPIRED') && (
        <div className={`mb-6 rounded-lg border px-5 py-4 ${isExpired ? 'border-red-500/40 bg-red-500/10' : 'border-primary-500/30 bg-primary-500/10'}`}>
          <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <div className="inline-flex items-center gap-3">
              <Clock3 size={22} className={isExpired ? 'text-red-300' : 'text-primary-300'} aria-hidden="true" />
              <div>
                <p className="text-sm font-semibold text-white">{isExpired ? 'Booking đã hết hạn thanh toán' : 'Thời gian giữ ghế còn lại'}</p>
                <p className="text-xs text-dark-300">Hệ thống tự động hủy booking sau 10 phút nếu chưa thanh toán.</p>
              </div>
            </div>
            <div className={`font-mono text-2xl font-bold tabular-nums ${isExpired ? 'text-red-300' : 'text-primary-300'}`}>
              {formattedRemaining}
            </div>
          </div>
        </div>
      )}

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Left column */}
        <div className="lg:col-span-2 space-y-5">
          {/* Ticket info */}
          {booking && (
            <div className="glass-card p-5">
              <h3 className="text-white font-bold mb-4 inline-flex items-center gap-2"><Ticket size={18} className="text-primary-400" aria-hidden="true" />Thông tin vé</h3>
              <div className="space-y-2 text-sm">
                {[
                  { label: 'Phim', value: booking.movieTitle },
                  { label: 'Rạp', value: booking.cinemaName },
                  { label: 'Phòng', value: booking.roomName },
                  { label: 'Suất chiếu', value: booking.startTime ? `${formatDate(booking.startTime)} ${formatTime(booking.startTime)}` : '' },
                  { label: 'Ghế', value: booking.seatNumbers?.join(', ') },
                ].filter((i) => i.value).map((item) => (
                  <div key={item.label} className="flex justify-between">
                    <span className="text-dark-400">{item.label}</span>
                    <span className="text-white font-medium">{item.value}</span>
                  </div>
                ))}
                {booking.combos && booking.combos.length > 0 && (
                  <div className="flex justify-between">
                    <span className="text-dark-400">Combo</span>
                    <span className="text-white">{booking.combos.map((c) => `${c.quantity}x ${c.comboName || c.comboId}`).join(', ')}</span>
                  </div>
                )}
              </div>
            </div>
          )}

          {/* Voucher */}
          <div className="glass-card p-5">
            <h3 className="text-white font-bold mb-4 inline-flex items-center gap-2"><Gift size={18} className="text-primary-400" aria-hidden="true" />Voucher</h3>
            <VoucherBox
              savedPromotions={savedPromos}
              appliedCode={appliedPromotion?.code}
              onApply={handleApplyPromo}
              onRemove={() => {
                if ((booking?.discountAmount || 0) > 0) {
                  showInfo('Mã giảm giá đã áp dụng cho đơn này; hủy đơn nếu bạn muốn đổi voucher khác.');
                  return;
                }
                setAppliedPromotion(null, 0);
              }}
              loading={promoLoading}
            />
          </div>

          {/* Loyalty Point Redemption */}
          {loyaltyProfile && loyaltyProfile.currentPoints > 0 && booking && (booking.status === 'PENDING' || booking.status === 'CONFIRMED') && (
            <div className="glass-card p-5">
              <h3 className="text-white font-bold mb-2 inline-flex items-center gap-2">
                <Coins size={18} className="text-amber-400" aria-hidden="true" />Đổi điểm thưởng ({loyaltyProfile.currentPoints.toLocaleString('vi-VN')} điểm khả dụng)
              </h3>
              {(booking.pointsUsed || 0) > 0 ? (
                <p className="text-sm text-emerald-400">
                  Đã áp dụng {booking.pointsUsed} điểm (-{formatCurrency(pointsDiscount)}).
                </p>
              ) : (
                <div className="space-y-3 mt-2">
                  <p className="text-xs text-dark-400">
                    1 điểm = {formatCurrency(loyaltyProfile.config.pointRedeemValueVnd)} (giảm tối đa {loyaltyProfile.config.maxRedeemPercent}% giá trị đơn sau voucher).
                  </p>
                  <div className="flex gap-2">
                    <input
                      type="number"
                      min={1}
                      max={loyaltyProfile.currentPoints}
                      value={pointsInput}
                      onChange={(e) => setPointsInput(e.target.value)}
                      placeholder="Nhập số điểm muốn đổi..."
                      className="flex-1 rounded-xl border border-dark-700 bg-dark-900 px-3 py-2 text-sm text-white placeholder-dark-500 focus:border-primary-500 focus:outline-none"
                    />
                    <Button
                      variant="secondary"
                      loading={redeemingPoints}
                      disabled={isExpired || redeemingPoints || !pointsInput}
                      onClick={handleRedeemPoints}
                    >
                      Áp dụng
                    </Button>
                  </div>
                </div>
              )}
            </div>
          )}

          {/* Payment method */}
          {!showQR && (
            <div className="glass-card p-5">
              <h3 className="text-white font-bold mb-4 inline-flex items-center gap-2"><CreditCard size={18} className="text-primary-400" aria-hidden="true" />Phương thức thanh toán</h3>
              {isMockEnabled && (
                <p className="mb-3 text-xs leading-relaxed text-amber-200/90">
                  Môi trường Demo: Vui lòng chọn <span className="font-semibold text-white">Thanh toán mô phỏng (Demo)</span> để hoàn tất đặt vé. Không phát sinh giao dịch tiền thật.
                </p>
              )}
              <PaymentMethodSelector
                selected={paymentMethod}
                onSelect={(m: PaymentMethod) => setPaymentMethod(m)}
                showMock={isMockEnabled}
              />
            </div>
          )}

          {/* QR box */}
          {showQR && (
            <div className="space-y-3">
              <QRPaymentBox
                qrCode={sepayQrCode}
                orderCode={sepayOrderCode}
                amount={sepayAmount}
                transferContent={sepayTransferContent}
                status={String(paymentStatus) === 'SUCCESS' ? 'PAID' : String(paymentStatus) === 'FAILED' ? 'FAILED' : 'PENDING'}
              />
              {String(paymentStatus) === 'FAILED' && (
                <div className="flex justify-center">
                  <Button
                    variant="secondary"
                    size="sm"
                    onClick={() => {
                      clearStoredSepaySession(bookingId);
                      setShowQR(false);
                      setSepayPayment(null);
                      setPaymentStatus('PENDING');
                    }}
                  >
                    Thử lại / Đổi phương thức thanh toán
                  </Button>
                </div>
              )}
            </div>
          )}
        </div>

        {/* Right column — price summary */}
        <div className="space-y-4">
          <div className="glass-card p-5">
            <h3 className="text-white font-bold mb-4 inline-flex items-center gap-2"><ReceiptText size={18} className="text-primary-400" aria-hidden="true" />Tổng tiền</h3>
            <div className="space-y-2 text-sm">
              <div className="flex justify-between text-dark-300">
                <span>Giá vé</span>
                <span>{formatCurrency(booking?.ticketTotal || 0)}</span>
              </div>
              {(booking?.comboTotal || 0) > 0 && (
                <div className="flex justify-between text-dark-300">
                  <span>Combo</span>
                  <span>{formatCurrency(booking?.comboTotal || 0)}</span>
                </div>
              )}
              {effectiveDiscount > 0 && (
                <div className="flex justify-between text-green-400">
                  <span>Giảm giá voucher</span>
                  <span>-{formatCurrency(effectiveDiscount)}</span>
                </div>
              )}
              {pointsDiscount > 0 && (
                <div className="flex justify-between text-amber-400">
                  <span>Đổi điểm thưởng</span>
                  <span>-{formatCurrency(pointsDiscount)}</span>
                </div>
              )}
              <div className="flex justify-between text-white font-bold text-lg border-t border-white/10 pt-3 mt-2">
                <span>Tổng thanh toán</span>
                <span className="text-primary-400">{formatCurrency(Math.max(0, finalTotal))}</span>
              </div>
            </div>
          </div>

          {!showQR && (
            <Button variant="primary" fullWidth size="lg" onClick={handlePay} loading={paying} disabled={isTerminalOrExpired || (finalTotal > 0 && !paymentMethod)}>
              {isExpired ? 'Booking đã hết hạn' : isTerminal ? 'Đơn đã hoàn tất / đã hủy' : finalTotal === 0 ? 'Xác nhận đơn 0đ' : 'Thanh toán ngay'}
            </Button>
          )}

          <Button
            variant="secondary"
            fullWidth
            size="sm"
            onClick={() => setCancelModal(true)}
            disabled={isTerminalOrExpired || paying || cancelling}
            className="text-dark-200 hover:text-white"
          >
            Hủy booking
          </Button>
        </div>
      </div>

      <Modal isOpen={cancelModal} onClose={() => { if (!cancelling) setCancelModal(false); }} title="Xác nhận hủy booking"
        footer={
          <div className="flex gap-3">
            <Button variant="secondary" fullWidth onClick={() => setCancelModal(false)} disabled={cancelling}>Không</Button>
            <Button variant="danger" fullWidth onClick={handleCancel} loading={cancelling} disabled={cancelling}>Có, hủy vé</Button>
          </div>
        }
      >
        <p className="text-dark-300">Bạn có chắc muốn hủy đặt vé này không?</p>
        <p className="text-dark-400 text-sm mt-2">Ghế đã chọn sẽ được giải phóng và không thể hoàn tác.</p>
      </Modal>
    </div>
  );
};

export default CheckoutPage;
