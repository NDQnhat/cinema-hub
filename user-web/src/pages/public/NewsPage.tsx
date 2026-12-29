import React, { useEffect, useState } from 'react';
import { Newspaper } from 'lucide-react';
import newsService from '../../services/newsService';
import type { News } from '../../types';
import NewsList from '../../components/news/NewsList';
import NewsCategoryTabs from '../../components/news/NewsCategoryTabs';
import { PageLoading } from '../../components/common/Loading';
import ErrorState from '../../components/common/ErrorState';

const NewsPage: React.FC = () => {
  const [news, setNews] = useState<News[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [category, setCategory] = useState('');
  const loadReqIdRef = React.useRef(0);

  const load = async (cat: string) => {
    const reqId = ++loadReqIdRef.current;
    setLoading(true); setError('');
    try {
      const data = cat
        ? await newsService.getNewsByCategory(cat)
        : await newsService.getNews();
      if (reqId !== loadReqIdRef.current) return;
      setNews(Array.isArray(data) ? data : []);
    } catch {
      if (reqId !== loadReqIdRef.current) return;
      setError('Không thể tải tin tức');
    } finally {
      if (reqId === loadReqIdRef.current) setLoading(false);
    }
  };

  useEffect(() => {
    const timer = window.setTimeout(() => {
      void load('');
    }, 0);
    return () => window.clearTimeout(timer);
  }, []);

  const handleCategoryChange = (cat: string) => {
    setCategory(cat);
    load(cat);
  };

  return (
    <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <h1 className="text-3xl font-bold text-white mb-6 inline-flex items-center gap-3">
        <Newspaper size={30} className="text-primary-400" aria-hidden="true" />
        Tin tức điện ảnh
      </h1>
      <div className="mb-6">
        <NewsCategoryTabs selected={category} onChange={handleCategoryChange} />
      </div>
      {loading ? <PageLoading /> : error ? <ErrorState description={error} onRetry={() => load(category)} /> : (
        <NewsList news={news} />
      )}
    </div>
  );
};

export default NewsPage;
