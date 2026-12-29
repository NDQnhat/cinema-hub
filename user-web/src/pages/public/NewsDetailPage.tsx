import React, { useEffect, useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { ArrowLeft } from 'lucide-react';
import newsService from '../../services/newsService';
import type { News } from '../../types';
import { PageLoading } from '../../components/common/Loading';
import ErrorState from '../../components/common/ErrorState';
import { getImageUrl } from '../../utils/cn';
import { sanitizeHtml } from '../../utils/sanitizeHtml';
import useUIStore from '../../stores/uiStore';
import NewsCard from '../../components/news/NewsCard';

const NewsDetailPage: React.FC = () => {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const { showSuccess } = useUIStore();
  const [news, setNews] = useState<News | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    if (!id) return;
    let cancelled = false;
    const timer = window.setTimeout(() => {
      if (cancelled) return;
      setLoading(true);
      setError('');
      newsService.getNewsById(Number(id))
        .then((d) => { if (!cancelled) setNews(d); })
        .catch(() => { if (!cancelled) setError('Không thể tải bài viết'); })
        .finally(() => { if (!cancelled) setLoading(false); });
    }, 0);
    return () => {
      cancelled = true;
      window.clearTimeout(timer);
    };
  }, [id]);

  if (loading) return <PageLoading />;
  if (error || !news) return <ErrorState description={error || 'Không tìm thấy bài viết'} onRetry={() => window.location.reload()} />;

  return (
    <div className="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <button onClick={() => navigate(-1)} className="text-dark-400 hover:text-white text-sm mb-6 flex items-center gap-1 transition-colors">
        <ArrowLeft size={16} aria-hidden="true" /> Quay lại
      </button>

      {/* Category & date */}
      <div className="flex items-center gap-3 mb-4 text-sm text-dark-400">
        {news.category && <span className="text-primary-400 font-medium">{news.category}</span>}
        <span>•</span>
        <span>{news.publishedAt ? new Date(news.publishedAt).toLocaleDateString('vi-VN') : ''}</span>
      </div>

      <h1 className="text-3xl md:text-4xl font-black text-white leading-tight mb-6">{news.title}</h1>

      {/* Cover image */}
      {(news.imageUrl || news.thumbnailUrl) && (
        <div className="rounded-2xl overflow-hidden mb-8">
          <img src={getImageUrl(news.imageUrl || news.thumbnailUrl)} alt={news.title} className="w-full object-cover max-h-96" />
        </div>
      )}

      {/* Content */}
      {news.content ? (
        <div
          className="prose prose-invert max-w-none text-dark-200 leading-relaxed"
          dangerouslySetInnerHTML={{ __html: sanitizeHtml(news.content) }}
        />
      ) : news.summary ? (
        <p className="text-dark-200 leading-relaxed text-lg">{news.summary}</p>
      ) : null}

      {/* Share */}
      <div className="mt-8 pt-6 border-t border-white/10 flex items-center gap-3">
        <span className="text-dark-400 text-sm">Chia sẻ:</span>
        <button
          type="button"
          onClick={() => {
            window.open(
              `https://www.facebook.com/sharer/sharer.php?u=${encodeURIComponent(window.location.href)}`,
              '_blank',
              'noopener,noreferrer'
            );
          }}
          className="text-xs px-3 py-1.5 rounded-full bg-dark-800 text-dark-300 hover:bg-dark-700 hover:text-white transition-all border border-dark-700"
        >
          Facebook
        </button>
        <button
          type="button"
          onClick={() => {
            window.open(
              `https://twitter.com/intent/tweet?url=${encodeURIComponent(window.location.href)}&text=${encodeURIComponent(news.title)}`,
              '_blank',
              'noopener,noreferrer'
            );
          }}
          className="text-xs px-3 py-1.5 rounded-full bg-dark-800 text-dark-300 hover:bg-dark-700 hover:text-white transition-all border border-dark-700"
        >
          Twitter
        </button>
        <button
          type="button"
          onClick={() => {
            void navigator.clipboard?.writeText(window.location.href);
            showSuccess('Đã sao chép liên kết bài viết');
          }}
          className="text-xs px-3 py-1.5 rounded-full bg-dark-800 text-dark-300 hover:bg-dark-700 hover:text-white transition-all border border-dark-700"
        >
          Copy link
        </button>
      </div>

      {/* Related */}
      {news.relatedNews && news.relatedNews.length > 0 && (
        <section className="mt-12">
          <h2 className="text-xl font-bold text-white mb-6">Bài viết liên quan</h2>
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
            {news.relatedNews.slice(0, 3).map((n) => <NewsCard key={n.id} news={n} />)}
          </div>
        </section>
      )}
    </div>
  );
};

export default NewsDetailPage;
