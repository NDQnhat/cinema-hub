import type { RoomType } from "../enum_type/RoomType";

export interface ScreenRoomResponseDTO {
  id: number;
  cinemaId: number;
  name: string;
  roomType: RoomType;
  capacity: number;
  isActive: boolean;
}
