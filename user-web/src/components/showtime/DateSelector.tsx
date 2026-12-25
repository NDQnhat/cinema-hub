import React from 'react';
import { format, addDays, isToday, isTomorrow, parseISO } from 'date-fns';
import { vi } from 'date-fns/locale';

interface DateSelectorProps {
  selectedDate: string;
  availableDates?: string[];
  onSelect: (date: string) => void;
  daysAhead?: number;
}

const DateSelector: React.FC<DateSelectorProps> = ({
  selectedDate,
  availableDates,
  onSelect,
  daysAhead = 7,
}) => {
  const today = new Date();
  const dates = availableDates
    ? availableDates.map((d) => parseISO(d))
    : Array.from({ length: daysAhead }, (_, i) => addDays(today, i));

  const getLabel = (date: Date) => {
    if (isToday(date)) return 'Hôm nay';
    if (isTomorrow(date)) return 'Ngày mai';
    return format(date, 'EEE', { locale: vi });
  };

  return (
    <div className="flex gap-2 overflow-x-auto pb-2">
      {dates.map((date) => {
        const dateStr = format(date, 'yyyy-MM-dd');
        const isSelected = dateStr === selectedDate;
        const dayLabel = getLabel(date);
        const dayNum = format(date, 'd');
        const month = format(date, 'MM');

        return (
          <button
            key={dateStr}
            onClick={() => onSelect(dateStr)}
            className={`flex-shrink-0 flex flex-col items-center px-4 py-2.5 rounded-xl border transition-all min-w-[64px] ${
              isSelected
                ? 'bg-primary-600 border-primary-500 text-white'
                : 'bg-dark-800 border-dark-700 text-dark-300 hover:border-dark-500 hover:text-white'
            }`}
          >
            <span className="text-xs font-medium opacity-80">{dayLabel}</span>
            <span className="text-xl font-bold leading-tight">{dayNum}</span>
            <span className="text-xs opacity-70">/{month}</span>
          </button>
        );
      })}
    </div>
  );
};

export default DateSelector;
