import React, { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import { Newspaper } from 'lucide-react';
import newsService from '../../services/newsService';
import type { News } from '../../types';
import NewsList from '../../components/news/NewsList';
import { PageLoading } from '../../components/common/Loading';

const NewsCategoryPage: React.FC = () => {
  const { category } = useParams<{ category: string }>();
  const [news, setNews] = useState<News[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    if (!category) return;
    newsService.getNewsByCategory(category)
      .then((d) => setNews(Array.isArray(d) ? d : []))
      .catch(() => setNews([]))
      .finally(() => setLoading(false));
  }, [category]);

  return (
    <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <div className="text-dark-400 text-sm mb-4">
        <a href="/" className="hover:text-white">Trang chủ</a> &gt; <a href="/news" className="hover:text-white">Tin tức</a> &gt; <span className="text-white">{category}</span>
      </div>
      <h1 className="text-3xl font-bold text-white mb-8 inline-flex items-center gap-3"><Newspaper size={30} className="text-primary-400" aria-hidden="true" />{category}</h1>
      {loading ? <PageLoading /> : <NewsList news={news} />}
    </div>
  );
};

export default NewsCategoryPage;
