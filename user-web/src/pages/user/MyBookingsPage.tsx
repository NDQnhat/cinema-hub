import React, { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { Ticket } from 'lucide-react';
import bookingService, { type RefundSubmitPayload } from '../../services/bookingService';
import useUIStore from '../../stores/uiStore';
import type { Booking } from '../../types';
import BookingCard from '../../components/user/BookingCard';
import RefundRequestModal from '../../components/user/RefundRequestModal';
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
  const [error, setError] = useState<{ status?: number; message: string } | null>(null);
  const [activeTab, setActiveTab] = useState('');
  const [cancelBookingTarget, setCancelBookingTarget] = useState<Booking | null>(null);
  const [refundBookingTarget, setRefundBookingTarget] = useState<Booking | null>(null);
  const [cancelling, setCancelling] = useState(false);
  const loadReqIdRef = React.useRef(0);

  const load = async (status: string) => {
    const reqId = ++loadReqIdRef.current;
    setLoading(true);
    setError(null);
    try {
      const data = await bookingService.getMyBookings(status || undefined);
      if (reqId !== loadReqIdRef.current) return;
      setBookings(Array.isArray(data) ? data : []);
    } catch (err) {
      if (reqId !== loadReqIdRef.current) return;
      setBookings([]);
      const statusCode = (err as { response?: { status?: number } })?.response?.status;
      if (statusCode === 403) {
        setError({
          status: 403,
          message:
            'Phiên đăng nhập hiện tại không có quyền xem vé khách hàng (có thể bạn vừa đăng nhập tài khoản Staff/Admin ở tab khác trên localhost). Vui lòng đăng nhập lại bằng tài khoản khách hàng.',
        });
      } else if (statusCode === 401) {
        setError({
          status: 401,
          message: 'Phiên đăng nhập đã hết hạn. Vui lòng đăng nhập lại để xem vé của bạn.',
        });
      } else {
        setError({ status: statusCode, message: extractError(err) });
      }
    } finally {
      if (reqId === loadReqIdRef.current) setLoading(false);
    }
  };

  useEffect(() => {
    const timer = window.setTimeout(() => {
      void load(activeTab);
    }, 0);
    return () => window.clearTimeout(timer);
  }, [activeTab]);

  const handleCancelUnpaid = async () => {
    if (!cancelBookingTarget) return;
    setCancelling(true);
    try {
      await bookingService.cancelBooking(cancelBookingTarget.id);
      showSuccess('Đã hủy vé thành công');
      setCancelBookingTarget(null);
      load(activeTab);
    } catch (err) {
      showError(extractError(err));
    } finally {
      setCancelling(false);
    }
  };

  const handleRefundSubmit = async (payload: RefundSubmitPayload) => {
    if (!refundBookingTarget) return;
    setCancelling(true);
    try {
      await bookingService.submitRefundRequest(refundBookingTarget.id, payload);
      showSuccess('Đã gửi yêu cầu hoàn tiền. Quản trị viên sẽ xét duyệt sớm nhất!');
      setRefundBookingTarget(null);
      load(activeTab);
    } catch (err) {
      showError(extractError(err));
    } finally {
      setCancelling(false);
    }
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

      {loading ? <PageLoading /> : error ? (
        <EmptyState
          title={error.status === 403 || error.status === 401 ? 'Cần đăng nhập lại' : 'Không thể tải danh sách vé'}
          description={error.message}
          action={
            <div className="flex gap-3 justify-center">
              {(error.status === 403 || error.status === 401) ? (
                <Button variant="primary" onClick={() => navigate('/login')}>Đăng nhập lại</Button>
              ) : (
                <Button variant="primary" onClick={() => load(activeTab)}>Thử lại</Button>
              )}
            </div>
          }
        />
      ) : bookings.length === 0 ? (
        <EmptyState title="Chưa có vé nào" description="Bạn chưa đặt vé nào. Hãy đặt vé ngay!" action={<Button variant="primary" onClick={() => navigate('/movies')}>Xem phim ngay</Button>} />
      ) : (
        <div className="space-y-4">
          {bookings.map((b) => (
            <BookingCard
              key={b.id}
              booking={b}
              onCancel={() => {
                if (b.status === 'PAID') {
                  setRefundBookingTarget(b);
                } else {
                  setCancelBookingTarget(b);
                }
              }}
            />
          ))}
        </div>
      )}

      <Modal
        isOpen={cancelBookingTarget !== null}
        onClose={() => !cancelling && setCancelBookingTarget(null)}
        title="Xác nhận hủy vé"
        footer={
          <div className="flex gap-3">
            <Button variant="secondary" fullWidth onClick={() => setCancelBookingTarget(null)} disabled={cancelling}>Không</Button>
            <Button variant="danger" fullWidth onClick={handleCancelUnpaid} loading={cancelling}>
              Có, hủy vé
            </Button>
          </div>
        }
      >
        <p className="text-dark-300">Bạn có chắc muốn hủy vé này không? Hành động này không thể hoàn tác.</p>
      </Modal>

      <RefundRequestModal
        isOpen={refundBookingTarget !== null}
        mode="create"
        submitting={cancelling}
        onClose={() => setRefundBookingTarget(null)}
        onSubmit={handleRefundSubmit}
      />
    </div>
  );
};

export default MyBookingsPage;
