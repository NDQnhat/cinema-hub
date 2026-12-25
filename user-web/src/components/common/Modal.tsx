import React, { useEffect } from 'react';
import { createPortal } from 'react-dom';
import { X } from 'lucide-react';

interface ModalProps {
  isOpen: boolean;
  onClose: () => void;
  title?: string;
  children: React.ReactNode;
  size?: 'sm' | 'md' | 'lg' | 'xl';
  footer?: React.ReactNode;
}

const Modal: React.FC<ModalProps> = ({ isOpen, onClose, title, children, size = 'md', footer }) => {
  useEffect(() => {
    if (isOpen) {
      document.body.style.overflow = 'hidden';
    } else {
      document.body.style.overflow = '';
    }
    return () => {
      document.body.style.overflow = '';
    };
  }, [isOpen]);

  useEffect(() => {
    if (!isOpen) return;
    const handleEsc = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose();
    };
    document.addEventListener('keydown', handleEsc);
    return () => document.removeEventListener('keydown', handleEsc);
  }, [isOpen, onClose]);

  if (!isOpen) return null;

  const sizes = {
    sm: 'max-w-sm',
    md: 'max-w-md',
    lg: 'max-w-lg',
    xl: 'max-w-2xl',
  };

  return createPortal(
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4" role="dialog" aria-modal="true">
      {/* Backdrop */}
      <div
        className="absolute inset-0 bg-black/70 backdrop-blur-sm animate-fade-in"
        onClick={onClose}
      />
      {/* Modal */}
      <div
        className={`relative w-full ${sizes[size]} bg-dark-900/95 border border-white/10 rounded-2xl shadow-2xl shadow-black/40 animate-slide-up overflow-hidden`}
      >
        {/* Header */}
        {title && (
          <div className="flex items-center justify-between p-5 sm:p-6 border-b border-white/10">
            <h2 className="text-lg font-bold text-white">{title}</h2>
            <button
              onClick={onClose}
              className="text-dark-400 hover:text-white transition-all duration-200 p-2 rounded-xl hover:bg-white/10"
              aria-label="Đóng"
            >
              <X size={20} aria-hidden="true" />
            </button>
          </div>
        )}
        {/* Content */}
        <div className="p-5 sm:p-6">{children}</div>
        {/* Footer */}
        {footer && <div className="px-6 pb-6">{footer}</div>}
      </div>
    </div>,
    document.body
  );
};

export default Modal;
