import React from 'react';
import type { Cinema } from '../../types';
import CinemaCard from './CinemaCard';
import EmptyState from '../common/EmptyState';

interface CinemaListProps {
  cinemas: Cinema[];
}

const CinemaList: React.FC<CinemaListProps> = ({ cinemas }) => {
  if (!cinemas.length) {
    return (
      <EmptyState
        title="Không tìm thấy rạp"
        description="Thử thay đổi bộ lọc hoặc tìm kiếm theo thành phố khác"
      />
    );
  }

  return (
    <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
      {cinemas.map((c) => (
        <CinemaCard key={c.id} cinema={c} />
      ))}
    </div>
  );
};

export default CinemaList;
