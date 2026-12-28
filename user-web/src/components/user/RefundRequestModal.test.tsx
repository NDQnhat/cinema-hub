import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import RefundRequestModal from './RefundRequestModal';
import bookingService, { type BankOption, type RefundRequestItem } from '../../services/bookingService';
import useUIStore from '../../stores/uiStore';

vi.mock('../../services/bookingService', async (importOriginal) => {
  const actual = await importOriginal<typeof import('../../services/bookingService')>();
  return {
    ...actual,
    default: {
      ...actual.default,
      getBanks: vi.fn(),
    },
  };
});

const BANKS: BankOption[] = [
  { bin: '970436', code: 'VCB', name: 'Vietcombank', shortName: 'VCB', logo: 'https://api.vietqr.io/img/VCB.png' },
  { bin: '970422', code: 'MB', name: 'MBBank', shortName: 'MB', logo: 'https://api.vietqr.io/img/MB.png' },
];

describe('RefundRequestModal', () => {
  beforeEach(() => {
    vi.mocked(bookingService.getBanks).mockResolvedValue(BANKS);
    useUIStore.setState({ toasts: [] });
  });

  it('loads banks, filters by BIN/name, validates fields, and submits normalized payload', async () => {
    const onSubmit = vi.fn().mockResolvedValue(undefined);
    const onClose = vi.fn();

    render(
      <RefundRequestModal
        isOpen
        mode="create"
        submitting={false}
        onClose={onClose}
        onSubmit={onSubmit}
      />
    );

    await waitFor(() => {
      expect(screen.getByRole('option', { name: /VCB \(970436\)/ })).toBeInTheDocument();
    });

    // Submitting without bank must not call onSubmit
    await userEvent.click(screen.getByRole('button', { name: 'Gửi yêu cầu hoàn tiền' }));
    expect(onSubmit).not.toHaveBeenCalled();

    // Filter bank list by BIN
    await userEvent.type(screen.getByPlaceholderText(/Tìm ngân hàng/), '970422');
    expect(screen.queryByRole('option', { name: /VCB \(970436\)/ })).not.toBeInTheDocument();
    expect(screen.getByRole('option', { name: /MB \(970422\)/ })).toBeInTheDocument();

    await userEvent.selectOptions(screen.getByRole('combobox'), '970422');

    // Too short account number rejected
    const accInput = screen.getByPlaceholderText(/Chỉ nhập chữ số/);
    await userEvent.type(accInput, '12345');
    await userEvent.type(screen.getByPlaceholderText(/NGUYEN VAN A/), 'nguyen van a');
    await userEvent.type(screen.getByPlaceholderText(/Nhập lý do/), 'Đổi lịch chiếu');
    await userEvent.click(screen.getByRole('button', { name: 'Gửi yêu cầu hoàn tiền' }));
    expect(onSubmit).not.toHaveBeenCalled();

    // Valid numeric account (strips non-digits)
    await userEvent.clear(accInput);
    await userEvent.type(accInput, '0123-456-789');
    expect(accInput).toHaveValue('0123456789');

    await userEvent.click(screen.getByRole('button', { name: 'Gửi yêu cầu hoàn tiền' }));
    await waitFor(() => {
      expect(onSubmit).toHaveBeenCalledWith({
        reason: 'Đổi lịch chiếu',
        bankBin: '970422',
        bankName: 'MBBank',
        bankShortName: 'MB',
        bankLogoUrl: 'https://api.vietqr.io/img/MB.png',
        bankAccountNo: '0123456789',
        bankAccountName: 'NGUYEN VAN A',
      });
    });
  });

  it('prefills fields in resubmit mode and disables buttons while submitting', async () => {
    const initial: RefundRequestItem = {
      id: 7,
      bookingId: 99,
      bookingCode: 'BK99',
      amount: 150000,
      reason: 'Sai số tài khoản cũ',
      status: 'REJECTED',
      bankBin: '970436',
      bankName: 'Vietcombank',
      bankShortName: 'VCB',
      bankAccountNo: '1234567890',
      bankAccountName: 'TRAN VAN C',
      hasProof: false,
    };

    render(
      <RefundRequestModal
        isOpen
        mode="resubmit"
        initialData={initial}
        submitting
        onClose={vi.fn()}
        onSubmit={vi.fn()}
      />
    );

    await waitFor(() => {
      expect(screen.getByDisplayValue('1234567890')).toBeInTheDocument();
      expect(screen.getByDisplayValue('TRAN VAN C')).toBeInTheDocument();
      expect(screen.getByDisplayValue('Sai số tài khoản cũ')).toBeInTheDocument();
    });

    expect(screen.getByRole('button', { name: 'Gửi lại yêu cầu' })).toBeDisabled();
    expect(screen.getByRole('button', { name: 'Hủy' })).toBeDisabled();
  });
});
