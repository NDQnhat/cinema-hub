import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import StaffCheckInPage from './StaffCheckInPage';
import { StaffApis } from '../../apis/cores/staff.apis';

vi.mock('../../apis/cores/staff.apis', () => ({
  StaffApis: {
    checkInByCode: vi.fn(),
    checkInByImage: vi.fn(),
  },
}));

describe('StaffCheckInPage', () => {
  beforeEach(() => {
    vi.mocked(StaffApis.checkInByCode).mockReset();
    vi.mocked(StaffApis.checkInByImage).mockReset();
  });

  it('disables submit when input is empty or whitespace only', async () => {
    render(<StaffCheckInPage />);
    const submitBtn = screen.getByRole('button', { name: 'Check-in' });
    expect(submitBtn).toBeDisabled();

    await userEvent.type(screen.getByPlaceholderText(/Token hoặc URL QR/), '   ');
    expect(submitBtn).toBeDisabled();
  });

  it('handles valid QR check-in, clears input, and records history', async () => {
    const qrToken = 'https://cinemahub.vn/checkin?token=qr-token-valid-001';
    vi.mocked(StaffApis.checkInByCode).mockResolvedValue({
      id: 10,
      ticketCode: 'TCK-001',
      status: 'USED',
      checkedIn: true,
      checkedInAt: '2026-12-28T15:00:00Z',
    });

    render(<StaffCheckInPage />);
    const input = screen.getByPlaceholderText(/Token hoặc URL QR/);
    await userEvent.type(input, qrToken);
    await userEvent.click(screen.getByRole('button', { name: 'Check-in' }));

    await waitFor(() => {
      expect(StaffApis.checkInByCode).toHaveBeenCalledWith(qrToken);
      expect(screen.getByText('HỢP LỆ — CHO PHÉP VÀO RẠP')).toBeInTheDocument();
      expect(screen.getByText(/Mã vé: TCK-001/)).toBeInTheDocument();
      expect(screen.getByText('Lịch sử phiên làm việc (1)')).toBeInTheDocument();
    });
    expect(input).toHaveValue('');
  });

  it('displays Vietnamese rejection message on invalid/used ticket', async () => {
    vi.mocked(StaffApis.checkInByCode).mockRejectedValue(new Error('Vé này đã được sử dụng trước đó'));

    render(<StaffCheckInPage />);
    await userEvent.type(screen.getByPlaceholderText(/Token hoặc URL QR/), 'qr-token-used');
    await userEvent.click(screen.getByRole('button', { name: 'Check-in' }));

    await waitFor(() => {
      expect(screen.getByText('TỪ CHỐI CHECK-IN')).toBeInTheDocument();
      expect(screen.getAllByText('Vé này đã được sử dụng trước đó').length).toBeGreaterThanOrEqual(1);
    });
  });

  it('supports QR check-in via image file upload', async () => {
    vi.mocked(StaffApis.checkInByImage).mockResolvedValue({
      id: 11,
      ticketCode: 'TCK-IMG-99',
      status: 'USED',
      checkedIn: true,
    });

    const { container } = render(<StaffCheckInPage />);
    const fileInput = container.querySelector('input[type="file"]') as HTMLInputElement;
    const file = new File(['fake-png'], 'ticket.png', { type: 'image/png' });

    await userEvent.upload(fileInput, file);

    await waitFor(() => {
      expect(StaffApis.checkInByImage).toHaveBeenCalledWith(file);
      expect(screen.getByText('HỢP LỆ — CHO PHÉP VÀO RẠP')).toBeInTheDocument();
      expect(screen.getByText(/Mã vé: TCK-IMG-99/)).toBeInTheDocument();
    });
  });
});
