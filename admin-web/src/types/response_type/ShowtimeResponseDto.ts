import type { ShowtimeStatus } from "../enum_type/ShowtimeStatus";

export interface ShowtimeResponseDTO {
  id: number;
  movieId: number;
  screenId: number;
  roomId: number;
  startTime: string;
  endTime: string;
  basePrice: number;
  status: ShowtimeStatus;
  createdAt: string;
}
