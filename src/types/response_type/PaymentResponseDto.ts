import type { PaymentProvider } from "../enum_type/PaymentProvider";
import type { PaymentStatus } from "../enum_type/PaymentStatus";

export interface PaymentResponseDTO {
  id: number;
  bookingId: number;
  provider: PaymentProvider;
  transactionCode: string;
  amount: number;
  status: PaymentStatus;
  paidAt: string | null;
  rawResponse: string;
  createdAt: string;
}
