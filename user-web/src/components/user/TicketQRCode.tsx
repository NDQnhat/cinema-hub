import React from 'react';
import QRCode from 'react-qr-code';

interface TicketQRCodeProps {
  value?: string;
  bookingCode?: string;
  size?: number;
}

const TicketQRCode: React.FC<TicketQRCodeProps> = ({ value, bookingCode, size = 180 }) => {
  const qrValue = value?.trim();

  return (
  <div className="flex flex-col items-center gap-3">
    <div className="p-4 bg-white rounded-2xl shadow-2xl">
      {qrValue ? (
        <QRCode value={qrValue} size={size} />
      ) : (
        <div
          className="flex items-center justify-center text-center text-xs font-semibold text-dark-500"
          style={{ width: size, height: size }}
        >
          Chưa có dữ liệu QR
        </div>
      )}
    </div>
    {bookingCode && (
      <div className="text-center">
        <p className="text-dark-400 text-xs">Mã vé</p>
        <p className="text-white font-bold font-mono tracking-widest text-lg">{bookingCode}</p>
      </div>
    )}
    <p className="text-dark-500 text-xs text-center">Xuất trình mã QR tại quầy check-in</p>
  </div>
  );
};

export default TicketQRCode;
