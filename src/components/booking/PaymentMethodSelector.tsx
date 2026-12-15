import React from 'react';
import { Check, Settings } from 'lucide-react';
import type { PaymentMethod } from '../../types';

interface PaymentMethodSelectorProps {
  selected: PaymentMethod | null;
  onSelect: (method: PaymentMethod) => void;
  showMock?: boolean;
}

const paymentLogos = {
  vietqr: 'https://upload.wikimedia.org/wikipedia/commons/7/77/VietQR_Logo.png',
  napas: 'https://upload.wikimedia.org/wikipedia/vi/f/fd/Napas_logo.png',
};

const PaymentLogo = ({ src, alt }: { src: string; alt: string }) => (
  <div className="w-12 h-10 rounded-lg bg-white border border-white/80 flex items-center justify-center overflow-hidden p-1.5">
    <img src={src} alt={alt} className="max-w-full max-h-full object-contain" loading="lazy" />
  </div>
);

const methods: Array<{ id: PaymentMethod; label: string; desc: string; icon: React.ReactNode; selectedClass: string; checkClass: string }> = [
  {
    id: 'VNPAY',
    label: 'Napas',
    desc: 'Thanh toán Napas qua cổng payOS',
    selectedClass: 'border-blue-500 bg-blue-500/10 shadow-lg shadow-blue-950/20',
    checkClass: 'border-blue-500 bg-blue-500',
    icon: <PaymentLogo src={paymentLogos.napas} alt="Napas" />,
  },
  {
    id: 'SEPAY',
    label: 'VietQR',
    desc: 'Quét mã QR ngân hàng để chuyển khoản',
    selectedClass: 'border-emerald-500 bg-emerald-500/10 shadow-lg shadow-emerald-950/20',
    checkClass: 'border-emerald-500 bg-emerald-500',
    icon: <PaymentLogo src={paymentLogos.vietqr} alt="VietQR" />,
  },
];

const PaymentMethodSelector: React.FC<PaymentMethodSelectorProps> = ({
  selected,
  onSelect,
  showMock = false,
}) => {
  const allMethods = showMock
    ? [
        ...methods,
        {
          id: 'MOCK' as PaymentMethod,
          label: 'Mock (Dev)',
          desc: 'Chỉ dùng để test',
          selectedClass: 'border-amber-500 bg-amber-500/10 shadow-lg shadow-amber-950/20',
          checkClass: 'border-amber-500 bg-amber-500',
          icon: (
            <div className="w-10 h-10 rounded-lg bg-amber-700 flex items-center justify-center text-white">
              <Settings size={20} aria-hidden="true" />
            </div>
          ),
        },
      ]
    : methods;

  return (
    <div className="space-y-2" role="radiogroup" aria-label="Phương thức thanh toán">
      {allMethods.map((m) => (
        <button
          key={m.id}
          role="radio"
          aria-checked={selected === m.id}
          onClick={() => onSelect(m.id)}
          className={`w-full flex items-center gap-4 p-4 rounded-lg border transition-all duration-200 text-left ${
            selected === m.id
              ? m.selectedClass
              : 'border-dark-700 bg-dark-800 hover:border-dark-500 hover:-translate-y-0.5'
          }`}
        >
          {m.icon}
          <div className="flex-1">
            <p className="text-white font-semibold text-sm">{m.label}</p>
            <p className="text-dark-400 text-xs">{m.desc}</p>
          </div>
          <div
            className={`w-5 h-5 rounded-full border-2 flex items-center justify-center ${
              selected === m.id ? m.checkClass : 'border-dark-500'
            }`}
          >
            {selected === m.id && <Check size={13} className="text-white" aria-hidden="true" />}
          </div>
        </button>
      ))}
    </div>
  );
};

export default PaymentMethodSelector;
