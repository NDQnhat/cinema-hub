export interface ShowtimeDeleteConstraintDTO {
  showtimeId: number;
  roomId: number;
  roomName: string;
  movieTitle: string;
  startTime: string;
  status: string;
}

export interface TicketDeleteConstraintDTO {
  ticketId: number;
  ticketCode: string;
  showtimeId: number;
  roomId: number;
  roomName: string;
  movieTitle: string;
  startTime: string;
  status: string;
}

export interface SoftDeletePreviewDTO {
  targetType: "CINEMA" | "ROOM" | string;
  targetId: number;
  targetName: string;
  roomCount: number;
  seatCount: number;
  showtimes: ShowtimeDeleteConstraintDTO[];
  tickets: TicketDeleteConstraintDTO[];
}
