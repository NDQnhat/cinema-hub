import type { RoomType } from "../enum_type/RoomType";

export interface ScreenRequestDTO {
  cinemaId: number;
  name: string;
  roomType: RoomType;
  capacity: number;
  isActive: boolean;
}
