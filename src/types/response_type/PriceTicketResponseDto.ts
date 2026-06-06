import type { DayType } from "../enum_type/DayType";
import type { TimeSlot } from "../enum_type/TimeSlot";
import type { HallType } from "../enum_type/HallType";

export interface PriceTicketResponseDTO {
  id: number;
  dayType: DayType;
  timeSlot: TimeSlot;
  seatTypeId: number;
  hallType: HallType;
  surchargeAmount: number;
}
