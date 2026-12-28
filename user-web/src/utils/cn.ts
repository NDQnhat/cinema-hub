export function cn(...classes: (string | undefined | null | false)[]): string {
  return classes.filter(Boolean).join(' ');
}

export function formatCurrency(amount: number): string {
  return new Intl.NumberFormat('vi-VN', {
    style: 'currency',
    currency: 'VND',
  }).format(amount);
}

export function formatDate(dateStr?: string): string {
  if (!dateStr) return '';
  const date = new Date(dateStr);
  if (Number.isNaN(date.getTime())) return '';
  return date.toLocaleDateString('vi-VN', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
  });
}

export function formatTime(dateStr?: string): string {
  if (!dateStr) return '';
  const date = new Date(dateStr);
  if (Number.isNaN(date.getTime())) return '';
  return date.toLocaleTimeString('vi-VN', {
    hour: '2-digit',
    minute: '2-digit',
  });
}

export function formatDateTime(dateStr?: string): string {
  if (!dateStr) return '';
  return `${formatDate(dateStr)} ${formatTime(dateStr)}`;
}

export function formatDuration(minutes: number): string {
  const h = Math.floor(minutes / 60);
  const m = minutes % 60;
  if (h === 0) return `${m} phút`;
  if (m === 0) return `${h} giờ`;
  return `${h} giờ ${m} phút`;
}

export function getGenreLabel(genre: string): string {
  const map: Record<string, string> = {
    ACTION: 'Hành động',
    COMEDY: 'Hài hước',
    ROMANCE: 'Tình cảm',
    HORROR: 'Kinh dị',
    ANIMATION: 'Hoạt hình',
    DRAMA: 'Chính kịch',
    ADVENTURE: 'Phiêu lưu',
    THRILLER: 'Ly kỳ',
    SCI_FI: 'Khoa học viễn tưởng',
    DOCUMENTARY: 'Tài liệu',
  };
  return map[genre] || genre;
}

export function getStatusLabel(status: string): string {
  const map: Record<string, string> = {
    NOW_SHOWING: 'Đang chiếu',
    COMING_SOON: 'Sắp chiếu',
    ENDED: 'Ngừng chiếu',
    PENDING: 'Chờ xác nhận',
    CONFIRMED: 'Đã xác nhận',
    CANCELLED: 'Đã hủy',
    EXPIRED: 'Hết hạn',
    CHECKED_IN: 'Đã check-in',
    COMPLETED: 'Đã hoàn tất',
    PAID: 'Đã thanh toán',
    UNPAID: 'Chưa thanh toán',
    FAILED: 'Thanh toán thất bại',
    REFUNDED: 'Đã hoàn tiền',
  };
  return map[status] || status;
}

export function getAgeRatingLabel(rating?: string): string {
  const map: Record<string, string> = {
    P: 'Mọi độ tuổi',
    K: 'Dưới 13 tuổi (có phụ huynh)',
    C13: '13+',
    C16: '16+',
    C18: '18+',
  };
  return rating ? (map[rating] || rating) : '';
}

export function getImageUrl(url?: string | null): string {
  if (!url) return 'https://via.placeholder.com/300x450?text=No+Image';
  if (url.startsWith('http://') || url.startsWith('https://') || url.startsWith('data:') || url.startsWith('blob:')) return url;
  const baseUrl = (import.meta.env.VITE_API_BASE_URL || '').replace(/\/api\/v1\/?$/, '');
  return `${baseUrl}${url.startsWith('/') ? url : `/${url}`}`;
}

export function extractError(error: unknown): string {
  if (!error) return 'Có lỗi xảy ra';
  if (typeof error === 'string') return error;
  const err = error as {
    response?: {
      data?: {
        message?: string;
        error?: string;
        errors?: string[];
        data?: { errors?: string[] };
      };
    };
    message?: string;
  };
  const errors = err?.response?.data?.errors || err?.response?.data?.data?.errors;
  if (Array.isArray(errors) && errors.length > 0) return errors.join(', ');
  return (
    err?.response?.data?.message ||
    err?.response?.data?.error ||
    err?.message ||
    'Có lỗi xảy ra'
  );
}

export function extractFieldErrors(error: unknown): Record<string, string> {
  const err = error as {
    response?: {
      data?: {
        errors?: string[];
        data?: { errors?: string[] };
      };
    };
  };
  const errors = err?.response?.data?.errors || err?.response?.data?.data?.errors || [];
  return errors.reduce<Record<string, string>>((acc, item) => {
    const [rawField, ...messageParts] = String(item).split(':');
    const field = normalizeFieldName(rawField);
    const message = messageParts.join(':').trim();
    if (field && message) acc[field] = message;
    return acc;
  }, {});
}

function normalizeFieldName(field: string): string {
  const clean = field.trim();
  if (clean.endsWith('fullName') || clean.endsWith('full_name')) return 'fullName';
  if (clean.endsWith('confirmPassword') || clean.endsWith('confirm_password')) return 'confirmPassword';
  if (clean.endsWith('email')) return 'email';
  if (clean.endsWith('password')) return 'password';
  if (clean.endsWith('phone')) return 'phone';
  return clean;
}

export type DebouncedFunction<T extends (...args: unknown[]) => void> = T & {
  cancel: () => void;
};

export function debounce<T extends (...args: unknown[]) => void>(fn: T, delay: number): DebouncedFunction<T> {
  let timer: ReturnType<typeof setTimeout> | undefined;
  const debounced = ((...args: unknown[]) => {
    if (timer !== undefined) clearTimeout(timer);
    timer = setTimeout(() => {
      timer = undefined;
      fn(...args);
    }, delay);
  }) as DebouncedFunction<T>;
  debounced.cancel = () => {
    if (timer !== undefined) {
      clearTimeout(timer);
      timer = undefined;
    }
  };
  return debounced;
}
