import React, { useEffect, useMemo, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { Bell, CheckCheck, Clock, Gift, Info, Ticket, Trash2 } from 'lucide-react';
import useNotificationStore from '../../stores/notificationStore';
import useUIStore from '../../stores/uiStore';
import type { AppNotification, NotificationType } from '../../services/notificationService';

const FILTER_TABS: Array<{ key: 'ALL' | 'UNREAD' | NotificationType; label: string }> = [
  { key: 'ALL', label: 'Tất cả' },
  { key: 'UNREAD', label: 'Chưa đọc' },
  { key: 'BOOKING', label: 'Đặt vé' },
  { key: 'REMINDER', label: 'Nhắc lịch' },
  { key: 'PROMOTION', label: 'Khuyến mãi' },
  { key: 'SYSTEM', label: 'Hệ thống' },
];

const TYPE_META: Record<
  NotificationType,
  { label: string; badgeClass: string; icon: React.ReactNode }
> = {
  BOOKING: {
    label: 'Đặt vé',
    badgeClass: 'bg-primary-900/40 text-primary-300 border-primary-500/30',
    icon: <Ticket size={18} className="text-primary-400" />,
  },
  REMINDER: {
    label: 'Nhắc lịch',
    badgeClass: 'bg-amber-900/40 text-amber-300 border-amber-500/30',
    icon: <Clock size={18} className="text-amber-400" />,
  },
  PROMOTION: {
    label: 'Khuyến mãi',
    badgeClass: 'bg-emerald-900/40 text-emerald-300 border-emerald-500/30',
    icon: <Gift size={18} className="text-emerald-400" />,
  },
  SYSTEM: {
    label: 'Hệ thống',
    badgeClass: 'bg-sky-900/40 text-sky-300 border-sky-500/30',
    icon: <Info size={18} className="text-sky-400" />,
  },
};

const NotificationsPage: React.FC = () => {
  const navigate = useNavigate();
  const { showSuccess, showError } = useUIStore();
  const {
    notifications,
    unreadCount,
    loading,
    fetchNotifications,
    markAsRead,
    markAllAsRead,
    removeNotification,
  } = useNotificationStore();

  const [activeFilter, setActiveFilter] = useState<'ALL' | 'UNREAD' | NotificationType>('ALL');
  const [markingAll, setMarkingAll] = useState(false);
  const [deletingId, setDeletingId] = useState<number | null>(null);

  useEffect(() => {
    fetchNotifications(0, 50).catch(() => {
      showError('Không thể tải danh sách thông báo');
    });
  }, [fetchNotifications, showError]);

  const filtered = useMemo(() => {
    if (activeFilter === 'ALL') return notifications;
    if (activeFilter === 'UNREAD') return notifications.filter((n) => !n.isRead);
    return notifications.filter((n) => n.type === activeFilter);
  }, [notifications, activeFilter]);

  const handleMarkAll = async () => {
    setMarkingAll(true);
    try {
      await markAllAsRead();
      showSuccess('Đã đánh dấu tất cả thông báo là đã đọc');
    } catch {
      showError('Không thể cập nhật thông báo');
    } finally {
      setMarkingAll(false);
    }
  };

  const handleOpenNotification = async (item: AppNotification) => {
    if (!item.isRead) {
      try {
        await markAsRead(item.id);
      } catch {
        // ignore
      }
    }
    const bookingId = Number(item.metadata?.bookingId);
    if (Number.isInteger(bookingId) && bookingId > 0) {
      navigate(`/my-bookings/${bookingId}`);
    }
  };

  const handleDelete = async (e: React.MouseEvent, id: number) => {
    e.stopPropagation();
    setDeletingId(id);
    try {
      await removeNotification(id);
      showSuccess('Đã xóa thông báo');
    } catch {
      showError('Xóa thông báo thất bại');
    } finally {
      setDeletingId(null);
    }
  };

  return (
    <div className="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8 py-10">
      <div className="flex flex-wrap items-center justify-between gap-4 mb-6">
        <div>
          <h1 className="text-2xl font-bold text-white flex items-center gap-2.5">
            <Bell className="text-primary-400" size={24} />
            Trung tâm thông báo
          </h1>
          <p className="text-sm text-dark-400 mt-1">
            Cập nhật trạng thái đặt vé, nhắc lịch chiếu phim và thông tin tài khoản.
          </p>
        </div>

        {unreadCount > 0 && (
          <button
            type="button"
            disabled={markingAll}
            onClick={handleMarkAll}
            className="btn-secondary text-sm inline-flex items-center gap-2 disabled:opacity-60"
          >
            <CheckCheck size={16} />
            <span>{markingAll ? 'Đang xử lý...' : `Đọc tất cả (${unreadCount})`}</span>
          </button>
        )}
      </div>

      {/* Filter tabs */}
      <div className="flex flex-wrap gap-2 mb-6">
        {FILTER_TABS.map((tab) => (
          <button
            key={tab.key}
            type="button"
            onClick={() => setActiveFilter(tab.key)}
            className={`px-3.5 py-1.5 rounded-xl text-xs font-medium border transition-all ${
              activeFilter === tab.key
                ? 'bg-primary-600 text-white border-primary-500 shadow'
                : 'bg-dark-900/70 text-dark-300 border-white/10 hover:text-white hover:border-white/20'
            }`}
          >
            {tab.label}
          </button>
        ))}
      </div>

      {/* List */}
      {loading && notifications.length === 0 ? (
        <div className="card p-12 text-center text-dark-400 text-sm">Đang tải thông báo...</div>
      ) : filtered.length === 0 ? (
        <div className="card p-12 text-center">
          <Bell size={40} className="mx-auto text-dark-500 mb-3" />
          <p className="text-white font-medium">Chưa có thông báo nào</p>
          <p className="text-dark-400 text-sm mt-1">
            Thông báo về vé, lịch chiếu và khuyến mãi của bạn sẽ hiển thị tại đây.
          </p>
        </div>
      ) : (
        <div className="space-y-3">
          {filtered.map((item) => {
            const meta = TYPE_META[item.type] || TYPE_META.SYSTEM;
            const hasBooking = Number(item.metadata?.bookingId) > 0;
            return (
              <div
                key={item.id}
                onClick={() => handleOpenNotification(item)}
                className={`card p-4 flex items-start gap-4 transition-all ${
                  hasBooking ? 'cursor-pointer hover:border-primary-500/40' : 'cursor-pointer'
                } ${item.isRead ? 'opacity-80' : 'border-primary-500/35 bg-primary-950/10'}`}
              >
                <div className="w-10 h-10 rounded-xl bg-white/5 flex items-center justify-center shrink-0 mt-0.5">
                  {meta.icon}
                </div>

                <div className="min-w-0 flex-1">
                  <div className="flex flex-wrap items-center gap-2 mb-1">
                    <span
                      className={`text-[11px] font-medium px-2 py-0.5 rounded-md border ${meta.badgeClass}`}
                    >
                      {meta.label}
                    </span>
                    {!item.isRead && (
                      <span className="inline-flex items-center gap-1 text-[11px] font-semibold text-primary-400">
                        <span className="w-1.5 h-1.5 rounded-full bg-primary-500" />
                        Chưa đọc
                      </span>
                    )}
                    <span className="text-xs text-dark-500 ml-auto">
                      {item.createdAt ? new Date(item.createdAt).toLocaleString('vi-VN') : ''}
                    </span>
                  </div>

                  <h3 className="text-sm font-semibold text-white">{item.title}</h3>
                  <p className="text-sm text-dark-300 mt-1 leading-relaxed">{item.message}</p>
                </div>

                <button
                  type="button"
                  disabled={deletingId === item.id}
                  onClick={(e) => handleDelete(e, item.id)}
                  aria-label="Xóa thông báo"
                  className="p-2 rounded-lg text-dark-400 hover:text-red-400 hover:bg-red-900/20 transition-colors shrink-0 disabled:opacity-50"
                >
                  <Trash2 size={16} />
                </button>
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
};

export default NotificationsPage;
