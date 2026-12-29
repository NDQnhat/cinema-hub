import React, { useState } from 'react';
import { CheckCircle2, ImageOff } from 'lucide-react';
import { formatCurrency } from '../../utils/cn';
import Loading from '../common/Loading';

interface QRPaymentBoxProps {
  qrCode?: string;
  orderCode?: string;
  amount?: number;
  transferContent?: string;
  status: 'PENDING' | 'PAID' | 'FAILED' | 'EXPIRED';
}

const isSafeQrSrc = (value?: string): boolean => {
  if (!value) return false;
  const trimmed = value.trim();
  if (trimmed.startsWith('data:image/png;base64,') || trimmed.startsWith('data:image/jpeg;base64,') || trimmed.startsWith('data:image/webp;base64,')) {
    return true;
  }
  try {
    const parsed = new URL(trimmed);
    return parsed.protocol === 'https:' || (parsed.protocol === 'http:' && (parsed.hostname === 'localhost' || parsed.hostname === '127.0.0.1'));
  } catch {
    return false;
  }
};

const QRPaymentBox: React.FC<QRPaymentBoxProps> = ({
  qrCode,
  orderCode,
  amount,
  transferContent,
  status,
}) => {
  const [failedQrCode, setFailedQrCode] = useState<string | null>(null);
  const safeQr = isSafeQrSrc(qrCode) ? qrCode : undefined;
  const imgError = Boolean(qrCode && (!safeQr || failedQrCode === qrCode));

  return (
  <div className="glass-card p-6 text-center space-y-4">
    <h3 className="text-white font-bold">Quét VietQR để thanh toán</h3>

    {/* QR Code */}
    <div className="flex justify-center">
      {safeQr && !imgError ? (
        <div className="p-4 bg-white rounded-xl inline-block">
          <img src={safeQr} alt="QR thanh toán" className="w-[180px] h-[180px]" onError={() => setFailedQrCode(safeQr)} />
        </div>
      ) : qrCode && imgError ? (
        <div className="w-48 h-48 bg-red-950/30 border border-red-500/30 rounded-xl flex flex-col items-center justify-center gap-2 px-4 text-red-300">
          <ImageOff size={28} aria-hidden="true" />
          <span className="text-xs leading-relaxed">Không tải được ảnh QR từ cổng thanh toán</span>
        </div>
      ) : (
        <div className="w-48 h-48 bg-dark-800 rounded-xl flex items-center justify-center">
          <Loading size="md" />
        </div>
      )}
    </div>

    {/* Order info */}
    {orderCode && (
      <div className="text-sm text-dark-300">
        <p>Mã đơn hàng: <span className="text-white font-bold font-mono">{orderCode}</span></p>
      </div>
    )}
    {amount != null && amount > 0 && (
      <div className="text-lg font-bold text-primary-400">{formatCurrency(amount)}</div>
    )}
    {transferContent && (
      <div className="text-xs text-dark-400 bg-dark-800 rounded-lg px-3 py-2">
        Nội dung: <span className="text-white font-medium">{transferContent}</span>
      </div>
    )}

    {/* Status */}
    <div className="text-sm">
      {status === 'PENDING' && (
        <div className="flex items-center justify-center gap-2 text-yellow-400">
          <div className="w-2 h-2 rounded-full bg-yellow-400 animate-pulse" />
          Đang chờ thanh toán...
        </div>
      )}
      {status === 'PAID' && (
        <div className="flex items-center justify-center gap-2 text-green-400">
          <CheckCircle2 size={20} aria-hidden="true" />
          Thanh toán thành công!
        </div>
      )}
      {(status === 'FAILED' || status === 'EXPIRED') && (
        <div className="text-red-400">
          {status === 'EXPIRED' ? 'QR đã hết hạn' : 'Thanh toán thất bại'}
        </div>
      )}
    </div>

    <p className="text-dark-500 text-xs">Vui lòng không đóng trang trong khi chờ xác nhận</p>
  </div>
  );
};

export default QRPaymentBox;
