import React from 'react';
import { useNavigate } from 'react-router-dom';
import { ArrowRight, CalendarDays } from 'lucide-react';
import type { News } from '../../types';
import { getImageUrl } from '../../utils/cn';

interface NewsCardProps {
  news: News;
  variant?: 'default' | 'featured';
}

const categoryLabels: Record<string, string> = {
  NEWS: 'Tin tức',
  REVIEW: 'Đánh giá',
  CELEBRITY: 'Nghệ sĩ',
  GUIDE: 'Hướng dẫn',
  EVENT: 'Sự kiện',
  ALL: 'Tất cả',
};

const NewsCard: React.FC<NewsCardProps> = ({ news, variant = 'default' }) => {
  const navigate = useNavigate();
  const publishedDate = news.publishedAt ? new Date(news.publishedAt).toLocaleDateString('vi-VN') : '';

  if (variant === 'featured') {
    return (
      <div
        className="relative rounded-lg overflow-hidden cursor-pointer group h-64 shadow-xl shadow-black/20"
        onClick={() => navigate(`/news/${news.id}`)}
      >
        <img
          src={getImageUrl(news.thumbnailUrl || news.imageUrl)}
          alt={news.title}
          className="w-full h-full object-cover transition-transform duration-500 group-hover:scale-105"
        />
        <div className="absolute inset-0 bg-gradient-to-t from-black/90 via-black/40 to-transparent" />
        <div className="absolute bottom-0 left-0 p-5">
          {news.category && (
            <span className="text-xs px-2.5 py-1 rounded-full bg-primary-600 text-white font-medium mb-2 inline-block">
              {categoryLabels[news.category] || news.category}
            </span>
          )}
          <h3 className="text-white font-bold text-lg leading-tight line-clamp-2 group-hover:text-primary-300 transition-colors">
            {news.title}
          </h3>
          <p className="text-dark-400 text-xs mt-1 inline-flex items-center gap-1">
            <CalendarDays size={13} aria-hidden="true" />
            {publishedDate}
          </p>
        </div>
      </div>
    );
  }

  return (
    <div
      className="glass-card overflow-hidden card-hover cursor-pointer group flex flex-col"
      onClick={() => navigate(`/news/${news.id}`)}
    >
      <div className="relative h-44 overflow-hidden">
        <img
          src={getImageUrl(news.thumbnailUrl || news.imageUrl)}
          alt={news.title}
          className="w-full h-full object-cover transition-transform duration-500 group-hover:scale-105"
          loading="lazy"
        />
        {news.category && (
          <div className="absolute top-3 left-3">
            <span className="text-xs px-2.5 py-1 rounded-full bg-primary-600/90 text-white font-medium">
              {categoryLabels[news.category] || news.category}
            </span>
          </div>
        )}
      </div>
      <div className="p-4 flex flex-col flex-1">
        <h3 className="text-white font-semibold text-sm leading-snug line-clamp-2 group-hover:text-primary-300 transition-colors mb-2">
          {news.title}
        </h3>
        {news.summary && (
          <p className="text-dark-400 text-xs line-clamp-2 mb-3 flex-1">{news.summary}</p>
        )}
        <div className="flex items-center justify-between gap-3 text-xs text-dark-500">
          <span className="inline-flex items-center gap-1 min-w-0">
            <CalendarDays size={13} aria-hidden="true" />
            {publishedDate}
          </span>
          <span className="text-primary-400 font-medium inline-flex items-center gap-1 group-hover:text-primary-300 transition-colors">
            Đọc tiếp
            <ArrowRight size={14} aria-hidden="true" />
          </span>
        </div>
      </div>
    </div>
  );
};

export default NewsCard;
