import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { message } from 'antd';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import RefundsPage from './RefundsPage';
import { RefundsApis } from '../apis/cores/refunds.apis';

vi.mock('../apis/cores/refunds.apis', () => ({
  REJECTION_REASON_OPTIONS: [
    { value: 'INVALID_BANK_ACCOUNT', label: 'Sai số tài khoản ngân hàng' },
  ],
  RefundsApis: {
    getAll: vi.fn(),
    uploadProof: vi.fn(),
    approve: vi.fn(),
    reject: vi.fn(),
    getProofUrl: vi.fn(),
  },
}));

describe('RefundsPage (AW-7)', () => {
  afterEach(() => {
    message.destroy();
  });

  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(RefundsApis.getAll).mockResolvedValue([
      {
        id: 1,
        bookingId: 10,
        bookingCode: 'BK10',
        userId: 5,
        movieTitle: 'Dune',
        userFullName: 'Nguyen Van A',
        userEmail: 'a@test.vn',
        amount: 100000,
        reason: 'Bận đột xuất',
        status: 'PENDING',
        hasProof: false,
        bankName: 'Vietcombank',
        bankShortName: 'VCB',
        bankBin: '970436',
        bankAccountNo: '0123456789',
        bankAccountName: 'NGUYEN VAN A',
        createdAt: '2026-12-28T10:00:00Z',
      },
    ]);
  });

  it('caps admin note at 1000 chars and avoids re-uploading proof on approve retry', async () => {
    vi.mocked(RefundsApis.uploadProof).mockResolvedValue({} as never);
    vi.mocked(RefundsApis.approve)
      .mockRejectedValueOnce(new Error('Temporary failure'))
      .mockResolvedValueOnce({} as never);

    render(<RefundsPage />);
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Duyệt hoàn' })).toBeInTheDocument();
    });

    fireEvent.click(screen.getByRole('button', { name: 'Duyệt hoàn' }));

    const noteArea = screen.getByRole('textbox') as HTMLTextAreaElement;
    expect(noteArea.maxLength).toBe(1000);

    const fileInput = document.querySelector('input[type="file"]') as HTMLInputElement;
    const file = new File(['png-bytes'], 'bill.png', { type: 'image/png' });
    fireEvent.change(fileInput, { target: { files: [file] } });

    fireEvent.click(screen.getByRole('button', { name: 'Xác nhận hoàn tiền' }));
    await waitFor(() => {
      expect(RefundsApis.uploadProof).toHaveBeenCalledTimes(1);
      expect(RefundsApis.approve).toHaveBeenCalledTimes(1);
    });

    // Wait for loading state to settle after the rejected approve call, then retry
    const retryBtn = await screen.findByRole('button', { name: /Xác nhận hoàn tiền/ });
    await waitFor(() => expect(retryBtn).toBeEnabled());
    fireEvent.click(retryBtn);
    await waitFor(() => {
      expect(RefundsApis.approve).toHaveBeenCalledTimes(2);
      expect(RefundsApis.getAll).toHaveBeenCalledTimes(2);
    });
    expect(RefundsApis.uploadProof).toHaveBeenCalledTimes(1);
    await waitFor(() => {
      expect(screen.queryByRole('button', { name: 'Xác nhận hoàn tiền' })).not.toBeInTheDocument();
    });
  });
});
