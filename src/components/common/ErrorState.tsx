import React from 'react';
import { AlertTriangle, RotateCcw } from 'lucide-react';
import Button from './Button';

interface ErrorStateProps {
  title?: string;
  description?: string;
  onRetry?: () => void;
  className?: string;
}

const ErrorState: React.FC<ErrorStateProps> = ({
  title = 'Có lỗi xảy ra',
  description = 'Không thể tải dữ liệu. Vui lòng thử lại.',
  onRetry,
  className = '',
}) => (
  <div className={`flex flex-col items-center justify-center py-16 px-4 text-center ${className}`}>
    <div className="text-red-400 mb-4">
      <AlertTriangle size={64} strokeWidth={1.5} aria-hidden="true" />
    </div>
    <h3 className="text-lg font-semibold text-dark-200 mb-2">{title}</h3>
    <p className="text-dark-400 text-sm max-w-xs mb-6">{description}</p>
    {onRetry && (
      <Button variant="secondary" onClick={onRetry} leftIcon={<RotateCcw size={16} aria-hidden="true" />}>
        Thử lại
      </Button>
    )}
  </div>
);

export default ErrorState;
