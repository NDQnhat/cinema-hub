import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import PaymentMethodSelector from './PaymentMethodSelector';

describe('PaymentMethodSelector', () => {
  it('shows Napas and VietQR when demo mode is disabled', () => {
    render(<PaymentMethodSelector selected={null} onSelect={vi.fn()} showMock={false} />);

    expect(screen.getByRole('radio', { name: /Napas/i })).toBeInTheDocument();
    expect(screen.getByRole('radio', { name: /VietQR/i })).toBeInTheDocument();
    expect(screen.queryByRole('radio', { name: /Thanh toán mô phỏng/i })).not.toBeInTheDocument();
  });

  it('shows only simulated demo payment and disables real gateways when showMock is true', () => {
    const onSelect = vi.fn();
    render(<PaymentMethodSelector selected="MOCK" onSelect={onSelect} showMock={true} />);

    const demoRadio = screen.getByRole('radio', { name: /Thanh toán mô phỏng \(Demo\)/i });
    expect(demoRadio).toBeInTheDocument();
    expect(demoRadio).toHaveAttribute('aria-checked', 'true');
    expect(screen.queryByRole('radio', { name: /^Napas/i })).not.toBeInTheDocument();
    expect(screen.queryByRole('radio', { name: /^VietQR/i })).not.toBeInTheDocument();
    expect(screen.getByText(/Không phát sinh giao dịch tiền thật/i)).toBeInTheDocument();
    expect(screen.getByText(/PayOS \(Napas\)/i)).toBeInTheDocument();
    expect(screen.getByText(/SePay \(VietQR\)/i)).toBeInTheDocument();

    fireEvent.click(demoRadio);
    expect(onSelect).toHaveBeenCalledWith('MOCK');
  });
});
