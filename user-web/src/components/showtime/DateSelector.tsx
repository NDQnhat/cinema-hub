import React from 'react';
import { format, addDays, isToday, isTomorrow, parseISO } from 'date-fns';
import { vi } from 'date-fns/locale';

interface DateSelectorProps {
  selectedDate: string;
  availableDates?: string[];
  highlightedDates?: Set<string>;
  onSelect: (date: string) => void;
  daysAhead?: number;
}

const DateSelector: React.FC<DateSelectorProps> = ({
  selectedDate,
  availableDates,
  highlightedDates,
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
        const hasShows = highlightedDates ? highlightedDates.has(dateStr) : false;
        const dayLabel = getLabel(date);
        const dayNum = format(date, 'd');
        const month = format(date, 'MM');

        return (
          <button
            key={dateStr}
            type="button"
            onClick={() => onSelect(dateStr)}
            aria-pressed={isSelected}
            className={`relative flex-shrink-0 flex flex-col items-center px-4 py-2.5 rounded-xl border transition-all min-w-[70px] ${
              isSelected
                ? 'bg-primary-600 border-primary-500 text-white shadow-lg shadow-primary-950/30'
                : hasShows
                ? 'bg-dark-800 border-dark-600 text-white hover:border-primary-500/70'
                : 'bg-dark-800/70 border-dark-700 text-dark-400 hover:border-dark-500 hover:text-dark-200'
            }`}
          >
            <span className="text-xs font-medium opacity-80">{dayLabel}</span>
            <span className="text-xl font-bold leading-tight">{dayNum}</span>
            <span className="text-xs opacity-70">/{month}</span>
            {highlightedDates && (
              <span
                aria-hidden="true"
                className={`mt-1 h-1.5 w-1.5 rounded-full transition-opacity ${
                  hasShows
                    ? isSelected
                      ? 'bg-white opacity-100'
                      : 'bg-primary-400 opacity-100'
                    : 'opacity-0'
                }`}
              />
            )}
          </button>
        );
      })}
    </div>
  );
};

export default DateSelector;
