import React, { useEffect, useMemo, useState } from 'react';
import { Building2, Search } from 'lucide-react';
import bookingService, {
  type BankOption,
  type RefundRequestItem,
  type RefundSubmitPayload,
} from '../../services/bookingService';
import Modal from '../common/Modal';
import Button from '../common/Button';
import useUIStore from '../../stores/uiStore';

interface RefundRequestModalProps {
  isOpen: boolean;
  mode: 'create' | 'resubmit';
  initialData?: RefundRequestItem | null;
  submitting: boolean;
  onClose: () => void;
  onSubmit: (payload: RefundSubmitPayload) => Promise<void>;
}

const RefundRequestModal: React.FC<RefundRequestModalProps> = ({
  isOpen,
  mode,
  initialData,
  submitting,
  onClose,
  onSubmit,
}) => {
  const { showError } = useUIStore();
  const [banks, setBanks] = useState<BankOption[]>([]);
  const [loadingBanks, setLoadingBanks] = useState(false);
  const [bankQuery, setBankQuery] = useState('');
  const [selectedBin, setSelectedBin] = useState('');
  const [accountNo, setAccountNo] = useState('');
  const [accountName, setAccountName] = useState('');
  const [reason, setReason] = useState('');
  const [logoError, setLogoError] = useState<Record<string, boolean>>({});

  useEffect(() => {
    if (!isOpen) return;
    const timer = window.setTimeout(() => {
      setSelectedBin(initialData?.bankBin ?? '');
      setAccountNo(initialData?.bankAccountNo ?? '');
      setAccountName(initialData?.bankAccountName ?? '');
      setReason(initialData?.reason ?? '');
      setBankQuery('');
    }, 0);
    return () => window.clearTimeout(timer);
  }, [isOpen, initialData]);

  useEffect(() => {
    if (!isOpen || banks.length > 0) return;
    let active = true;
    const timer = window.setTimeout(() => {
      if (!active) return;
      setLoadingBanks(true);
      bookingService
        .getBanks()
        .then((list) => {
          if (active) setBanks(list);
        })
        .catch(() => {
          if (active) showError('Không thể tải danh sách ngân hàng. Vui lòng thử lại sau.');
        })
        .finally(() => {
          if (active) setLoadingBanks(false);
        });
    }, 0);
    return () => {
      active = false;
      window.clearTimeout(timer);
    };
  }, [isOpen, banks.length, showError]);

  const filteredBanks = useMemo(() => {
    const q = bankQuery.trim().toLowerCase();
    if (!q) return banks;
    return banks.filter(
      (b) =>
        b.shortName.toLowerCase().includes(q) ||
        b.name.toLowerCase().includes(q) ||
        b.code.toLowerCase().includes(q) ||
        b.bin.includes(q)
    );
  }, [banks, bankQuery]);

  const selectedBank = useMemo(
    () => banks.find((b) => b.bin === selectedBin) ?? null,
    [banks, selectedBin]
  );

  const handleConfirm = async () => {
    if (!selectedBin) {
      showError('Vui lòng chọn ngân hàng nhận tiền hoàn');
      return;
    }
    const cleanAcc = accountNo.replace(/\D/g, '');
    if (cleanAcc.length < 6 || cleanAcc.length > 25) {
      showError('Số tài khoản phải từ 6 đến 25 chữ số');
      return;
    }
    const cleanName = accountName.trim().toUpperCase();
    if (!cleanName) {
      showError('Vui lòng nhập tên chủ tài khoản ngân hàng');
      return;
    }
    const cleanReason = reason.trim();
    if (!cleanReason) {
      showError('Vui lòng nhập lý do yêu cầu hoàn tiền');
      return;
    }
    if (cleanReason.length > 1000) {
      showError('Lý do tối đa 1000 ký tự');
      return;
    }

    await onSubmit({
      reason: cleanReason,
      bankBin: selectedBank?.bin ?? selectedBin,
      bankName: selectedBank?.name ?? initialData?.bankName,
      bankShortName: selectedBank?.shortName ?? initialData?.bankShortName,
      bankLogoUrl: selectedBank?.logo ?? initialData?.bankLogoUrl,
      bankAccountNo: cleanAcc,
      bankAccountName: cleanName,
    });
  };

  return (
    <Modal
      isOpen={isOpen}
      onClose={() => !submitting && onClose()}
      title={mode === 'resubmit' ? 'Chỉnh sửa & gửi lại yêu cầu hoàn tiền' : 'Gửi yêu cầu hoàn tiền'}
      size="lg"
      footer={
        <div className="flex gap-3">
          <Button variant="secondary" fullWidth onClick={onClose} disabled={submitting}>
            Hủy
          </Button>
          <Button variant="danger" fullWidth onClick={handleConfirm} loading={submitting}>
            {mode === 'resubmit' ? 'Gửi lại yêu cầu' : 'Gửi yêu cầu hoàn tiền'}
          </Button>
        </div>
      }
    >
      <div className="space-y-4 max-h-[70vh] overflow-y-auto pr-1">
        <p className="text-dark-300 text-sm">
          Vé đã thanh toán cần được Quản trị viên xét duyệt và chuyển khoản hoàn tiền (áp dụng trước giờ chiếu tối thiểu 12 giờ).
        </p>

        {/* Bank search + select */}
        <div className="space-y-2">
          <label className="block text-xs font-semibold text-dark-300 uppercase tracking-wide">
            Ngân hàng nhận hoàn tiền <span className="text-red-400">*</span>
          </label>
          <div className="relative">
            <Search size={15} className="absolute left-3 top-1/2 -translate-y-1/2 text-dark-500" aria-hidden="true" />
            <input
              type="text"
              value={bankQuery}
              onChange={(e) => setBankQuery(e.target.value)}
              placeholder="Tìm ngân hàng theo tên hoặc mã BIN (VD: VCB, 970436)..."
              className="w-full rounded-xl border border-dark-700 bg-dark-950 pl-9 pr-3 py-2 text-sm text-white placeholder-dark-500 focus:border-primary-500 focus:outline-none"
            />
          </div>
          <select
            value={selectedBin}
            onChange={(e) => setSelectedBin(e.target.value)}
            disabled={loadingBanks}
            className="w-full rounded-xl border border-dark-700 bg-dark-900 px-3 py-2.5 text-sm text-white focus:border-primary-500 focus:outline-none disabled:opacity-60"
          >
            <option value="">
              {loadingBanks ? 'Đang tải danh sách ngân hàng...' : '-- Chọn ngân hàng --'}
            </option>
            {filteredBanks.map((bank) => (
              <option key={bank.bin} value={bank.bin}>
                {bank.shortName} ({bank.bin}) — {bank.name}
              </option>
            ))}
          </select>

          {selectedBank && (
            <div className="flex items-center gap-3 rounded-xl border border-white/10 bg-white/5 px-3 py-2.5">
              {selectedBank.logo && !logoError[selectedBank.bin] ? (
                <img
                  src={selectedBank.logo}
                  alt={selectedBank.shortName}
                  className="h-8 w-16 object-contain rounded bg-white p-1 flex-shrink-0"
                  onError={() => setLogoError((prev) => ({ ...prev, [selectedBank.bin]: true }))}
                />
              ) : (
                <div className="h-8 w-12 rounded bg-dark-800 flex items-center justify-center flex-shrink-0">
                  <Building2 size={16} className="text-dark-400" aria-hidden="true" />
                </div>
              )}
              <div className="min-w-0">
                <p className="text-sm font-semibold text-white truncate">
                  {selectedBank.shortName} <span className="text-xs font-normal text-dark-400">(BIN: {selectedBank.bin})</span>
                </p>
                <p className="text-xs text-dark-400 truncate">{selectedBank.name}</p>
              </div>
            </div>
          )}
        </div>

        {/* Account No & Name */}
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div className="space-y-1.5">
            <label className="block text-xs font-semibold text-dark-300 uppercase tracking-wide">
              Số tài khoản <span className="text-red-400">*</span>
            </label>
            <input
              type="text"
              inputMode="numeric"
              value={accountNo}
              onChange={(e) => setAccountNo(e.target.value.replace(/\D/g, '').slice(0, 25))}
              placeholder="Chỉ nhập chữ số (6-25 số)"
              className="w-full rounded-xl border border-dark-700 bg-dark-900 px-3 py-2.5 text-sm text-white placeholder-dark-500 focus:border-primary-500 focus:outline-none font-mono"
            />
          </div>
          <div className="space-y-1.5">
            <label className="block text-xs font-semibold text-dark-300 uppercase tracking-wide">
              Tên chủ tài khoản <span className="text-red-400">*</span>
            </label>
            <input
              type="text"
              value={accountName}
              onChange={(e) => setAccountName(e.target.value.toUpperCase())}
              placeholder="VD: NGUYEN VAN A"
              className="w-full rounded-xl border border-dark-700 bg-dark-900 px-3 py-2.5 text-sm text-white placeholder-dark-500 focus:border-primary-500 focus:outline-none uppercase"
            />
          </div>
        </div>

        {/* Reason */}
        <div className="space-y-1.5">
          <label className="block text-xs font-semibold text-dark-300 uppercase tracking-wide">
            Lý do hoàn tiền <span className="text-red-400">*</span>
          </label>
          <textarea
            rows={3}
            maxLength={1000}
            value={reason}
            onChange={(e) => setReason(e.target.value)}
            placeholder="Nhập lý do bạn muốn hoàn tiền..."
            className="w-full rounded-xl border border-dark-700 bg-dark-900 px-3 py-2 text-sm text-white placeholder-dark-500 focus:border-primary-500 focus:outline-none"
          />
          <p className="text-[11px] text-dark-500 text-right">{reason.length}/1000</p>
        </div>
      </div>
    </Modal>
  );
};

export default RefundRequestModal;
