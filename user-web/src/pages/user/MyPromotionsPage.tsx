import React, { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { Gift } from 'lucide-react';
import promotionService from '../../services/promotionService';
import type { Promotion } from '../../types';
import PromotionCard from '../../components/user/PromotionCard';
import { PageLoading } from '../../components/common/Loading';
import EmptyState from '../../components/common/EmptyState';
import Button from '../../components/common/Button';

const MyPromotionsPage: React.FC = () => {
  const navigate = useNavigate();
  const [promotions, setPromotions] = useState<Promotion[]>([]);
  const [publicPromos, setPublicPromos] = useState<Promotion[]>([]);
  const [loading, setLoading] = useState(true);
  const [tab, setTab] = useState<'saved' | 'public'>('saved');

  useEffect(() => {
    Promise.all([
      promotionService.getSavedPromotions().catch(() => []),
      promotionService.getPublicPromotions().catch(() => []),
    ]).then(([saved, pub]) => {
      setPromotions(Array.isArray(saved) ? saved : []);
      setPublicPromos(Array.isArray(pub) ? pub : []);
    }).finally(() => setLoading(false));
  }, []);

  const displayList = tab === 'saved' ? promotions : publicPromos;

  return (
    <div className="max-w-3xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <h1 className="text-3xl font-bold text-white mb-6 inline-flex items-center gap-3"><Gift size={30} className="text-primary-400" aria-hidden="true" />Voucher của tôi</h1>

      {/* Tabs */}
      <div className="flex gap-2 mb-6">
        {(['saved', 'public'] as const).map((t) => (
          <button
            key={t}
            onClick={() => setTab(t)}
            className={`px-5 py-2.5 rounded-xl font-semibold text-sm transition-all ${
              tab === t ? 'bg-primary-600 text-white' : 'bg-dark-800 text-dark-300 hover:bg-dark-700 border border-dark-700'
            }`}
          >
            {t === 'saved' ? `Đã lưu (${promotions.length})` : 'Khuyến mãi công khai'}
          </button>
        ))}
      </div>

      {loading ? (
        <PageLoading />
      ) : displayList.length === 0 ? (
        <EmptyState
          title={tab === 'saved' ? 'Chưa có voucher nào' : 'Không có khuyến mãi'}
          description={tab === 'saved' ? 'Bạn chưa lưu voucher nào. Hãy đặt vé để nhận voucher!' : 'Hiện không có chương trình khuyến mãi công khai.'}
          action={
            tab === 'saved' ? (
              <Button variant="primary" onClick={() => navigate('/movies')}>Đặt vé ngay</Button>
            ) : undefined
          }
        />
      ) : (
        <div className="space-y-3">
          {displayList.map((p) => (
            <PromotionCard
              key={p.id}
              promotion={p}
              onUse={(code) => navigate(`/movies?voucher=${code}`)}
            />
          ))}
        </div>
      )}
    </div>
  );
};

export default MyPromotionsPage;
