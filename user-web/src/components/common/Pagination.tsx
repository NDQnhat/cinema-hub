import React from 'react';
import { ChevronLeft, ChevronRight } from 'lucide-react';
import Button from './Button';

interface PaginationProps {
  page: number;
  totalPages: number;
  onPageChange: (page: number) => void;
}

const Pagination: React.FC<PaginationProps> = ({ page, totalPages, onPageChange }) => {
  if (totalPages <= 1) return null;

  const pages = [];
  const delta = 2;
  let left = page - delta;
  let right = page + delta;

  if (left < 1) {
    right += 1 - left;
    left = 1;
  }
  if (right > totalPages) {
    left -= right - totalPages;
    right = totalPages;
    left = Math.max(1, left);
  }

  for (let i = left; i <= right; i++) {
    pages.push(i);
  }

  return (
    <div className="flex items-center justify-center gap-2 mt-8 flex-wrap">
      <Button
        variant="secondary"
        size="sm"
        disabled={page <= 1}
        onClick={() => onPageChange(page - 1)}
        aria-label="Trang trước"
      >
        <ChevronLeft size={16} aria-hidden="true" />
      </Button>

      {left > 1 && (
        <>
          <PageBtn num={1} current={page} onClick={onPageChange} />
          {left > 2 && <span className="text-dark-400 px-2">...</span>}
        </>
      )}

      {pages.map((p) => (
        <PageBtn key={p} num={p} current={page} onClick={onPageChange} />
      ))}

      {right < totalPages && (
        <>
          {right < totalPages - 1 && <span className="text-dark-400 px-2">...</span>}
          <PageBtn num={totalPages} current={page} onClick={onPageChange} />
        </>
      )}

      <Button
        variant="secondary"
        size="sm"
        disabled={page >= totalPages}
        onClick={() => onPageChange(page + 1)}
        aria-label="Trang sau"
      >
        <ChevronRight size={16} aria-hidden="true" />
      </Button>
    </div>
  );
};

const PageBtn: React.FC<{ num: number; current: number; onClick: (p: number) => void }> = ({
  num,
  current,
  onClick,
}) => (
  <button
    onClick={() => onClick(num)}
    className={`w-9 h-9 rounded-xl font-semibold text-sm transition-all duration-200 ${
      num === current
        ? 'bg-primary-600 text-white shadow-lg shadow-primary-950/30'
        : 'bg-dark-800 text-dark-300 hover:bg-dark-700 hover:text-white hover:-translate-y-0.5'
    }`}
  >
    {num}
  </button>
);

export default Pagination;
