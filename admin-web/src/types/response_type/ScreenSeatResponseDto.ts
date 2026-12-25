import type { SeatType } from "../enum_type/SeatType";

export interface ScreenSeatResponseDTO {
  id: number;
  roomId: number;
  row: string;
  seatNumber: number;
  seatType: SeatType;
  isActive: boolean;
}
