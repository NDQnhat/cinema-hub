import React, { useEffect, useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { Popcorn } from 'lucide-react';
import comboService from '../../services/comboService';
import bookingService from '../../services/bookingService';
import useBookingStore from '../../stores/bookingStore';
import useUIStore from '../../stores/uiStore';
import type { Combo } from '../../types';
import ComboCard from '../../components/booking/ComboCard';
import BookingSummary from '../../components/booking/BookingSummary';
import Button from '../../components/common/Button';
import { SectionLoading } from '../../components/common/Loading';
import { extractError } from '../../utils/cn';

const ComboPage: React.FC = () => {
  const { bookingId } = useParams<{ bookingId: string }>();
  const navigate = useNavigate();
  const { showError } = useUIStore();
  const { selectedSeats, selectedCombos, ticketTotal, updateComboQuantity, setSelectedCombos, setComboTotal } = useBookingStore();
  const hydratedRef = React.useRef(false);
  const [combos, setCombos] = useState<Combo[]>([]);
  const [fallbackTicketTotal, setFallbackTicketTotal] = useState<number>(0);
  const [loading, setLoading] = useState(true);
  const [submitting, setSubmitting] = useState(false);

  useEffect(() => {
    let cancelled = false;
    comboService.getCombos()
      .then((d) => {
        if (!cancelled) setCombos(Array.isArray(d) ? d.filter((c) => c.isAvailable) : []);
      })
      .catch(() => {
        if (!cancelled) setCombos([]);
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => { cancelled = true; };
  }, []);

  useEffect(() => {
    if (!bookingId || hydratedRef.current) return;
    let cancelled = false;
    bookingService.getBookingById(Number(bookingId))
      .then((b) => {
        if (cancelled || hydratedRef.current) return;
        hydratedRef.current = true;
        if (b.ticketTotal) setFallbackTicketTotal(b.ticketTotal);
        if (b.combos && b.combos.length > 0 && selectedCombos.length === 0) {
          setSelectedCombos(b.combos.map((c) => ({ comboId: c.comboId, quantity: c.quantity })));
        }
      })
      .catch(() => {});
    return () => { cancelled = true; };
  }, [bookingId, selectedCombos.length, setSelectedCombos]);

  const effectiveTicketTotal = selectedSeats.length > 0 ? ticketTotal : fallbackTicketTotal;

  // Sync combo total into store
  const comboTotal = selectedCombos.reduce((sum, c) => {
    const price = combos.find((cb) => cb.id === c.comboId)?.price || 0;
    return sum + price * c.quantity;
  }, 0);

  useEffect(() => {
    setComboTotal(comboTotal);
  }, [comboTotal, setComboTotal]);

  const handleContinue = async () => {
    setSubmitting(true);
    try {
      const items = selectedCombos.filter((c) => c.quantity > 0);
      await comboService.replaceBookingCombos(Number(bookingId), items);
      navigate(`/booking/${bookingId}/checkout`);
    } catch (err) {
      showError(extractError(err));
    } finally {
      setSubmitting(false);
    }
  };

  const handleSkip = async () => {
    setSubmitting(true);
    try {
      await comboService.replaceBookingCombos(Number(bookingId), []);
      setSelectedCombos([]);
      navigate(`/booking/${bookingId}/checkout`);
    } catch (err) {
      showError(extractError(err));
    } finally {
      setSubmitting(false);
    }
  };

  const getQty = (comboId: number) => selectedCombos.find((c) => c.comboId === comboId)?.quantity || 0;

  return (
    <div className="flex flex-col lg:flex-row min-h-[calc(100vh-56px)]">
      {/* Main */}
      <div className="flex-1 p-4 lg:p-8">
        <h2 className="text-2xl font-bold text-white mb-6 inline-flex items-center gap-3"><Popcorn size={26} className="text-primary-400" aria-hidden="true" />Chọn bắp nước</h2>
        {loading ? <SectionLoading /> : combos.length === 0 ? (
          <div className="text-dark-400 text-center py-12">Hiện không có combo nào</div>
        ) : (
          <div className="space-y-3">
            {combos.map((combo) => (
              <ComboCard
                key={combo.id}
                combo={combo}
                quantity={getQty(combo.id)}
                onIncrease={() => updateComboQuantity(combo.id, getQty(combo.id) + 1)}
                onDecrease={() => updateComboQuantity(combo.id, getQty(combo.id) - 1)}
              />
            ))}
          </div>
        )}
      </div>

      {/* Sidebar */}
      <div className="lg:w-80 p-4 lg:p-6 border-t lg:border-t-0 lg:border-l border-white/5">
        <BookingSummary
          selectedSeats={selectedSeats}
          selectedCombos={selectedCombos}
          combos={combos}
          ticketTotal={effectiveTicketTotal}
          comboTotal={comboTotal}
          totalPrice={effectiveTicketTotal + comboTotal}
          onContinue={handleContinue}
          continueLabel="Tiếp tục đến Thanh toán"
          continueLoading={submitting}
          extraActions={
            <Button variant="ghost" size="sm" fullWidth onClick={handleSkip} className="text-dark-400 mt-2">
              Bỏ qua combo
            </Button>
          }
        />
      </div>
    </div>
  );
};

export default ComboPage;
