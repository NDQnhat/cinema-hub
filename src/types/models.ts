import type { Gender } from "./enum_type/Gender";
import type { PostCategory } from "./enum_type/PostCategory";
import type { ShowtimeStatus } from "./enum_type/ShowtimeStatus";

export interface User {
  id: string;
  firstName: string;
  lastName: string;
  fullName?: string;
  email: string;
  phone: string;
  gender?: Gender;
  role: string;
  isActive: boolean;
  isBanned?: boolean;
  avatarUrl?: string;
  dateOfBirth?: string;
  lastLoginAt?: string;
  createdAt: string;
  updatedAt: string;
}

export interface Showtime {
  id: string;
  movieId: string;
  roomId?: string;
  screenroomId: string;
  startTime: string;
  endTime: string;
  basePrice: number;
  movie?: { title: string };
  screenroom?: { name: string };
  movieTitle?: string;
  screenroomName?: string;
  status?: ShowtimeStatus;
}

export interface Festival {
  id: string;
  title: string;
  description: string;
  content: string;
  date: string;
  location?: string;
  thumbnail: string;
  images: string[];
  isVisible?: boolean;
  createdAt?: string;
  updatedAt?: string;
}

export interface TicketPrice {
  id: string;
  seatType: 'STANDARD' | 'NORMAL' | 'VIP' | 'SWEETBOX' | 'COUPLE';
  movieType: '2D' | '3D';
  dayType: 'WEEKDAY' | 'WEEKEND' | 'HOLIDAY';
  startTime: string;
  endTime: string;
  price: number;
  createdAt: string;
  updatedAt: string;
}

export interface News {
  id: string;
  title: string;
  content: string;
  image?: string;
  category?: PostCategory;
  createdAt: string;
  updatedAt: string;
}
