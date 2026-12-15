import React from 'react';
import { createPortal } from 'react-dom';
import { AlertTriangle, CheckCircle2, Info, X, XCircle } from 'lucide-react';
import useUIStore, { type Toast as ToastType } from '../../stores/uiStore';

const icons = {
  success: <CheckCircle2 size={20} aria-hidden="true" />,
  error: <XCircle size={20} aria-hidden="true" />,
  warning: <AlertTriangle size={20} aria-hidden="true" />,
  info: <Info size={20} aria-hidden="true" />,
};

const colors = {
  success: 'bg-green-900/90 border-green-500/50 text-green-200',
  error: 'bg-red-900/90 border-red-500/50 text-red-200',
  warning: 'bg-yellow-900/90 border-yellow-500/50 text-yellow-200',
  info: 'bg-blue-900/90 border-blue-500/50 text-blue-200',
};

const iconColors = {
  success: 'text-green-400',
  error: 'text-red-400',
  warning: 'text-yellow-400',
  info: 'text-blue-400',
};

const ToastItem: React.FC<{ toast: ToastType }> = ({ toast }) => {
  const removeToast = useUIStore((s) => s.removeToast);

  return (
    <div
      className={`flex items-start gap-3 px-4 py-3 rounded-xl border backdrop-blur-md shadow-2xl shadow-black/30 animate-slide-up ${colors[toast.type]} max-w-sm w-full`}
    >
      <span className={`flex-shrink-0 mt-0.5 ${iconColors[toast.type]}`}>{icons[toast.type]}</span>
      <p className="text-sm flex-1 leading-relaxed">{toast.message}</p>
      <button
        onClick={() => removeToast(toast.id)}
        className="flex-shrink-0 opacity-60 hover:opacity-100 transition-all duration-200 rounded-lg p-0.5 hover:bg-white/10"
        aria-label="Đóng"
      >
        <X size={16} aria-hidden="true" />
      </button>
    </div>
  );
};

const Toast: React.FC = () => {
  const toasts = useUIStore((s) => s.toasts);

  if (toasts.length === 0) return null;

  return createPortal(
    <div className="fixed top-4 right-4 z-[100] flex flex-col gap-2">
      {toasts.map((t) => (
        <ToastItem key={t.id} toast={t} />
      ))}
    </div>,
    document.body
  );
};

export default Toast;
