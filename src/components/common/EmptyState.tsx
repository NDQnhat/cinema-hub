import React from 'react';
import { Inbox } from 'lucide-react';

interface EmptyStateProps {
  title?: string;
  description?: string;
  icon?: React.ReactNode;
  action?: React.ReactNode;
  className?: string;
}

const EmptyState: React.FC<EmptyStateProps> = ({
  title = 'Không có dữ liệu',
  description,
  icon,
  action,
  className = '',
}) => (
  <div className={`flex flex-col items-center justify-center py-16 px-4 text-center ${className}`}>
    <div className="text-dark-500 mb-4">
      {icon || (
        <Inbox size={64} strokeWidth={1.5} aria-hidden="true" />
      )}
    </div>
    <h3 className="text-lg font-semibold text-dark-300 mb-2">{title}</h3>
    {description && <p className="text-dark-400 text-sm max-w-xs mb-6">{description}</p>}
    {action && <div>{action}</div>}
  </div>
);

export default EmptyState;
