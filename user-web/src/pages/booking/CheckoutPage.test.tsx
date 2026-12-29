import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import CheckoutPage from './CheckoutPage';
import bookingService from '../../services/bookingService';
import promotionService from '../../services/promotionService';
import loyaltyService from '../../services/loyaltyService';
import useBookingStore from '../../stores/bookingStore';
import usePaymentStore from '../../stores/paymentStore';

vi.mock('../../services/bookingService', () => ({
  default: {
    getBookingById: vi.fn(),
    expireBooking: vi.fn(),
    cancelBooking: vi.fn(),
  },
}));
vi.mock('../../services/promotionService', () => ({
  default: {
    getSavedPromotions: vi.fn(),
    applyPromotion: vi.fn(),
  },
}));
vi.mock('../../services/loyaltyService', () => ({
  default: {
    getMyProfile: vi.fn(),
    redeemPoints: vi.fn(),
  },
}));

describe('CheckoutPage (UW-1, UW-2, UW-5)', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    sessionStorage.clear();
    useBookingStore.getState().resetBooking();
    usePaymentStore.getState().resetPayment();
    vi.mocked(promotionService.getSavedPromotions).mockResolvedValue([]);
    vi.mocked(loyaltyService.getMyProfile).mockResolvedValue(null as never);
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it('discards stored SePay QR session when amount no longer matches booking total (UW-1)', async () => {
    sessionStorage.setItem(
      'cinemahub_sepay_session_99',
      JSON.stringify({
        orderCode: 'SEPAY_OLD',
        qrCode: 'https://img.vietqr.io/old.png',
        amount: 200000,
        transferContent: 'MOVBK99',
      })
    );
    vi.mocked(bookingService.getBookingById).mockResolvedValue({
      id: 99,
      userId: 1,
      showtimeId: 2,
      bookingCode: 'BK99',
      ticketTotal: 150000,
      comboTotal: 0,
      discountAmount: 0,
      totalAmount: 150000,
      status: 'PENDING',
      paymentStatus: 'UNPAID',
      expiresAt: new Date(Date.now() + 600_000).toISOString(),
    });

    render(
      <MemoryRouter initialEntries={['/booking/99/checkout']}>
        <Routes>
          <Route path="/booking/:bookingId/checkout" element={<CheckoutPage />} />
        </Routes>
      </MemoryRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('Thanh toán')).toBeInTheDocument();
    });
    expect(sessionStorage.getItem('cinemahub_sepay_session_99')).toBeNull();
    expect(screen.queryByText('SEPAY_OLD')).not.toBeInTheDocument();
  });

  it('clears stored SePay QR when applying a voucher succeeds (UW-1)', async () => {
    sessionStorage.setItem(
      'cinemahub_sepay_session_101',
      JSON.stringify({
        orderCode: 'SEPAY_CUR',
        qrCode: 'https://img.vietqr.io/cur.png',
        amount: 150000,
        transferContent: 'MOVBK101',
      })
    );
    vi.mocked(bookingService.getBookingById)
      .mockResolvedValueOnce({
        id: 101,
        userId: 1,
        showtimeId: 2,
        bookingCode: 'BK101',
        ticketTotal: 150000,
        totalAmount: 150000,
        status: 'PENDING',
        paymentStatus: 'UNPAID',
        expiresAt: new Date(Date.now() + 600_000).toISOString(),
      })
      .mockResolvedValueOnce({
        id: 101,
        userId: 1,
        showtimeId: 2,
        bookingCode: 'BK101',
        ticketTotal: 150000,
        discountAmount: 50000,
        totalAmount: 100000,
        status: 'PENDING',
        paymentStatus: 'UNPAID',
        expiresAt: new Date(Date.now() + 600_000).toISOString(),
      });
    vi.mocked(promotionService.applyPromotion).mockResolvedValue({
      discountAmount: 50000,
      finalAmount: 100000,
    });

    render(
      <MemoryRouter initialEntries={['/booking/101/checkout']}>
        <Routes>
          <Route path="/booking/:bookingId/checkout" element={<CheckoutPage />} />
        </Routes>
      </MemoryRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('SEPAY_CUR')).toBeInTheDocument();
    });

    const input = screen.getByPlaceholderText(/voucher|mã giảm giá/i);
    fireEvent.change(input, { target: { value: 'SALE50' } });
    fireEvent.click(screen.getByRole('button', { name: 'Áp dụng' }));

    await waitFor(() => {
      expect(sessionStorage.getItem('cinemahub_sepay_session_101')).toBeNull();
      expect(screen.queryByText('SEPAY_CUR')).not.toBeInTheDocument();
    });
  });

  it('redirects to payment result if expire re-sync discovers booking is already PAID (UW-5)', async () => {
    vi.mocked(bookingService.getBookingById)
      .mockResolvedValueOnce({
        id: 105,
        userId: 1,
        showtimeId: 2,
        bookingCode: 'BK105',
        ticketTotal: 100000,
        totalAmount: 100000,
        status: 'PENDING',
        paymentStatus: 'UNPAID',
        expiresAt: new Date(Date.now() - 1000).toISOString(),
      })
      .mockResolvedValueOnce({
        id: 105,
        userId: 1,
        showtimeId: 2,
        bookingCode: 'BK105',
        ticketTotal: 100000,
        totalAmount: 100000,
        status: 'PAID',
        paymentStatus: 'PAID',
      });
    vi.mocked(bookingService.expireBooking).mockRejectedValue(new Error('Already paid'));

    render(
      <MemoryRouter initialEntries={['/booking/105/checkout']}>
        <Routes>
          <Route path="/booking/:bookingId/checkout" element={<CheckoutPage />} />
          <Route path="/payment/result" element={<div>PAYMENT_RESULT_SCREEN</div>} />
        </Routes>
      </MemoryRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('PAYMENT_RESULT_SCREEN')).toBeInTheDocument();
    });
  });
});
