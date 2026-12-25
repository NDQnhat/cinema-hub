import type { SeatType } from "../enum_type/SeatType";

export interface ScreenSeatRequestDTO {
  roomId: number;
  row: string;
  seatNumber: number;
  seatType: SeatType;
  isActive: boolean;
}
