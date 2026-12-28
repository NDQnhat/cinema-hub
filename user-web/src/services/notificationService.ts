import axiosClient from '../api/axiosClient';
import { unwrapApiResponse, valueOf } from '../api/adapters';

export type NotificationType = 'BOOKING' | 'PROMOTION' | 'SYSTEM' | 'REMINDER';

export interface NotificationMetadata {
  bookingId?: number;
  bookingCode?: string;
  kind?: string;
  [key: string]: unknown;
}

export interface AppNotification {
  id: number;
  userId: number;
  title: string;
  message: string;
  type: NotificationType;
  metadata: NotificationMetadata | null;
  isRead: boolean;
  createdAt: string;
}

const parseMetadata = (raw: unknown): NotificationMetadata | null => {
  if (!raw) return null;
  if (typeof raw === 'object') return raw as NotificationMetadata;
  if (typeof raw === 'string') {
    try {
      const parsed = JSON.parse(raw);
      return parsed && typeof parsed === 'object' ? (parsed as NotificationMetadata) : null;
    } catch {
      return null;
    }
  }
  return null;
};

const asRecord = (raw: unknown): Record<string, unknown> =>
  raw && typeof raw === 'object' ? (raw as Record<string, unknown>) : {};

const adaptNotification = (rawInput: unknown): AppNotification => {
  const raw = asRecord(rawInput);
  return {
    id: Number(valueOf(raw, 'id') ?? 0),
    userId: Number(valueOf(raw, 'userId', 'user_id') ?? 0),
    title: String(valueOf(raw, 'title') ?? 'Thông báo'),
    message: String(valueOf(raw, 'message') ?? ''),
    type: (String(valueOf(raw, 'type') ?? 'SYSTEM').toUpperCase() as NotificationType),
    metadata: parseMetadata(valueOf(raw, 'metadata')),
    isRead: Boolean(valueOf(raw, 'isRead', 'is_read')),
    createdAt: String(valueOf(raw, 'createdAt', 'created_at') ?? ''),
  };
};

const notificationService = {
  getNotifications: async (page = 0, size = 20): Promise<AppNotification[]> => {
    const res = await axiosClient.get('/notifications', { params: { page, size } });
    const data = unwrapApiResponse<unknown[]>(res.data);
    return Array.isArray(data) ? data.map(adaptNotification) : [];
  },

  getUnreadCount: async (): Promise<number> => {
    const res = await axiosClient.get('/notifications/unread-count');
    const data = asRecord(unwrapApiResponse(res.data));
    const count = valueOf(data, 'unreadCount', 'unread_count') ?? 0;
    return Number.isFinite(Number(count)) ? Number(count) : 0;
  },

  markAsRead: async (id: number): Promise<AppNotification> => {
    const res = await axiosClient.patch(`/notifications/${id}/read`);
    const data = unwrapApiResponse(res.data);
    return adaptNotification(data);
  },

  markAllAsRead: async (): Promise<number> => {
    const res = await axiosClient.patch('/notifications/read-all');
    const data = asRecord(unwrapApiResponse(res.data));
    const updated = valueOf(data, 'updatedCount', 'updated_count') ?? 0;
    return Number(updated) || 0;
  },

  deleteNotification: async (id: number): Promise<void> => {
    await axiosClient.delete(`/notifications/${id}`);
  },
};

export default notificationService;
