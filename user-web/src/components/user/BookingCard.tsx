import React, { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { CalendarDays, Clapperboard, MapPin, MessageSquare, Printer, QrCode, Ticket, XCircle } from 'lucide-react';
import type { Booking } from '../../types';
import { formatCurrency, formatDate, formatTime, getStatusLabel, getImageUrl } from '../../utils/cn';
import { printBookingTicket } from '../../utils/ticketPrint';
import Button from '../common/Button';
import Modal from '../common/Modal';
import TicketQRCode from './TicketQRCode';

interface BookingCardProps {
  booking: Booking;
  onCancel?: (id: number) => void;
}

const statusColors: Record<string, string> = {
  PENDING: 'text-yellow-400 bg-yellow-400/10 border-yellow-400/30',
  CONFIRMED: 'text-green-400 bg-green-400/10 border-green-400/30',
  PAID: 'text-green-400 bg-green-400/10 border-green-400/30',
  COMPLETED: 'text-blue-400 bg-blue-400/10 border-blue-400/30',
  CANCELLED: 'text-red-400 bg-red-400/10 border-red-400/30',
  EXPIRED: 'text-dark-400 bg-dark-400/10 border-dark-400/30',
  CHECKED_IN: 'text-blue-400 bg-blue-400/10 border-blue-400/30',
  REFUNDED: 'text-cyan-400 bg-cyan-400/10 border-cyan-400/30',
};

const BookingCard: React.FC<BookingCardProps> = ({ booking, onCancel }) => {
  const navigate = useNavigate();
  const [qrOpen, setQrOpen] = useState(false);
  const canCancel = booking.status === 'PENDING' || booking.status === 'CONFIRMED';
  const canViewRefund = booking.status === 'PAID' && booking.refundable;
  const hasIssuedTickets = booking.status === 'PAID' || booking.status === 'CHECKED_IN' || booking.status === 'COMPLETED';
  const tickets = booking.tickets?.length
    ? booking.tickets.map((ticket) => ({
      id: ticket.id,
      ticketCode: ticket.ticketCode,
      qrToken: ticket.qrToken,
      qrUrl: ticket.qrUrl,
    }))
    : booking.qrCode
      ? [{ id: 0, ticketCode: booking.bookingCode || String(booking.id), qrToken: undefined, qrUrl: booking.qrCode }]
      : [];

  return (
    <div className="glass-card overflow-hidden card-hover">
      <div className="flex gap-4 p-4">
        <img
          src={getImageUrl(booking.moviePoster)}
          alt={booking.movieTitle}
          className="w-20 h-28 object-cover rounded-xl flex-shrink-0 bg-dark-700"
        />
        <div className="flex-1 min-w-0">
          <div className="flex items-start justify-between gap-2 mb-2">
            <h3 className="text-white font-bold text-sm leading-tight line-clamp-2">
              {booking.movieTitle || 'Chưa có tên phim'}
            </h3>
            <span className={`flex-shrink-0 text-xs px-2.5 py-1 rounded-full border ${statusColors[booking.status] || 'text-dark-400 border-dark-600'}`}>
              {getStatusLabel(booking.status)}
            </span>
          </div>
          <div className="space-y-1 text-xs text-dark-400">
            <p className="flex items-center gap-1.5"><MapPin size={13} aria-hidden="true" />{booking.cinemaName || '-'}</p>
            <p className="flex items-center gap-1.5"><Clapperboard size={13} aria-hidden="true" />{booking.roomName || '-'}</p>
            <p className="flex items-center gap-1.5"><CalendarDays size={13} aria-hidden="true" />{booking.startTime ? `${formatDate(booking.startTime)} ${formatTime(booking.startTime)}` : '-'}</p>
            <p className="flex items-center gap-1.5"><Ticket size={13} aria-hidden="true" />{booking.seatNumbers?.join(', ') || '-'}</p>
          </div>
          <div className="flex items-center justify-between mt-3">
            <span className="text-primary-400 font-bold">{formatCurrency(booking.totalAmount)}</span>
            <span className={`text-xs ${booking.paymentStatus === 'PAID' ? 'text-green-400' : booking.paymentStatus === 'REFUNDED' ? 'text-cyan-400' : 'text-yellow-400'}`}>
              {getStatusLabel(booking.paymentStatus)}
            </span>
          </div>
        </div>
      </div>
      <div className="border-t border-white/10 px-4 py-3 flex gap-2 flex-wrap sm:flex-nowrap">
        <Button variant="secondary" size="sm" className="flex-1 text-xs" leftIcon={<Ticket size={14} aria-hidden="true" />} onClick={() => navigate(`/my-bookings/${booking.id}`)}>
          Xem chi tiết
        </Button>
        {hasIssuedTickets && tickets.length > 0 && (
          <Button variant="ghost" size="sm" className="flex-1 text-xs text-primary-400" leftIcon={<QrCode size={14} aria-hidden="true" />} onClick={() => setQrOpen(true)}>
            Xem QR
          </Button>
        )}
        {hasIssuedTickets && (
          <Button variant="ghost" size="sm" className="flex-1 text-xs text-primary-400" leftIcon={<Printer size={14} aria-hidden="true" />} onClick={() => printBookingTicket(booking)}>
            In PDF
          </Button>
        )}
        {(booking.status === 'CHECKED_IN' || booking.status === 'COMPLETED') && Boolean(booking.movieId) && (
          <Button
            variant="ghost"
            size="sm"
            className="flex-1 text-xs text-primary-400"
            leftIcon={<MessageSquare size={14} aria-hidden="true" />}
            onClick={() => navigate(`/reviews/create/${booking.movieId}?bookingId=${booking.id}`)}
          >
            Đánh giá
          </Button>
        )}
        {canCancel && onCancel && (
          <Button variant="secondary" size="sm" className="flex-1 text-xs text-dark-200 hover:text-white" leftIcon={<XCircle size={14} aria-hidden="true" />} onClick={() => onCancel(booking.id)}>
            Hủy vé
          </Button>
        )}
        {canViewRefund && (
          <Button variant="secondary" size="sm" className="flex-1 text-xs text-dark-200 hover:text-white" leftIcon={<XCircle size={14} aria-hidden="true" />} onClick={() => navigate(`/my-bookings/${booking.id}`)}>
            Hoàn tiền
          </Button>
        )}
      </div>
      <Modal
        isOpen={qrOpen}
        onClose={() => setQrOpen(false)}
        title="Mã QR vé"
        footer={<Button variant="secondary" fullWidth onClick={() => setQrOpen(false)}>Đóng</Button>}
      >
        <div className="space-y-5">
          {tickets.map((ticket) => (
            <TicketQRCode
              key={ticket.id}
              value={ticket.qrUrl || ticket.qrToken || ticket.ticketCode}
              bookingCode={ticket.ticketCode}
              size={180}
            />
          ))}
        </div>
      </Modal>
    </div>
  );
};

export default BookingCard;
