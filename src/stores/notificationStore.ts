import { create } from 'zustand';
import notificationService, { type AppNotification } from '../services/notificationService';

interface NotificationState {
  notifications: AppNotification[];
  unreadCount: number;
  loading: boolean;
  fetchNotifications: (page?: number, size?: number) => Promise<void>;
  fetchUnreadCount: () => Promise<void>;
  markAsRead: (id: number) => Promise<void>;
  markAllAsRead: () => Promise<void>;
  removeNotification: (id: number) => Promise<void>;
  reset: () => void;
}

const useNotificationStore = create<NotificationState>((set, get) => ({
  notifications: [],
  unreadCount: 0,
  loading: false,

  fetchNotifications: async (page = 0, size = 20) => {
    set({ loading: true });
    try {
      const list = await notificationService.getNotifications(page, size);
      set({
        notifications: list,
        unreadCount: page === 0 ? list.filter((n) => !n.isRead).length : get().unreadCount,
      });
    } finally {
      set({ loading: false });
    }
  },

  fetchUnreadCount: async () => {
    try {
      const unreadCount = await notificationService.getUnreadCount();
      set({ unreadCount });
    } catch {
      // Keep UI quiet on background count poll errors
    }
  },

  markAsRead: async (id: number) => {
    const target = get().notifications.find((n) => n.id === id);
    const updated = await notificationService.markAsRead(id);
    set((state) => ({
      notifications: state.notifications.map((n) => (n.id === id ? updated : n)),
      unreadCount:
        target && !target.isRead ? Math.max(0, state.unreadCount - 1) : state.unreadCount,
    }));
  },

  markAllAsRead: async () => {
    await notificationService.markAllAsRead();
    set((state) => ({
      notifications: state.notifications.map((n) => ({ ...n, isRead: true })),
      unreadCount: 0,
    }));
  },

  removeNotification: async (id: number) => {
    const target = get().notifications.find((n) => n.id === id);
    await notificationService.deleteNotification(id);
    set((state) => ({
      notifications: state.notifications.filter((n) => n.id !== id),
      unreadCount:
        target && !target.isRead ? Math.max(0, state.unreadCount - 1) : state.unreadCount,
    }));
  },

  reset: () => set({ notifications: [], unreadCount: 0, loading: false }),
}));

export default useNotificationStore;
