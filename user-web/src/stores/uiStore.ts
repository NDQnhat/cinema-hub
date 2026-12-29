import { create } from 'zustand';

export interface Toast {
  id: string;
  type: 'success' | 'error' | 'warning' | 'info';
  message: string;
  duration?: number;
}

interface UIState {
  toasts: Toast[];
  isModalOpen: boolean;
  modalContent: React.ReactNode | null;
  globalLoading: boolean;

  addToast: (toast: Omit<Toast, 'id'>) => void;
  removeToast: (id: string) => void;
  showSuccess: (message: string) => void;
  showError: (message: string) => void;
  showWarning: (message: string) => void;
  showInfo: (message: string) => void;
  openModal: (content: React.ReactNode) => void;
  closeModal: () => void;
  setGlobalLoading: (loading: boolean) => void;
}

let toastCounter = 0;
const toastTimers = new Map<string, ReturnType<typeof setTimeout>>();

const createToastId = (): string => {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID();
  }
  toastCounter += 1;
  return `${Date.now()}-${toastCounter}`;
};

const useUIStore = create<UIState>((set, get) => ({
  toasts: [],
  isModalOpen: false,
  modalContent: null,
  globalLoading: false,

  addToast: (toast) => {
    const id = createToastId();
    const newToast: Toast = { id, duration: 3000, ...toast };
    set((state) => ({ toasts: [...state.toasts, newToast] }));
    const timer = setTimeout(() => {
      toastTimers.delete(id);
      get().removeToast(id);
    }, newToast.duration);
    toastTimers.set(id, timer);
  },

  removeToast: (id) => {
    const timer = toastTimers.get(id);
    if (timer) {
      clearTimeout(timer);
      toastTimers.delete(id);
    }
    set((state) => ({ toasts: state.toasts.filter((t) => t.id !== id) }));
  },

  showSuccess: (message) => get().addToast({ type: 'success', message }),
  showError: (message) => get().addToast({ type: 'error', message, duration: 5000 }),
  showWarning: (message) => get().addToast({ type: 'warning', message }),
  showInfo: (message) => get().addToast({ type: 'info', message }),

  openModal: (content) => set({ isModalOpen: true, modalContent: content }),
  closeModal: () => set({ isModalOpen: false, modalContent: null }),

  setGlobalLoading: (loading) => set({ globalLoading: loading }),
}));

export default useUIStore;
