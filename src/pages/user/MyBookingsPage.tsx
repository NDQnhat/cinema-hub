import React, { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { Ticket } from 'lucide-react';
import bookingService from '../../services/bookingService';
import useUIStore from '../../stores/uiStore';
import type { Booking } from '../../types';
import BookingCard from '../../components/user/BookingCard';
import Modal from '../../components/common/Modal';
import Button from '../../components/common/Button';
import { PageLoading } from '../../components/common/Loading';
import EmptyState from '../../components/common/EmptyState';
import { extractError } from '../../utils/cn';

const TABS = [
  { label: 'Tất cả', value: '' },
  { label: 'Sắp tới', value: 'PAID' },
  { label: 'Đã xem', value: 'CHECKED_IN' },
  { label: 'Đã hủy', value: 'CANCELLED' },
];

const MyBookingsPage: React.FC = () => {
  const navigate = useNavigate();
  const { showError, showSuccess } = useUIStore();
  const [bookings, setBookings] = useState<Booking[]>([]);
  const [loading, setLoading] = useState(true);
  const [activeTab, setActiveTab] = useState('');
  const [cancelId, setCancelId] = useState<number | null>(null);
  const [cancelling, setCancelling] = useState(false);

  const load = async (status: string) => {
    setLoading(true);
    try {
      const data = await bookingService.getMyBookings(status || undefined);
      setBookings(Array.isArray(data) ? data : []);
    } catch { setBookings([]); }
    finally { setLoading(false); }
  };

  useEffect(() => { load(activeTab); }, [activeTab]);

  const handleCancel = async () => {
    if (!cancelId) return;
    setCancelling(true);
    try {
      await bookingService.cancelBooking(cancelId);
      showSuccess('Đã hủy vé thành công');
      load(activeTab);
    } catch (err) { showError(extractError(err)); }
    finally { setCancelling(false); setCancelId(null); }
  };

  return (
    <div className="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <h1 className="text-3xl font-bold text-white mb-6 inline-flex items-center gap-3"><Ticket size={30} className="text-primary-400" aria-hidden="true" />Vé của tôi</h1>

      {/* Tabs */}
      <div className="flex gap-2 overflow-x-auto pb-1 mb-6">
        {TABS.map((t) => (
          <button key={t.value} onClick={() => setActiveTab(t.value)}
            className={`flex-shrink-0 px-4 py-2 rounded-full text-sm font-medium transition-all ${activeTab === t.value ? 'bg-primary-600 text-white' : 'bg-dark-800 text-dark-300 hover:bg-dark-700 border border-dark-700'}`}>
            {t.label}
          </button>
        ))}
      </div>

      {loading ? <PageLoading /> : bookings.length === 0 ? (
        <EmptyState title="Chưa có vé nào" description="Bạn chưa đặt vé nào. Hãy đặt vé ngay!" action={<Button variant="primary" onClick={() => navigate('/movies')}>Xem phim ngay</Button>} />
      ) : (
        <div className="space-y-4">
          {bookings.map((b) => <BookingCard key={b.id} booking={b} onCancel={(id) => setCancelId(id)} />)}
        </div>
      )}

      <Modal isOpen={cancelId !== null} onClose={() => setCancelId(null)} title="Xác nhận hủy vé"
        footer={<div className="flex gap-3"><Button variant="secondary" fullWidth onClick={() => setCancelId(null)}>Không</Button><Button variant="danger" fullWidth onClick={handleCancel} loading={cancelling}>Có, hủy vé</Button></div>}>
        <p className="text-dark-300">Bạn có chắc muốn hủy vé này không? Hành động này không thể hoàn tác.</p>
      </Modal>
    </div>
  );
};

export default MyBookingsPage;
