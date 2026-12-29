import React, { useEffect, useState } from 'react';
import { useSearchParams, useNavigate } from 'react-router-dom';
import { Check, LoaderCircle, Printer, X } from 'lucide-react';
import bookingService from '../../services/bookingService';
import paymentService from '../../services/paymentService';
import type { Booking } from '../../types';
import TicketQRCode from '../../components/user/TicketQRCode';
import { PageLoading } from '../../components/common/Loading';
import { formatCurrency, formatDate, formatTime } from '../../utils/cn';
import { printBookingTicket } from '../../utils/ticketPrint';
import Button from '../../components/common/Button';

const MAX_POLL_ATTEMPTS = 10;

const PaymentResultContent: React.FC<{
  bookingId: string | null;
  payosOrderCode: string | null;
  payosCancel: string | null;
}> = ({ bookingId, payosOrderCode, payosCancel }) => {
  const navigate = useNavigate();

  const [booking, setBooking] = useState<Booking | null>(null);
  const [loading, setLoading] = useState(true);
  const [checkedStatus, setCheckedStatus] = useState<string | null>(null);
  const [pollExhausted, setPollExhausted] = useState(false);
  const [fetchError, setFetchError] = useState<{ status?: number; message: string } | null>(null);

  // Chỉ tin trạng thái đã được xác thực từ Backend (booking.status / checkPayosStatus)
  const backendBookingStatus = booking?.status?.toUpperCase() || '';
  const backendPaymentStatus = (checkedStatus || '').toUpperCase();

  const isRefunded = backendBookingStatus === 'REFUNDED';

  const isSuccess =
    !isRefunded &&
    (backendBookingStatus === 'PAID' ||
      backendBookingStatus === 'CHECKED_IN' ||
      backendBookingStatus === 'COMPLETED' ||
      backendPaymentStatus === 'SUCCESS' ||
      backendPaymentStatus === 'PAID');

  const isFailed =
    !isSuccess &&
    !isRefunded &&
    (payosCancel === 'true' ||
      backendBookingStatus === 'CANCELLED' ||
      backendBookingStatus === 'EXPIRED' ||
      backendPaymentStatus === 'FAILED' ||
      backendPaymentStatus === 'CANCELLED' ||
      backendPaymentStatus === 'EXPIRED' ||
      (!bookingId && !payosOrderCode));

  useEffect(() => {
    let active = true;
    let pollTimer: ReturnType<typeof setTimeout> | null = null;
    let attempts = 0;

    const verify = async () => {
      try {
        let verifiedPaymentStatus: string | null = null;
        let payosError: unknown = null;
        if (payosOrderCode) {
          try {
            const paymentStatus = await paymentService.checkPayosStatus(payosOrderCode);
            verifiedPaymentStatus = paymentStatus.status;
            if (active) setCheckedStatus(paymentStatus.status);
          } catch (err) {
            // Do not let a stale/invalid orderCode prevent reading authoritative booking status (UW-4)
            payosError = err;
          }
        }
        let loadedBooking: Booking | null = null;
        if (bookingId) {
          loadedBooking = await bookingService.getBookingById(Number(bookingId));
          if (active) setBooking(loadedBooking);
        } else if (payosError) {
          throw payosError;
        }

        const bStatus = loadedBooking?.status?.toUpperCase() || '';
        const pStatus = (verifiedPaymentStatus || '').toUpperCase();
        const done =
          bStatus === 'PAID' ||
          bStatus === 'CHECKED_IN' ||
          bStatus === 'COMPLETED' ||
          bStatus === 'CANCELLED' ||
          bStatus === 'EXPIRED' ||
          bStatus === 'REFUNDED' ||
          pStatus === 'SUCCESS' ||
          pStatus === 'PAID' ||
          pStatus === 'FAILED' ||
          pStatus === 'CANCELLED' ||
          payosCancel === 'true';

        if (!done && active) {
          attempts += 1;
          if (attempts < MAX_POLL_ATTEMPTS) {
            pollTimer = setTimeout(verify, 3000);
          } else {
            setPollExhausted(true);
          }
        }
      } catch (err) {
        if (active) {
          const statusCode = (err as { response?: { status?: number } })?.response?.status;
          if (statusCode === 401 || statusCode === 403 || statusCode === 404) {
            setFetchError({
              status: statusCode,
              message:
                statusCode === 403
                  ? 'Phiên đăng nhập hiện tại không có quyền xem đơn đặt vé này (có thể cookie đã bị ghi đè bởi tài khoản khác trên localhost). Vui lòng đăng nhập lại.'
                  : statusCode === 401
                  ? 'Phiên đăng nhập đã hết hạn. Vui lòng đăng nhập lại để xem trạng thái đơn đặt vé.'
                  : 'Không tìm thấy đơn đặt vé này.',
            });
            return;
          }
          attempts += 1;
          if (attempts < MAX_POLL_ATTEMPTS) {
            pollTimer = setTimeout(verify, 3000);
          } else {
            setPollExhausted(true);
          }
        }
      } finally {
        if (active) setLoading(false);
      }
    };

    verify();
    return () => {
      active = false;
      if (pollTimer) clearTimeout(pollTimer);
    };
  }, [bookingId, payosOrderCode, payosCancel]);

  if (loading) return <PageLoading />;

  if (isSuccess) {
    return (
      <div className="max-w-2xl mx-auto px-4 py-12 text-center">
        <div className="w-20 h-20 rounded-full bg-green-500/20 border-2 border-green-500 flex items-center justify-center mx-auto mb-6">
          <Check size={40} className="text-green-400" aria-hidden="true" />
        </div>
        <h1 className="text-3xl font-black text-white mb-2">Thanh toán thành công!</h1>
        <p className="text-dark-400 mb-8">Vé của bạn đã được xác nhận</p>

        {booking && (
          <div className="glass-card p-6 text-left mb-6 space-y-3 text-sm">
            <div className="flex justify-between"><span className="text-dark-400">Mã booking</span><span className="text-white font-mono font-bold">{booking.bookingCode || booking.id}</span></div>
            {booking.movieTitle && <div className="flex justify-between"><span className="text-dark-400">Phim</span><span className="text-white font-semibold">{booking.movieTitle}</span></div>}
            {booking.cinemaName && <div className="flex justify-between"><span className="text-dark-400">Rạp</span><span className="text-white">{booking.cinemaName}</span></div>}
            {booking.roomName && <div className="flex justify-between"><span className="text-dark-400">Phòng</span><span className="text-white">{booking.roomName}</span></div>}
            {booking.startTime && <div className="flex justify-between"><span className="text-dark-400">Suất chiếu</span><span className="text-white">{formatDate(booking.startTime)} {formatTime(booking.startTime)}</span></div>}
            {booking.seatNumbers && <div className="flex justify-between"><span className="text-dark-400">Ghế</span><span className="text-white">{booking.seatNumbers.join(', ')}</span></div>}
            <div className="flex justify-between font-bold text-base pt-2 border-t border-white/10"><span className="text-dark-300">Tổng tiền</span><span className="text-primary-400">{formatCurrency(booking.totalAmount)}</span></div>

            {booking.tickets && booking.tickets.length > 0 ? (
              <div className="pt-4 border-t border-white/10 space-y-4">
                {booking.tickets.map((ticket) => (
                  <TicketQRCode
                    key={ticket.id}
                    value={ticket.qrUrl || ticket.qrToken || ticket.ticketCode}
                    bookingCode={ticket.ticketCode}
                    size={150}
                  />
                ))}
              </div>
            ) : booking.qrCode && (
              <div className="pt-4 border-t border-white/10">
                <TicketQRCode value={booking.qrCode} bookingCode={booking.bookingCode} />
              </div>
            )}
          </div>
        )}

        <div className="flex flex-col sm:flex-row gap-3 justify-center">
          {booking && (
            <Button variant="secondary" onClick={() => printBookingTicket(booking)} size="lg" leftIcon={<Printer size={18} aria-hidden="true" />}>In PDF</Button>
          )}
          <Button variant="primary" onClick={() => navigate('/my-bookings')} size="lg">Xem vé của tôi</Button>
          <Button variant="secondary" onClick={() => navigate('/')} size="lg">Về trang chủ</Button>
        </div>
      </div>
    );
  }

  if (fetchError) {
    return (
      <div className="max-w-lg mx-auto px-4 py-12 text-center">
        <div className="w-20 h-20 rounded-full bg-red-500/20 border-2 border-red-500 flex items-center justify-center mx-auto mb-6">
          <X size={40} className="text-red-400" aria-hidden="true" />
        </div>
        <h1 className="text-2xl font-black text-white mb-2">Không thể kiểm tra đơn đặt vé</h1>
        <p className="text-dark-400 mb-8">{fetchError.message}</p>
        <div className="flex flex-col sm:flex-row gap-3 justify-center">
          {(fetchError.status === 401 || fetchError.status === 403) && (
            <Button variant="primary" onClick={() => navigate('/login')} size="lg">Đăng nhập lại</Button>
          )}
          <Button variant="secondary" onClick={() => navigate('/my-bookings')} size="lg">Xem vé của tôi</Button>
          <Button variant="secondary" onClick={() => navigate('/')} size="lg">Về trang chủ</Button>
        </div>
      </div>
    );
  }

  if (isRefunded) {
    return (
      <div className="max-w-lg mx-auto px-4 py-12 text-center">
        <div className="w-20 h-20 rounded-full bg-cyan-500/20 border-2 border-cyan-500 flex items-center justify-center mx-auto mb-6">
          <Check size={40} className="text-cyan-400" aria-hidden="true" />
        </div>
        <h1 className="text-2xl font-black text-white mb-2">Đơn đặt vé đã được hoàn tiền</h1>
        <p className="text-dark-400 mb-6">Giao dịch cho đơn đặt vé này đã được hoàn lại.</p>
        {bookingId && (
          <p className="text-dark-400 text-sm mb-6">Mã booking: <span className="text-white font-mono">{booking?.bookingCode || bookingId}</span></p>
        )}
        <div className="flex flex-col sm:flex-row gap-3 justify-center">
          <Button variant="primary" onClick={() => navigate('/my-bookings')} size="lg">Xem vé của tôi</Button>
          <Button variant="secondary" onClick={() => navigate('/')} size="lg">Về trang chủ</Button>
        </div>
      </div>
    );
  }

  if (isFailed) {
    return (
      <div className="max-w-lg mx-auto px-4 py-12 text-center">
        <div className="w-20 h-20 rounded-full bg-red-500/20 border-2 border-red-500 flex items-center justify-center mx-auto mb-6">
          <X size={40} className="text-red-400" aria-hidden="true" />
        </div>
        <h1 className="text-2xl font-black text-white mb-2">Thanh toán thất bại</h1>
        <p className="text-dark-400 mb-8">Giao dịch không thành công hoặc đã bị hủy. Vui lòng thử lại.</p>
        {bookingId && (
          <p className="text-dark-400 text-sm mb-6">Mã booking: <span className="text-white font-mono">{bookingId}</span></p>
        )}
        <div className="flex flex-col sm:flex-row gap-3 justify-center">
          {bookingId && booking?.status !== 'EXPIRED' && booking?.status !== 'CANCELLED' && (
            <Button variant="primary" onClick={() => navigate(`/booking/${bookingId}/checkout`)} size="lg">Thử lại thanh toán</Button>
          )}
          <Button variant="secondary" onClick={() => navigate('/my-bookings')} size="lg">Xem vé của tôi</Button>
          <Button variant="secondary" onClick={() => navigate('/')} size="lg">Về trang chủ</Button>
        </div>
      </div>
    );
  }

  return (
    <div className="max-w-lg mx-auto px-4 py-12 text-center">
      <div className="w-20 h-20 rounded-full bg-yellow-500/20 border-2 border-yellow-500 flex items-center justify-center mx-auto mb-6">
        <LoaderCircle size={40} className="animate-spin text-yellow-400" aria-hidden="true" />
      </div>
      <h1 className="text-2xl font-black text-white mb-2">
        {pollExhausted ? 'Chưa nhận được xác nhận thanh toán' : 'Đang kiểm tra thanh toán...'}
      </h1>
      <p className="text-dark-400 mb-6">
        {pollExhausted
          ? 'Giao dịch vẫn đang được xử lý. Bạn có thể kiểm tra lại trạng thái trong mục Vé của tôi.'
          : 'Hệ thống đang xác nhận giao dịch của bạn. Vui lòng chờ trong giây lát.'}
      </p>
      <div className="flex flex-col sm:flex-row gap-3 justify-center">
        <Button variant="primary" onClick={() => navigate('/my-bookings')} size="lg">Xem vé của tôi</Button>
        <Button variant="secondary" onClick={() => navigate('/')} size="lg">Về trang chủ</Button>
      </div>
    </div>
  );
};

const PaymentResultPage: React.FC = () => {
  const [searchParams] = useSearchParams();
  const rawBookingId = searchParams.get('bookingId');
  const parsedBookingId = rawBookingId && /^\d+$/.test(rawBookingId) ? Number(rawBookingId) : null;
  const bookingId = parsedBookingId && parsedBookingId > 0 ? String(parsedBookingId) : null;
  const payosOrderCode = searchParams.get('orderCode');
  const payosCancel = searchParams.get('cancel');
  const queryKey = `${bookingId ?? ''}|${payosOrderCode ?? ''}|${payosCancel ?? ''}`;

  return (
    <PaymentResultContent
      key={queryKey}
      bookingId={bookingId}
      payosOrderCode={payosOrderCode}
      payosCancel={payosCancel}
    />
  );
};

export default PaymentResultPage;
