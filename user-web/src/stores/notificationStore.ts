import { create } from 'zustand';
import notificationService, { type AppNotification } from '../services/notificationService';

interface NotificationState {
  notifications: AppNotification[];
  dropdownNotifications: AppNotification[];
  unreadCount: number;
  loading: boolean;
  dropdownLoading: boolean;
  fetchNotifications: (page?: number, size?: number) => Promise<void>;
  fetchDropdownNotifications: () => Promise<void>;
  fetchUnreadCount: () => Promise<void>;
  markAsRead: (id: number) => Promise<void>;
  markAllAsRead: () => Promise<void>;
  removeNotification: (id: number) => Promise<void>;
  reset: () => void;
}

const useNotificationStore = create<NotificationState>((set, get) => ({
  notifications: [],
  dropdownNotifications: [],
  unreadCount: 0,
  loading: false,
  dropdownLoading: false,

  fetchNotifications: async (page = 0, size = 20) => {
    set({ loading: true });
    try {
      const list = await notificationService.getNotifications(page, size);
      set({ notifications: list });
      await get().fetchUnreadCount();
    } finally {
      set({ loading: false });
    }
  },

  fetchDropdownNotifications: async () => {
    set({ dropdownLoading: true });
    try {
      const list = await notificationService.getNotifications(0, 8);
      set({ dropdownNotifications: list });
      await get().fetchUnreadCount();
    } finally {
      set({ dropdownLoading: false });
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
    const target = get().notifications.find((n) => n.id === id) ?? get().dropdownNotifications.find((n) => n.id === id);
    const updated = await notificationService.markAsRead(id);
    set((state) => ({
      notifications: state.notifications.map((n) => (n.id === id ? updated : n)),
      dropdownNotifications: state.dropdownNotifications.map((n) => (n.id === id ? updated : n)),
      unreadCount:
        target && !target.isRead ? Math.max(0, state.unreadCount - 1) : state.unreadCount,
    }));
  },

  markAllAsRead: async () => {
    await notificationService.markAllAsRead();
    set((state) => ({
      notifications: state.notifications.map((n) => ({ ...n, isRead: true })),
      dropdownNotifications: state.dropdownNotifications.map((n) => ({ ...n, isRead: true })),
      unreadCount: 0,
    }));
  },

  removeNotification: async (id: number) => {
    const target = get().notifications.find((n) => n.id === id) ?? get().dropdownNotifications.find((n) => n.id === id);
    await notificationService.deleteNotification(id);
    set((state) => ({
      notifications: state.notifications.filter((n) => n.id !== id),
      dropdownNotifications: state.dropdownNotifications.filter((n) => n.id !== id),
      unreadCount:
        target && !target.isRead ? Math.max(0, state.unreadCount - 1) : state.unreadCount,
    }));
  },

  reset: () => set({ notifications: [], dropdownNotifications: [], unreadCount: 0, loading: false, dropdownLoading: false }),
}));

export default useNotificationStore;
