export interface SeatTypeResponse {
  id: number;
  name: string;       // e.g. 'STANDARD', 'VIP', 'SWEETBOX'
  extraPrice: number; // additional price for this seat type
}
