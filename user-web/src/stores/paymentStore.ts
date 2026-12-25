import { create } from 'zustand';
import type { PaymentMethod, PaymentResultStatus } from '../types';

interface PaymentState {
  paymentMethod: PaymentMethod | null;
  paymentStatus: PaymentResultStatus | null;
  orderCode: string | null;
  qrCode: string | null;
  paymentUrl: string | null;
  amount: number | null;
  transferContent: string | null;

  setPaymentMethod: (method: PaymentMethod) => void;
  setPaymentStatus: (status: PaymentResultStatus) => void;
  setOrderCode: (code: string) => void;
  setSepayData: (data: { qrCode?: string; orderCode?: string; amount?: number; transferContent?: string }) => void;
  setPaymentUrl: (url: string) => void;
  resetPayment: () => void;
}

const usePaymentStore = create<PaymentState>((set) => ({
  paymentMethod: null,
  paymentStatus: null,
  orderCode: null,
  qrCode: null,
  paymentUrl: null,
  amount: null,
  transferContent: null,

  setPaymentMethod: (method) => set({ paymentMethod: method }),
  setPaymentStatus: (status) => set({ paymentStatus: status }),
  setOrderCode: (code) => set({ orderCode: code }),
  setSepayData: (data) =>
    set({
      qrCode: data.qrCode || null,
      orderCode: data.orderCode || null,
      amount: data.amount || null,
      transferContent: data.transferContent || null,
    }),
  setPaymentUrl: (url) => set({ paymentUrl: url }),
  resetPayment: () =>
    set({
      paymentMethod: null,
      paymentStatus: null,
      orderCode: null,
      qrCode: null,
      paymentUrl: null,
      amount: null,
      transferContent: null,
    }),
}));

export default usePaymentStore;
