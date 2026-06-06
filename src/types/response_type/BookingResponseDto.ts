import type { BookingStatus } from "../enum_type/BookingStatus";

export interface BookingResponseDTO {
  id: number;
  bookingCode: string;
  userId: number;
  showtimeId: number;
  subtotalTicket: number;
  subtotalFood: number;
  discountAmount: number;
  finalAmount: number;
  status: BookingStatus;
  expiresAt: string;
  createdAt: string;
}
