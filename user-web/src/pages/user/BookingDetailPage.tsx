import React, { useCallback, useEffect, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import {
  ArrowLeft,
  Building2,
  Clock,
  CreditCard,
  Edit3,
  FileImage,
  MessageSquare,
  Printer,
  RefreshCw,
  XCircle,
} from 'lucide-react';
import bookingService, {
  REJECTION_REASON_LABELS,
  type RefundProofSignedLink,
  type RefundRequestItem,
  type RefundSubmitPayload,
} from '../../services/bookingService';
import useUIStore from '../../stores/uiStore';
import type { Booking } from '../../types';
import TicketQRCode from '../../components/user/TicketQRCode';
import RefundRequestModal from '../../components/user/RefundRequestModal';
import { PageLoading } from '../../components/common/Loading';
import ErrorState from '../../components/common/ErrorState';
import Button from '../../components/common/Button';
import Modal from '../../components/common/Modal';
import { extractError, formatCurrency, formatDate, formatTime, getImageUrl, getStatusLabel } from '../../utils/cn';
import { printBookingTicket } from '../../utils/ticketPrint';

const formatCountdown = (seconds: number): string => {
  const s = Math.max(0, Math.floor(seconds));
  const mm = String(Math.floor(s / 60)).padStart(2, '0');
  const ss = String(s % 60).padStart(2, '0');
  return `${mm}:${ss}`;
};

const BookingDetailPage: React.FC = () => {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const { showError, showSuccess } = useUIStore();
  const [booking, setBooking] = useState<Booking | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [cancelModal, setCancelModal] = useState(false);
  const [refundModalOpen, setRefundModalOpen] = useState(false);
  const [refundModalMode, setRefundModalMode] = useState<'create' | 'resubmit'>('create');
  const [refundReq, setRefundReq] = useState<RefundRequestItem | null>(null);
  const [cancelling, setCancelling] = useState(false);
  const [bankLogoError, setBankLogoError] = useState(false);

  // Proof signed link modal (10-minute expiring key)
  const [proofModalOpen, setProofModalOpen] = useState(false);
  const [proofLoading, setProofLoading] = useState(false);
  const [proofLink, setProofLink] = useState<RefundProofSignedLink | null>(null);
  const [proofRemainingSec, setProofRemainingSec] = useState(0);
  const [proofError, setProofError] = useState('');

  const loadBooking = useCallback(async () => {
    if (!id) return;
    setLoading(true);
    try {
      const [b, r] = await Promise.all([
        bookingService.getBookingById(Number(id)),
        bookingService.getRefundRequest(Number(id)).catch(() => null),
      ]);
      setBooking(b);
      setRefundReq(r);
      setBankLogoError(false);
      setError('');
    } catch {
      setError('Không thể tải thông tin vé');
    } finally {
      setLoading(false);
    }
  }, [id]);

  useEffect(() => {
    const timer = window.setTimeout(() => {
      void loadBooking();
    }, 0);
    return () => window.clearTimeout(timer);
  }, [loadBooking]);

  // Live countdown timer for 10-minute signed refund proof URL (wall-clock diff prevents background-tab drift)
  useEffect(() => {
    if (!proofModalOpen || !proofLink?.expiresAt) return;
    const expiresMs = Date.parse(proofLink.expiresAt);
    if (Number.isNaN(expiresMs)) return;
    const sync = () => {
      const left = Math.max(0, Math.floor((expiresMs - Date.now()) / 1000));
      setProofRemainingSec(left);
    };
    sync();
    const timer = window.setInterval(sync, 1000);
    return () => window.clearInterval(timer);
  }, [proofModalOpen, proofLink?.expiresAt]);

  const handleCancelUnpaid = async () => {
    if (!booking) return;
    setCancelling(true);
    try {
      await bookingService.cancelBooking(booking.id);
      showSuccess('Đã hủy vé thành công');
      setCancelModal(false);
      await loadBooking();
    } catch (err) {
      showError(extractError(err));
    } finally {
      setCancelling(false);
    }
  };

  const handleRefundSubmit = async (payload: RefundSubmitPayload) => {
    if (!booking) return;
    setCancelling(true);
    try {
      if (refundModalMode === 'resubmit') {
        await bookingService.resubmitRefundRequest(booking.id, payload);
        showSuccess('Đã cập nhật thông tin và gửi lại yêu cầu hoàn tiền!');
      } else {
        await bookingService.submitRefundRequest(booking.id, payload);
        showSuccess('Đã gửi yêu cầu hoàn tiền. Quản trị viên sẽ xét duyệt sớm nhất!');
      }
      setRefundModalOpen(false);
      await loadBooking();
    } catch (err) {
      showError(extractError(err));
    } finally {
      setCancelling(false);
    }
  };

  const fetchProofLink = async () => {
    if (!refundReq) return;
    setProofLoading(true);
    setProofError('');
    try {
      const link = await bookingService.getRefundProofUrl(refundReq.id);
      if (!link.url) {
        setProofLink(null);
        setProofRemainingSec(0);
        setProofError('Không nhận được liên kết chứng từ hợp lệ.');
        return;
      }
      setProofLink(link);
      setProofRemainingSec(Math.max(1, link.expiresInSeconds || 600));
    } catch (err) {
      setProofLink(null);
      setProofRemainingSec(0);
      setProofError(extractError(err));
    } finally {
      setProofLoading(false);
    }
  };

  const openProofModal = async () => {
    setProofModalOpen(true);
    await fetchProofLink();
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
  const hasAnyRefund = Boolean(refundReq);
  const canCancel = booking.status === 'PENDING'
    || booking.status === 'CONFIRMED'
    || (booking.status === 'PAID' && booking.refundable && !hasAnyRefund);
  const rejectionLabel = refundReq?.rejectionReasonCode
    ? REJECTION_REASON_LABELS[refundReq.rejectionReasonCode] || refundReq.rejectionReasonCode
    : undefined;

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
              <p className={`text-xs mt-0.5 ${booking.paymentStatus === 'PAID' ? 'text-green-400' : booking.paymentStatus === 'REFUNDED' ? 'text-cyan-400' : 'text-yellow-400'}`}>{getStatusLabel(booking.paymentStatus)}</p>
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
            <div className={`rounded-xl border p-4 text-sm space-y-3 ${
              refundReq.status === 'APPROVED'
                ? 'border-emerald-500/40 bg-emerald-950/20 text-emerald-100'
                : refundReq.status === 'REJECTED'
                  ? 'border-red-500/40 bg-red-950/20 text-red-100'
                  : 'border-amber-500/40 bg-amber-950/20 text-amber-100'
            }`}>
              <div className="flex items-start justify-between gap-2">
                <p className="font-semibold">
                  Trạng thái yêu cầu hoàn tiền:{' '}
                  {refundReq.status === 'PENDING'
                    ? 'Đang chờ Admin duyệt'
                    : refundReq.status === 'APPROVED'
                      ? 'Đã duyệt & hoàn tiền'
                      : 'Bị từ chối'}
                </p>
                <span className="text-xs font-semibold opacity-90 whitespace-nowrap">
                  {formatCurrency(refundReq.amount)}
                </span>
              </div>

              {(refundReq.bankShortName || refundReq.bankName || refundReq.bankAccountNo) && (
                <div className="flex items-center gap-3 rounded-lg bg-black/25 border border-white/10 p-3">
                  {refundReq.bankLogoUrl && !bankLogoError ? (
                    <img
                      src={refundReq.bankLogoUrl}
                      alt={refundReq.bankShortName || refundReq.bankName || 'Ngân hàng'}
                      className="h-8 w-16 object-contain rounded bg-white p-1 flex-shrink-0"
                      onError={() => setBankLogoError(true)}
                    />
                  ) : (
                    <div className="h-8 w-10 rounded bg-white/10 flex items-center justify-center flex-shrink-0">
                      <Building2 size={16} aria-hidden="true" />
                    </div>
                  )}
                  <div className="text-xs space-y-0.5 min-w-0">
                    <p className="font-semibold text-white truncate">
                      {refundReq.bankShortName || refundReq.bankName}
                      {refundReq.bankBin ? ` (BIN: ${refundReq.bankBin})` : ''}
                    </p>
                    {refundReq.bankAccountNo && (
                      <p className="font-mono text-white/90">
                        STK: {refundReq.bankAccountNo}
                        {refundReq.bankAccountName ? ` • ${refundReq.bankAccountName}` : ''}
                      </p>
                    )}
                  </div>
                </div>
              )}

              <div className="text-xs space-y-1 opacity-95">
                <p><span className="opacity-75">Lý do bạn gửi:</span> {refundReq.reason}</p>
                {rejectionLabel && (
                  <p className="text-red-300 font-medium">
                    Nguyên nhân từ chối: {rejectionLabel}
                  </p>
                )}
                {refundReq.adminNote && (
                  <p><span className="opacity-75">Phản hồi Admin:</span> {refundReq.adminNote}</p>
                )}
              </div>

              {refundReq.status === 'REJECTED' && booking.refundable && (
                <Button
                  variant="secondary"
                  size="sm"
                  leftIcon={<Edit3 size={14} aria-hidden="true" />}
                  onClick={() => {
                    setRefundModalMode('resubmit');
                    setRefundModalOpen(true);
                  }}
                >
                  Chỉnh sửa & gửi lại yêu cầu
                </Button>
              )}

              {refundReq.status === 'APPROVED' && refundReq.hasProof && (
                <Button
                  variant="secondary"
                  size="sm"
                  leftIcon={<FileImage size={14} aria-hidden="true" />}
                  onClick={openProofModal}
                >
                  Xem chứng từ hoàn tiền (hiệu lực 10 phút)
                </Button>
              )}
            </div>
          )}

          <div className="flex gap-3 pt-2 flex-wrap sm:flex-nowrap">
            {hasIssuedTickets && (
              <Button variant="secondary" fullWidth leftIcon={<Printer size={16} aria-hidden="true" />} onClick={() => printBookingTicket(booking)}>In PDF</Button>
            )}
            {(booking.status === 'CHECKED_IN' || booking.status === 'COMPLETED') && Boolean(booking.movieId) && (
              <Button variant="secondary" fullWidth leftIcon={<MessageSquare size={16} aria-hidden="true" />} onClick={() => navigate(`/reviews/create/${booking.movieId}?bookingId=${booking.id}`)}>Đánh giá</Button>
            )}
            {booking.paymentStatus !== 'PAID' && (booking.status === 'PENDING' || booking.status === 'CONFIRMED') && (
              <Button variant="primary" fullWidth leftIcon={<CreditCard size={16} aria-hidden="true" />} onClick={() => navigate(`/booking/${booking.id}/checkout`)}>Thanh toán</Button>
            )}
            {canCancel && (
              <Button
                variant="danger"
                fullWidth
                leftIcon={<XCircle size={16} aria-hidden="true" />}
                onClick={() => {
                  if (booking.status === 'PAID') {
                    setRefundModalMode('create');
                    setRefundModalOpen(true);
                  } else {
                    setCancelModal(true);
                  }
                }}
              >
                {booking.status === 'PAID' ? 'Yêu cầu hoàn tiền' : 'Hủy vé'}
              </Button>
            )}
          </div>
        </div>
      </div>

      {/* Unpaid cancel modal */}
      <Modal
        isOpen={cancelModal}
        onClose={() => !cancelling && setCancelModal(false)}
        title="Xác nhận hủy vé"
        footer={
          <div className="flex gap-3">
            <Button variant="secondary" fullWidth onClick={() => setCancelModal(false)} disabled={cancelling}>Không</Button>
            <Button variant="danger" fullWidth onClick={handleCancelUnpaid} loading={cancelling}>Đồng ý</Button>
          </div>
        }
      >
        <p className="text-dark-300">Bạn có chắc muốn hủy vé này không?</p>
      </Modal>

      {/* Bank-enabled Refund Create / Edit & Resubmit modal */}
      <RefundRequestModal
        isOpen={refundModalOpen}
        mode={refundModalMode}
        initialData={refundModalMode === 'resubmit' ? refundReq : null}
        submitting={cancelling}
        onClose={() => setRefundModalOpen(false)}
        onSubmit={handleRefundSubmit}
      />

      {/* 10-minute signed Refund Proof Viewer modal */}
      <Modal
        isOpen={proofModalOpen}
        onClose={() => setProofModalOpen(false)}
        title="Chứng từ hoàn tiền"
        size="lg"
        footer={
          <div className="flex gap-3">
            <Button
              variant="secondary"
              fullWidth
              leftIcon={<RefreshCw size={15} aria-hidden="true" />}
              onClick={fetchProofLink}
              loading={proofLoading}
            >
              Làm mới liên kết (10 phút)
            </Button>
            <Button variant="primary" fullWidth onClick={() => setProofModalOpen(false)}>
              Đóng
            </Button>
          </div>
        }
      >
        <div className="space-y-4">
          {proofLoading ? (
            <div className="py-12 text-center text-dark-300 text-sm">Đang tạo khóa bảo mật tạm thời...</div>
          ) : proofError ? (
            <div className="rounded-xl border border-red-500/40 bg-red-950/20 p-4 text-sm text-red-200">
              {proofError}
            </div>
          ) : proofLink && proofRemainingSec > 0 ? (
            <>
              <div className="flex items-center justify-between rounded-xl border border-amber-500/30 bg-amber-950/20 px-4 py-2.5 text-xs text-amber-200">
                <span className="inline-flex items-center gap-1.5">
                  <Clock size={14} aria-hidden="true" />
                  Liên kết bảo mật riêng tư, tự hết hạn sau:
                </span>
                <span className="font-mono font-bold text-sm text-amber-300">
                  {formatCountdown(proofRemainingSec)}
                </span>
              </div>
              <div className="rounded-xl border border-white/10 bg-black/40 p-2 flex justify-center">
                <img
                  src={proofLink.url}
                  alt="Chứng từ chuyển khoản hoàn tiền"
                  className="max-h-[60vh] w-auto rounded-lg object-contain"
                />
              </div>
            </>
          ) : (
            <div className="rounded-xl border border-amber-500/40 bg-amber-950/20 p-6 text-center space-y-2">
              <p className="text-amber-200 font-semibold text-sm">Liên kết chứng từ đã hết hạn (quá 10 phút)</p>
              <p className="text-dark-400 text-xs">Nhấn nút &ldquo;Làm mới liên kết (10 phút)&rdquo; bên dưới để tạo khóa xem mới.</p>
            </div>
          )}
        </div>
      </Modal>
    </div>
  );
};

export default BookingDetailPage;
