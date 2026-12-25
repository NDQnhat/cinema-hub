import type { PaymentProvider } from "../enum_type/PaymentProvider";
import type { PaymentStatus } from "../enum_type/PaymentStatus";

export interface PaymentRequestDTO {
  bookingId: number;
  provider: PaymentProvider;
  transactionCode: string;
  amount: number;
  status: PaymentStatus;
  paidAt: string;
  rawResponse: string;
}
