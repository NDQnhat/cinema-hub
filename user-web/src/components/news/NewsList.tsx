import React from 'react';
import type { News } from '../../types';
import NewsCard from './NewsCard';
import EmptyState from '../common/EmptyState';

interface NewsListProps {
  news: News[];
}

const NewsList: React.FC<NewsListProps> = ({ news }) => {
  if (!news.length) {
    return <EmptyState title="Không có bài viết" description="Chưa có tin tức nào trong danh mục này" />;
  }
  return (
    <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-5">
      {news.map((n) => <NewsCard key={n.id} news={n} />)}
    </div>
  );
};

export default NewsList;
