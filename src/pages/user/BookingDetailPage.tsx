import React, { useEffect, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { ArrowLeft, CreditCard, MessageSquare, Printer, XCircle } from 'lucide-react';
import bookingService, { type RefundRequestItem } from '../../services/bookingService';
import useUIStore from '../../stores/uiStore';
import type { Booking } from '../../types';
import TicketQRCode from '../../components/user/TicketQRCode';
import { PageLoading } from '../../components/common/Loading';
import ErrorState from '../../components/common/ErrorState';
import Button from '../../components/common/Button';
import Modal from '../../components/common/Modal';
import { extractError, formatCurrency, formatDate, formatTime, getImageUrl, getStatusLabel } from '../../utils/cn';
import { printBookingTicket } from '../../utils/ticketPrint';

const BookingDetailPage: React.FC = () => {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const { showError, showSuccess } = useUIStore();
  const [booking, setBooking] = useState<Booking | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [cancelModal, setCancelModal] = useState(false);
  const [refundReason, setRefundReason] = useState('');
  const [refundReq, setRefundReq] = useState<RefundRequestItem | null>(null);
  const [cancelling, setCancelling] = useState(false);

  const loadBooking = async () => {
    if (!id) return;
    setLoading(true);
    try {
      const [b, r] = await Promise.all([
        bookingService.getBookingById(Number(id)),
        bookingService.getRefundRequest(Number(id)).catch(() => null),
      ]);
      setBooking(b);
      setRefundReq(r);
      setError('');
    } catch {
      setError('Không thể tải thông tin vé');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { loadBooking(); }, [id]);

  const handleCancel = async () => {
    if (!booking) return;
    if (booking.status === 'PAID' && !refundReason.trim()) {
      showError('Vui lòng nhập lý do yêu cầu hoàn tiền');
      return;
    }
    setCancelling(true);
    try {
      if (booking.status === 'PAID') {
        await bookingService.submitRefundRequest(booking.id, refundReason.trim());
        showSuccess('Đã gửi yêu cầu hoàn tiền. Quản trị viên sẽ xét duyệt sớm nhất!');
      } else {
        await bookingService.cancelBooking(booking.id);
        showSuccess('Đã hủy vé thành công');
      }
      setRefundReason('');
      setCancelModal(false);
      await loadBooking();
    } catch (err) {
      showError(extractError(err));
    } finally {
      setCancelling(false);
    }
  };

  if (loading) return <PageLoading />;
  if (error || !booking) return <ErrorState description={error || 'Không tìm thấy vé'} onRetry={() => window.location.reload()} />;

  const statusColors: Record<string, string> = {
    PENDING: 'text-yellow-400',
    CONFIRMED: 'text-green-400',
    PAID: 'text-green-400',
    CHECKED_IN: 'text-blue-400',
    COMPLETED: 'text-blue-400',
    CANCELLED: 'text-red-400',
    REFUNDED: 'text-cyan-400',
    EXPIRED: 'text-dark-400',
  };
  const tickets = booking.tickets?.length ? booking.tickets : [];
  const hasIssuedTickets = booking.status === 'PAID' || booking.status === 'CHECKED_IN' || booking.status === 'COMPLETED';
  const showTickets = hasIssuedTickets && tickets.length > 0;
  const hasPendingOrApprovedRefund = refundReq && (refundReq.status === 'PENDING' || refundReq.status === 'APPROVED');
  const canCancel = booking.status === 'PENDING'
    || booking.status === 'CONFIRMED'
    || (booking.status === 'PAID' && booking.refundable && !hasPendingOrApprovedRefund);

  return (
    <div className="max-w-2xl mx-auto px-4 sm:px-6 py-8">
      <button onClick={() => navigate('/my-bookings')} className="text-dark-400 hover:text-white text-sm mb-6 flex items-center gap-1 transition-colors"><ArrowLeft size={16} aria-hidden="true" /> Vé của tôi</button>

      <div className="glass-card overflow-hidden">
        {booking.moviePoster && (
          <div className="h-40 overflow-hidden relative">
            <img src={getImageUrl(booking.moviePoster)} alt={booking.movieTitle} className="w-full h-full object-cover" />
            <div className="absolute inset-0 bg-gradient-to-t from-dark-900/90 to-transparent" />
          </div>
        )}

        <div className="p-6 space-y-5">
          <div className="flex items-start justify-between gap-4">
            <div>
              <h1 className="text-xl font-bold text-white">{booking.movieTitle || 'Vé xem phim'}</h1>
              <p className="text-dark-400 text-sm">{booking.cinemaName}</p>
            </div>
            <div className="text-right flex-shrink-0">
              <p className={`font-semibold ${statusColors[booking.status] || 'text-dark-400'}`}>{getStatusLabel(booking.status)}</p>
              <p className={`text-xs mt-0.5 ${booking.paymentStatus === 'PAID' ? 'text-green-400' : 'text-yellow-400'}`}>{getStatusLabel(booking.paymentStatus)}</p>
            </div>
          </div>

          <hr className="border-white/10" />

          <div className="grid grid-cols-2 gap-3 text-sm">
            {[
              { label: 'Mã booking', value: booking.bookingCode || String(booking.id) },
              { label: 'Phòng', value: booking.roomName },
              { label: 'Ngày chiếu', value: formatDate(booking.startTime) },
              { label: 'Giờ chiếu', value: formatTime(booking.startTime) },
              { label: 'Ghế', value: booking.seatNumbers?.join(', ') },
            ].filter((i) => i.value).map((item) => (
              <div key={item.label}>
                <p className="text-dark-500 text-xs">{item.label}</p>
                <p className="text-white font-semibold mt-0.5">{item.value}</p>
              </div>
            ))}
          </div>

          <hr className="border-white/10" />

          <div className="flex justify-between items-center">
            <span className="text-dark-400 font-medium">Tổng thanh toán</span>
            <span className="text-primary-400 text-xl font-black">{formatCurrency(booking.totalAmount)}</span>
          </div>

          {showTickets && (
            <div className="border-t border-white/10 pt-5 space-y-5">
              {tickets.map((ticket) => (
                <TicketQRCode
                  key={ticket.id}
                  value={ticket.qrUrl || ticket.qrToken || ticket.ticketCode}
                  bookingCode={ticket.ticketCode}
                  size={160}
                />
              ))}
            </div>
          )}

          {hasIssuedTickets && !showTickets && booking.qrCode && (
            <div className="border-t border-white/10 pt-5">
              <TicketQRCode value={booking.qrCode} bookingCode={booking.bookingCode} />
            </div>
          )}

          {refundReq && (
            <div className={`rounded-xl border p-4 text-sm ${
              refundReq.status === 'APPROVED'
                ? 'border-emerald-500/40 bg-emerald-950/20 text-emerald-200'
                : refundReq.status === 'REJECTED'
                  ? 'border-red-500/40 bg-red-950/20 text-red-200'
                  : 'border-amber-500/40 bg-amber-950/20 text-amber-200'
            }`}>
              <p className="font-semibold">
                Trạng thái yêu cầu hoàn tiền:{' '}
                {refundReq.status === 'PENDING'
                  ? 'Đang chờ Admin duyệt'
                  : refundReq.status === 'APPROVED'
                    ? 'Đã duyệt hoàn tiền'
                    : 'Bị từ chối'}
              </p>
              <p className="text-xs opacity-90 mt-1">Lý do bạn gửi: {refundReq.reason}</p>
              {refundReq.adminNote && (
                <p className="text-xs opacity-90 mt-1">Phản hồi Admin: {refundReq.adminNote}</p>
              )}
            </div>
          )}

          <div className="flex gap-3 pt-2 flex-wrap sm:flex-nowrap">
            {hasIssuedTickets && (
              <Button variant="secondary" fullWidth leftIcon={<Printer size={16} aria-hidden="true" />} onClick={() => printBookingTicket(booking)}>In PDF</Button>
            )}
            {booking.status === 'PAID' && (
              <Button variant="secondary" fullWidth leftIcon={<MessageSquare size={16} aria-hidden="true" />} onClick={() => navigate(`/reviews/create/${booking.id}`)}>Đánh giá</Button>
            )}
            {booking.paymentStatus !== 'PAID' && (booking.status === 'PENDING' || booking.status === 'CONFIRMED') && (
              <Button variant="primary" fullWidth leftIcon={<CreditCard size={16} aria-hidden="true" />} onClick={() => navigate(`/booking/${booking.id}/checkout`)}>Thanh toán</Button>
            )}
            {canCancel && (
              <Button variant="danger" fullWidth leftIcon={<XCircle size={16} aria-hidden="true" />} onClick={() => setCancelModal(true)}>
                {booking.status === 'PAID' ? 'Yêu cầu hoàn tiền' : 'Hủy vé'}
              </Button>
            )}
          </div>
        </div>
      </div>

      <Modal
        isOpen={cancelModal}
        onClose={() => !cancelling && setCancelModal(false)}
        title={booking.status === 'PAID' ? 'Gửi yêu cầu hoàn tiền' : 'Xác nhận hủy vé'}
        footer={<div className="flex gap-3"><Button variant="secondary" fullWidth onClick={() => setCancelModal(false)} disabled={cancelling}>Không</Button><Button variant="danger" fullWidth onClick={handleCancel} loading={cancelling}>Đồng ý</Button></div>}
      >
        {booking.status === 'PAID' ? (
          <div className="space-y-3">
            <p className="text-dark-300 text-sm">
              Vé đã thanh toán cần được Quản trị viên xét duyệt trước khi hoàn tiền (áp dụng trước giờ chiếu tối thiểu 12 giờ).
            </p>
            <textarea
              rows={3}
              value={refundReason}
              onChange={(e) => setRefundReason(e.target.value)}
              placeholder="Nhập lý do yêu cầu hoàn tiền..."
              className="w-full rounded-xl border border-dark-700 bg-dark-900 px-3 py-2 text-sm text-white placeholder-dark-500 focus:border-primary-500 focus:outline-none"
            />
          </div>
        ) : (
          <p className="text-dark-300">Bạn có chắc muốn hủy vé này không?</p>
        )}
      </Modal>
    </div>
  );
};

export default BookingDetailPage;
