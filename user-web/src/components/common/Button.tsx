import React from 'react';
import { LoaderCircle } from 'lucide-react';
import { cn } from '../../utils/cn';

interface ButtonProps extends React.ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: 'primary' | 'secondary' | 'ghost' | 'danger' | 'outline';
  size?: 'sm' | 'md' | 'lg';
  loading?: boolean;
  leftIcon?: React.ReactNode;
  rightIcon?: React.ReactNode;
  fullWidth?: boolean;
}

const Button: React.FC<ButtonProps> = ({
  variant = 'primary',
  size = 'md',
  loading = false,
  leftIcon,
  rightIcon,
  fullWidth = false,
  className,
  children,
  disabled,
  ...props
}) => {
  const baseClasses = 'inline-flex items-center justify-center gap-2 font-semibold rounded-lg transition-all duration-200 ease-in-out active:scale-95 hover:-translate-y-0.5 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-offset-dark-950 disabled:opacity-50 disabled:cursor-not-allowed disabled:active:scale-100 disabled:hover:translate-y-0';

  const variants = {
    primary: 'bg-primary-600 hover:bg-primary-700 text-white shadow-lg shadow-primary-950/20 hover:shadow-primary-950/40 focus:ring-primary-500',
    secondary: 'bg-white/10 hover:bg-white/15 text-white border border-white/15 hover:border-white/25 focus:ring-white/30',
    ghost: 'bg-transparent hover:bg-white/10 text-white focus:ring-white/30',
    danger: 'bg-red-600 hover:bg-red-700 text-white shadow-lg shadow-red-950/20 focus:ring-red-500',
    outline: 'bg-transparent border border-primary-500/70 text-primary-300 hover:bg-primary-500/10 hover:border-primary-400 focus:ring-primary-500',
  };

  const sizes = {
    sm: 'px-3 py-1.5 text-sm',
    md: 'px-5 py-2.5 text-sm',
    lg: 'px-7 py-3.5 text-base',
  };

  return (
    <button
      className={cn(
        baseClasses,
        variants[variant],
        sizes[size],
        fullWidth && 'w-full',
        className
      )}
      disabled={disabled || loading}
      {...props}
    >
      {loading && (
        <LoaderCircle size={16} className="animate-spin" aria-hidden="true" />
      )}
      {!loading && leftIcon && <span className="inline-flex shrink-0 items-center">{leftIcon}</span>}
      {children}
      {!loading && rightIcon && <span className="inline-flex shrink-0 items-center">{rightIcon}</span>}
    </button>
  );
};

export default Button;
