import { render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import PaymentResultPage from './PaymentResultPage';
import bookingService from '../../services/bookingService';
import paymentService from '../../services/paymentService';

vi.mock('../../services/bookingService', () => ({
  default: { getBookingById: vi.fn() },
}));
vi.mock('../../services/paymentService', () => ({
  default: { checkPayosStatus: vi.fn() },
}));

describe('PaymentResultPage (UW-4)', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('renders dedicated refunded state without retry payment button', async () => {
    vi.mocked(bookingService.getBookingById).mockResolvedValue({
      id: 42,
      userId: 1,
      showtimeId: 2,
      bookingCode: 'BK42',
      totalAmount: 100000,
      status: 'REFUNDED',
      paymentStatus: 'REFUNDED',
    });

    render(
      <MemoryRouter initialEntries={['/payment/result?bookingId=42']}>
        <Routes>
          <Route path="/payment/result" element={<PaymentResultPage />} />
        </Routes>
      </MemoryRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('Đơn đặt vé đã được hoàn tiền')).toBeInTheDocument();
    });
    expect(screen.queryByText('Thử lại thanh toán')).not.toBeInTheDocument();
    expect(screen.queryByText('Thanh toán thất bại')).not.toBeInTheDocument();
  });

  it('still loads authoritative booking status when checkPayosStatus fails for stale orderCode', async () => {
    vi.mocked(paymentService.checkPayosStatus).mockRejectedValue({ response: { status: 404 } });
    vi.mocked(bookingService.getBookingById).mockResolvedValue({
      id: 55,
      userId: 1,
      showtimeId: 2,
      bookingCode: 'BK55',
      totalAmount: 120000,
      status: 'PAID',
      paymentStatus: 'PAID',
    });

    render(
      <MemoryRouter initialEntries={['/payment/result?bookingId=55&orderCode=STALE123']}>
        <Routes>
          <Route path="/payment/result" element={<PaymentResultPage />} />
        </Routes>
      </MemoryRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('Thanh toán thành công!')).toBeInTheDocument();
    });
    expect(bookingService.getBookingById).toHaveBeenCalledWith(55);
  });
});
