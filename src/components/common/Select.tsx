import React, { useId } from 'react';
import { ChevronDown } from 'lucide-react';
import { cn } from '../../utils/cn';

interface Option {
  value: string | number;
  label: string;
}

interface SelectProps extends React.SelectHTMLAttributes<HTMLSelectElement> {
  label?: string;
  error?: string;
  options: Option[];
  placeholder?: string;
}

const Select: React.FC<SelectProps> = ({ label, error, options, placeholder, className, id, ...props }) => {
  const generatedId = useId();
  const selectId = id || generatedId;

  return (
    <div className="relative w-full">
      {label && (
        <label htmlFor={selectId} className="block text-sm font-medium text-dark-200 mb-1.5">
          {label}
        </label>
      )}
      <select
        id={selectId}
        className={cn(
          'w-full bg-dark-800/90 border rounded-lg px-4 py-3 pr-10 text-white focus:outline-none focus:ring-2 transition-all duration-200 appearance-none cursor-pointer',
          error
            ? 'border-red-500 focus:border-red-500 focus:ring-red-500/30'
            : 'border-dark-600 hover:border-dark-500 focus:border-primary-500 focus:ring-primary-500/25',
          className
        )}
        {...props}
      >
        {placeholder && <option value="">{placeholder}</option>}
        {options.map((opt) => (
          <option key={opt.value} value={opt.value} className="bg-dark-800">
            {opt.label}
          </option>
        ))}
      </select>
      <ChevronDown size={18} className="pointer-events-none absolute right-3 top-1/2 -translate-y-1/2 text-dark-400" aria-hidden="true" />
      {error && <p className="mt-1.5 text-sm text-red-400">{error}</p>}
    </div>
  );
};

export default Select;
