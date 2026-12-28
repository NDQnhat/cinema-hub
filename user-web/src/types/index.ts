// ==================== AUTH ====================
export interface User {
  id: number;
  fullName: string;
  email: string;
  phone?: string;
  role: 'USER' | 'STAFF' | 'ADMIN';
  createdAt?: string;
  avatar?: string;
}

export interface AuthResponse {
  accessToken: string;
  // refreshToken không còn trong body — được server ghi vào HttpOnly Cookie
  refreshToken?: string;
  user: User;
}

export interface LoginRequest {
  email: string;
  password: string;
}

export interface RegisterRequest {
  fullName: string;
  email: string;
  phone: string;
  password: string;
  confirmPassword: string;
}

export interface RefreshTokenRequest {
  refreshToken: string;
}

// ==================== MOVIE ====================
export type MovieStatus = 'NOW_SHOWING' | 'COMING_SOON' | 'ENDED';
export type MovieGenre = 'ACTION' | 'COMEDY' | 'ROMANCE' | 'HORROR' | 'ANIMATION' | 'DRAMA' | 'ADVENTURE' | 'THRILLER' | 'SCI_FI' | 'DOCUMENTARY';
export type AgeRating = 'P' | 'C13' | 'C16' | 'C18' | 'K';

export interface Movie {
  id: number;
  title: string;
  originalTitle?: string;
  description?: string;
  duration: number; // minutes
  genre: MovieGenre | string;
  country?: string;
  year?: number;
  releaseDate?: string;
  director?: string;
  cast?: string;
  ageRating?: AgeRating | string;
  status: MovieStatus;
  posterUrl?: string;
  bannerUrl?: string;
  trailerUrl?: string;
  rating?: number;
  ratingCount?: number;
  language?: string;
}

export interface Genre {
  id: number;
  name: string;
  slug?: string;
}

export interface MovieFilterParams {
  keyword?: string;
  status?: MovieStatus;
  genre?: string;
  genreId?: number;
  country?: string;
  year?: number;
  sortBy?: 'newest' | 'duration_asc' | 'duration_desc' | 'rating';
  page?: number;
  size?: number;
}

export interface PaginatedResponse<T> {
  content: T[];
  totalElements: number;
  totalPages: number;
  page: number;
  size: number;
}

// ==================== CINEMA ====================
export interface Cinema {
  id: number;
  name: string;
  address: string;
  city: string;
  description?: string;
  imageUrl?: string;
  phone?: string;
  email?: string;
  lat?: number;
  lng?: number;
  isActive: boolean;
  amenities?: string[];
  distance?: number; // km, only when using nearby
}

export interface CinemaFilter {
  city?: string;
  lat?: number;
  lng?: number;
  radius?: number;
}

// ==================== SHOWTIME ====================
export interface Showtime {
  id: number;
  movieId: number;
  movieTitle?: string;
  moviePoster?: string;
  movieDuration?: number;
  cinemaId: number;
  cinemaName?: string;
  roomId: number;
  roomName?: string;
  startTime: string; // ISO datetime
  endTime?: string;
  date?: string; // YYYY-MM-DD
  basePrice: number;
  status?: 'ACTIVE' | 'CANCELLED' | 'FULL' | 'ONGOING' | 'ENDED';
  availableSeats?: number;
  totalSeats?: number;
  language?: string;
  subtitle?: string;
  format?: string; // 2D, 3D, IMAX
}

export interface ShowtimeByMovieParams {
  movieId: number;
  date?: string;
}

export interface ShowtimeByCinemaParams {
  cinemaId: number;
  date?: string;
}

// ==================== SEATS ====================
export type SeatStatus = 'AVAILABLE' | 'BOOKED' | 'HELD' | 'UNAVAILABLE' | 'MAINTENANCE';
export type SeatType = 'STANDARD' | 'VIP' | 'COUPLE';

export interface Seat {
  id: number;
  row: string;
  column: number;
  seatNumber: string; // e.g., "A1"
  type: SeatType;
  status: SeatStatus;
  price: number;
  roomId?: number;
  isSelected?: boolean;
}

// ==================== BOOKING ====================
export type BookingStatus = 'PENDING' | 'CONFIRMED' | 'PAID' | 'CHECKED_IN' | 'COMPLETED' | 'CANCELLED' | 'EXPIRED' | 'REFUNDED';
export type PaymentStatus = 'UNPAID' | 'PAID' | 'REFUNDED' | 'FAILED';

