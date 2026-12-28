import axiosClient from '../api/axiosClient';
import { mapPaymentInitiation, mapPaymentStatus } from '../api/adapters';
import type { InitiatePaymentRequest, InitiatePaymentResponse, PaymentStatusResponse } from '../types';

const paymentService = {
  initiatePayment: async (data: InitiatePaymentRequest): Promise<InitiatePaymentResponse> => {
    const res = await axiosClient.post('/payments/initiate', null, {
      params: {
        bookingId: data.bookingId,
        returnUrl: data.returnUrl,
        cancelUrl: data.cancelUrl,
      },
    });
    return mapPaymentInitiation(res.data);
  },
  createSepayPayment: async (data: { bookingId: number }): Promise<InitiatePaymentResponse> => {
    const res = await axiosClient.post('/payments/sepay/create', null, { params: { bookingId: data.bookingId } });
    return mapPaymentInitiation(res.data);
  },
  checkSepayStatus: async (orderCode: string): Promise<PaymentStatusResponse> => {
    const res = await axiosClient.get(`/payments/sepay/check-status/${orderCode}`);
    return mapPaymentStatus(res.data, orderCode);
  },
  checkPayosStatus: async (orderCode: string): Promise<PaymentStatusResponse> => {
    const res = await axiosClient.get(`/payments/payos/check-status/${orderCode}`);
    return mapPaymentStatus(res.data, orderCode);
  },
  confirmFreeBooking: async (bookingId: number): Promise<void> => {
    await axiosClient.post(`/payments/confirm-free/${bookingId}`);
  },
  mockSuccess: async (bookingId: number): Promise<void> => {
    await axiosClient.post(`/payments/mock-success/${bookingId}`);
  },
};

export default paymentService;
