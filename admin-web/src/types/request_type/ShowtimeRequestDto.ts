import type { ShowtimeStatus } from "../enum_type/ShowtimeStatus";

export interface ShowtimeRequestDTO {
  movieId: number;
  roomId: number;
  startTime: string;
  endTime?: string;
  basePrice: number;
  status?: ShowtimeStatus;
}