export interface BookingRequest {
  showtimeId: number;
  seatIds: number[];
}

export interface BookingItem {
  seatId: number;
  seatNumber: string;
  seatType: SeatType;
  price: number;
}

export interface TicketInfo {
  id: number;
  bookingDetailId?: number;
  ticketCode: string;
  qrToken?: string;
  qrUrl?: string;
  status: 'VALID' | 'USED' | 'EXPIRED' | 'CANCELLED';
  checkedIn?: boolean;
  checkedInAt?: string;
  createdAt?: string;
}

export interface Booking {
  id: number;
  userId: number;
  showtimeId: number;
  movieId?: number;
  movieTitle?: string;
  moviePoster?: string;
  cinemaName?: string;
  cinemaAddress?: string;
  roomName?: string;
  startTime?: string;
  date?: string;
  seats?: BookingItem[];
  seatNumbers?: string[];
  combos?: ComboOrderItem[];
  promotionCode?: string;
  discountAmount?: number;
  pointsUsed?: number;
  pointsDiscount?: number;
  ticketTotal?: number;
  comboTotal?: number;
  totalAmount: number;
  status: BookingStatus;
  paymentStatus: PaymentStatus;
  qrCode?: string;
  bookingCode?: string;
  checkedIn?: boolean;
  refundable?: boolean;
  refundDeadline?: string;
  tickets?: TicketInfo[];
  createdAt?: string;
  expiresAt?: string;
}

// ==================== COMBO ====================
export interface Combo {
  id: number;
  name: string;
  description?: string;
  price: number;
  imageUrl?: string;
  isAvailable: boolean;
}

export interface ComboOrderItem {
  comboId: number;
  comboName?: string;
  quantity: number;
  price?: number;
  comboPrice?: number;
}

export interface AddComboRequest {
  bookingId: number;
  comboItems: ComboOrderItem[];
}

// ==================== PROMOTION ====================
export type PromotionStatus = 'USABLE' | 'USED' | 'EXPIRED' | 'INELIGIBLE';
export type DiscountType = 'PERCENT' | 'FIXED' | 'FIXED_AMOUNT';

export interface Promotion {
  id: number;
  code: string;
  name: string;
  description?: string;
  discountType: DiscountType;
  discountValue: number;
  minOrderAmount?: number;
  maxDiscount?: number;
  expiresAt?: string;
  status?: PromotionStatus;
}

export interface ApplyPromotionRequest {
  bookingId: number;
  code: string;
}

export interface ApplyPromotionResponse {
  discountAmount: number;
  finalAmount: number;
  message?: string;
}

// ==================== PAYMENT ====================
export type PaymentMethod = 'VNPAY' | 'SEPAY' | 'MOCK';
export type PaymentResultStatus = 'SUCCESS' | 'FAILED' | 'PENDING' | 'EXPIRED';

export interface InitiatePaymentRequest {
  bookingId: number;
  method: PaymentMethod;
  returnUrl?: string;
  cancelUrl?: string;
}

export interface InitiatePaymentResponse {
  paymentUrl?: string;
  orderCode?: string;
  qrCode?: string;
  amount?: number;
  transferContent?: string;
}

export interface PaymentStatusResponse {
  orderCode: string;
  status: PaymentResultStatus;
  amount?: number;
  paidAt?: string;
}

// ==================== REVIEW ====================
export interface Review {
  id: number;
  userId: number;
  userName?: string;
  userAvatar?: string;
  movieId: number;
  rating: number;
  comment: string;
  createdAt?: string;
  likes?: number;
}

export interface CreateReviewRequest {
  movieId: number;
  bookingId?: number;
  rating: number;
  comment: string;
}

// ==================== NEWS ====================
export type NewsCategory = 'ALL' | 'NEWS' | 'REVIEW' | 'CELEBRITY' | 'GUIDE' | 'EVENT';

export interface News {
  id: number;
  title: string;
  content?: string;
  summary?: string;
  thumbnailUrl?: string;
  imageUrl?: string;
  category?: NewsCategory | string;
  publishedAt?: string;
  author?: string;
  relatedNews?: News[];
}

// ==================== API RESPONSE ====================
export interface ApiResponse<T> {
  success: boolean;
  data: T;
  message?: string;
  error?: string;
}

export interface ApiError {
  message: string;
  status?: number;
  code?: string;
}
