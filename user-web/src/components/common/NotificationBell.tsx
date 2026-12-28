import React, { useEffect, useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { Bell, CheckCheck, Clock, Gift, Info, Ticket } from 'lucide-react';
import useNotificationStore from '../../stores/notificationStore';
import type { AppNotification, NotificationType } from '../../services/notificationService';

const TYPE_ICON: Record<NotificationType, React.ReactNode> = {
  BOOKING: <Ticket size={15} className="text-primary-400" />,
  REMINDER: <Clock size={15} className="text-amber-400" />,
  PROMOTION: <Gift size={15} className="text-emerald-400" />,
  SYSTEM: <Info size={15} className="text-sky-400" />,
};

const formatRelative = (iso: string): string => {
  if (!iso) return '';
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return '';
  const diffMin = Math.floor((Date.now() - date.getTime()) / 60000);
  if (diffMin < 1) return 'Vừa xong';
  if (diffMin < 60) return `${diffMin} phút trước`;
  const diffHours = Math.floor(diffMin / 60);
  if (diffHours < 24) return `${diffHours} giờ trước`;
  return date.toLocaleDateString('vi-VN');
};

const NotificationBell: React.FC = () => {
  const navigate = useNavigate();
  const [open, setOpen] = useState(false);
  const {
    dropdownNotifications: notifications,
    unreadCount,
    dropdownLoading: loading,
    fetchDropdownNotifications,
    fetchUnreadCount,
    markAsRead,
    markAllAsRead,
  } = useNotificationStore();

  useEffect(() => {
    fetchUnreadCount();
    const timer = window.setInterval(() => {
      if (document.visibilityState === 'visible') {
        fetchUnreadCount();
      }
    }, 45000);
    return () => window.clearInterval(timer);
  }, [fetchUnreadCount]);

  const handleToggle = () => {
    const next = !open;
    setOpen(next);
    if (next) {
      fetchDropdownNotifications().catch(() => {});
    }
  };

  const handleItemClick = async (item: AppNotification) => {
    if (!item.isRead) {
      try {
        await markAsRead(item.id);
      } catch {
        // ignore
      }
    }
    setOpen(false);
    const bookingId = Number(item.metadata?.bookingId);
    if (Number.isInteger(bookingId) && bookingId > 0) {
      navigate(`/my-bookings/${bookingId}`);
    } else {
      navigate('/notifications');
    }
  };

  return (
    <div className="relative">
      <button
        type="button"
        onClick={handleToggle}
        aria-label="Thông báo"
        className="relative p-2 rounded-xl hover:bg-white/10 text-dark-300 hover:text-white transition-all duration-200"
      >
        <Bell size={19} />
        {unreadCount > 0 && (
          <span className="absolute -top-0.5 -right-0.5 min-w-[18px] h-[18px] px-1 rounded-full bg-primary-600 text-[10px] font-bold text-white flex items-center justify-center shadow">
            {unreadCount > 99 ? '99+' : unreadCount}
          </span>
        )}
      </button>

      {open && (
        <>
          <div className="fixed inset-0 z-10" onClick={() => setOpen(false)} />
          <div className="absolute right-0 top-full mt-2 w-80 sm:w-96 bg-dark-900/95 border border-white/10 rounded-2xl shadow-2xl shadow-black/40 z-20 overflow-hidden backdrop-blur-md">
            <div className="flex items-center justify-between px-4 py-3 border-b border-white/10">
              <div className="flex items-center gap-2">
                <span className="text-sm font-semibold text-white">Thông báo</span>
                {unreadCount > 0 && (
                  <span className="text-xs px-2 py-0.5 rounded-full bg-primary-600/20 text-primary-300 border border-primary-500/30">
                    {unreadCount} mới
                  </span>
                )}
              </div>
              {unreadCount > 0 && (
                <button
                  type="button"
                  onClick={() => markAllAsRead().catch(() => {})}
                  className="inline-flex items-center gap-1 text-xs text-primary-400 hover:text-primary-300 transition-colors"
                >
                  <CheckCheck size={14} />
                  Đọc tất cả
                </button>
              )}
            </div>

            <div className="max-h-80 overflow-y-auto divide-y divide-white/5">
              {loading && notifications.length === 0 ? (
                <div className="py-8 text-center text-xs text-dark-400">Đang tải thông báo...</div>
              ) : notifications.length === 0 ? (
                <div className="py-10 text-center text-xs text-dark-400">
                  Bạn chưa có thông báo nào.
                </div>
              ) : (
                notifications.slice(0, 8).map((item) => (
                  <button
                    key={item.id}
                    type="button"
                    onClick={() => handleItemClick(item)}
                    className={`w-full text-left px-4 py-3 flex items-start gap-3 hover:bg-white/5 transition-colors ${
                      item.isRead ? 'opacity-75' : 'bg-primary-950/15'
                    }`}
                  >
                    <div className="mt-0.5 w-8 h-8 rounded-lg bg-white/5 flex items-center justify-center shrink-0">
                      {TYPE_ICON[item.type] || TYPE_ICON.SYSTEM}
                    </div>
                    <div className="min-w-0 flex-1">
                      <div className="flex items-start justify-between gap-2">
                        <p className="text-xs font-semibold text-white line-clamp-1">
                          {item.title}
                        </p>
                        {!item.isRead && (
                          <span className="w-2 h-2 rounded-full bg-primary-500 shrink-0 mt-1" />
                        )}
                      </div>
                      <p className="text-xs text-dark-300 line-clamp-2 mt-0.5">{item.message}</p>
                      <span className="text-[11px] text-dark-500 mt-1 block">
                        {formatRelative(item.createdAt)}
                      </span>
                    </div>
                  </button>
                ))
              )}
            </div>

            <Link
              to="/notifications"
              onClick={() => setOpen(false)}
              className="block text-center py-2.5 text-xs font-semibold text-primary-400 hover:text-primary-300 border-t border-white/10 hover:bg-white/5 transition-colors"
            >
              Xem tất cả thông báo
            </Link>
          </div>
        </>
      )}
    </div>
  );
};

export default NotificationBell;
