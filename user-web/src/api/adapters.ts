import type {
  Booking,
  BookingStatus,
  AuthResponse,
  Cinema,
  Combo,
  Genre,
  InitiatePaymentResponse,
  Movie,
  PaginatedResponse,
  PaymentResultStatus,
  PaymentStatusResponse,
  Promotion,
  Seat,
  SeatStatus,
  SeatType,
  Showtime,
  User,
  News,
  TicketInfo,
} from '../types';

type ApiEnvelope<T> = {
  success?: boolean;
  message?: string;
  data?: T;
};

type RawObject = Record<string, unknown>;

export const unwrapApiResponse = <T = unknown>(payload: unknown): T => {
  if (isObject(payload) && 'data' in payload) {
    return (payload as ApiEnvelope<T>).data as T;
  }
  return payload as T;
};

export const toNumber = (value: unknown, fallback = 0): number => {
  if (typeof value === 'number' && Number.isFinite(value)) return value;
  if (typeof value === 'string' && value.trim() !== '') {
    const parsed = Number(value);
    return Number.isFinite(parsed) ? parsed : fallback;
  }
  return fallback;
};

export const toStringArray = (value: unknown): string[] => {
  if (Array.isArray(value)) return value.map(String).filter(Boolean);
  if (typeof value === 'string') {
    return value.split(',').map((item) => item.trim()).filter(Boolean);
  }
  return [];
};

export const unwrapList = <T>(payload: unknown, mapper: (item: unknown) => T): T[] => {
  const data = unwrapApiResponse(payload);
  if (Array.isArray(data)) return data.map(mapper);
  if (isObject(data) && Array.isArray(data.content)) return data.content.map(mapper);
  return [];
};

export const unwrapPaged = <T>(payload: unknown, mapper: (item: unknown) => T): PaginatedResponse<T> => {
  const data = unwrapApiResponse(payload);
  if (Array.isArray(data)) {
    return {
      content: data.map(mapper),
      totalElements: data.length,
      totalPages: 1,
      page: 0,
      size: data.length,
    };
  }

  if (!isObject(data)) {
    return { content: [], totalElements: 0, totalPages: 1, page: 0, size: 0 };
  }

  const content = Array.isArray(data.content) ? data.content.map(mapper) : [];
  return {
    content,
    totalElements: toNumber(valueOf(data, 'total_elements', 'totalElements'), content.length),
    totalPages: Math.max(1, toNumber(valueOf(data, 'total_pages', 'totalPages'), 1)),
    page: toNumber(valueOf(data, 'page', 'page_no', 'pageNo'), 0),
    size: toNumber(valueOf(data, 'size', 'page_size', 'pageSize'), content.length),
  };
};

export const mapUser = (payload: unknown): User => {
  const raw = asObject(unwrapApiResponse(payload));
  return {
    id: toNumber(raw.id),
    fullName: String(valueOf(raw, 'full_name', 'fullName') ?? ''),
    email: String(raw.email ?? ''),
    phone: raw.phone ? String(raw.phone) : undefined,
    role: normalizeRole(valueOf(raw, 'role', 'role_name', 'roleName', 'role_id', 'roleId')),
    createdAt: toOptionalString(valueOf(raw, 'created_at', 'createdAt')),
    avatar: toOptionalString(valueOf(raw, 'avatar', 'avatar_url', 'avatarUrl')),
  };
};

export const mapAuthResponse = (payload: unknown): AuthResponse => {
  const raw = asObject(unwrapApiResponse(payload));
  return {
    accessToken: String(valueOf(raw, 'access_token', 'accessToken') ?? ''),
    refreshToken: String(valueOf(raw, 'refresh_token', 'refreshToken') ?? ''),
    user: mapUser(valueOf(raw, 'user')),
  };
};

export const mapMovie = (payload: unknown): Movie => {
  const raw = asObject(unwrapApiResponse(payload));
  const genreNames = toStringArray(valueOf(raw, 'genre_names', 'genreNames'));
  const actorNames = toStringArray(valueOf(raw, 'actor_names', 'actorNames'));
  const releaseDate = valueOf(raw, 'release_date', 'releaseDate');
  const releaseDateStr = releaseDate ? String(releaseDate) : '';
  const yearMatch = /^(\d{4})/.exec(releaseDateStr);
  const parsedReleaseDate = releaseDateStr ? new Date(releaseDateStr) : null;
  const releaseYear = yearMatch
    ? Number(yearMatch[1])
    : parsedReleaseDate && !Number.isNaN(parsedReleaseDate.getTime())
      ? parsedReleaseDate.getFullYear()
      : undefined;

  return {
    id: toNumber(raw.id),
    title: String(raw.title ?? ''),
    description: toOptionalString(raw.description),
    duration: toNumber(valueOf(raw, 'duration_minutes', 'durationMinutes', 'duration')),
    genre: String(raw.genre ?? raw.type ?? genreNames[0] ?? ''),
    country: toOptionalString(raw.country),
    year: raw.year === undefined || raw.year === null || raw.year === '' ? releaseYear : toNumber(raw.year, releaseYear),
    releaseDate: toOptionalString(releaseDate),
    director: toOptionalString(valueOf(raw, 'director', 'director_name', 'directorName')),
    cast: actorNames.length ? actorNames.join(', ') : raw.cast ? String(raw.cast) : undefined,
    ageRating: normalizeAgeRating(valueOf(raw, 'age_rating', 'ageRating', 'age_limit', 'ageLimit')),
    status: String(raw.status ?? 'NOW_SHOWING') as Movie['status'],
    posterUrl: toOptionalString(valueOf(raw, 'poster_url', 'posterUrl')),
    bannerUrl: toOptionalString(valueOf(raw, 'banner_url', 'bannerUrl', 'poster_url', 'posterUrl')),
    trailerUrl: toOptionalString(valueOf(raw, 'trailer_url', 'trailerUrl')),
    rating: valueOf(raw, 'rating', 'imdb_rating', 'imdbRating') === undefined ? undefined : toNumber(valueOf(raw, 'rating', 'imdb_rating', 'imdbRating')),
    ratingCount: valueOf(raw, 'rating_count', 'ratingCount') === undefined ? undefined : toNumber(valueOf(raw, 'rating_count', 'ratingCount')),
    language: toOptionalString(raw.language),
  };
};

export const mapGenre = (payload: unknown): Genre => {
  const raw = asObject(unwrapApiResponse(payload));
  return {
    id: toNumber(raw.id),
    name: String(raw.name ?? ''),
    slug: toOptionalString(raw.slug),
  };
};

export const mapCinema = (payload: unknown): Cinema => {
  const raw = asObject(unwrapApiResponse(payload));
  return {
    id: toNumber(raw.id),
    name: String(raw.name ?? ''),
    address: String(raw.address ?? ''),
    city: String(raw.city ?? ''),
    phone: toOptionalString(raw.phone),
    lat: valueOf(raw, 'lat', 'latitude') !== undefined ? toNumber(valueOf(raw, 'lat', 'latitude')) : undefined,
    lng: valueOf(raw, 'lng', 'longitude') !== undefined ? toNumber(valueOf(raw, 'lng', 'longitude')) : undefined,
    isActive: Boolean(valueOf(raw, 'is_active', 'isActive') ?? true),
    amenities: valueOf(raw, 'parking_info', 'parkingInfo') ? [String(valueOf(raw, 'parking_info', 'parkingInfo'))] : undefined,
    distance: raw.distance === undefined ? undefined : toNumber(raw.distance),
  };
};

export const mapShowtime = (payload: unknown): Showtime => {
  const raw = asObject(unwrapApiResponse(payload));
  const startTime = valueOf(raw, 'start_time', 'startTime');
  return {
    id: toNumber(raw.id),
    movieId: toNumber(valueOf(raw, 'movie_id', 'movieId')),
    movieTitle: toOptionalString(valueOf(raw, 'movie_title', 'movieTitle')),
    moviePoster: toOptionalString(valueOf(raw, 'movie_poster', 'moviePoster', 'poster_url', 'posterUrl')),
    movieDuration: valueOf(raw, 'movie_duration', 'movieDuration', 'duration_minutes', 'durationMinutes') === undefined ? undefined : toNumber(valueOf(raw, 'movie_duration', 'movieDuration', 'duration_minutes', 'durationMinutes')),
    cinemaId: toNumber(valueOf(raw, 'cinema_id', 'cinemaId')),
    cinemaName: toOptionalString(valueOf(raw, 'cinema_name', 'cinemaName')),
    roomId: toNumber(valueOf(raw, 'room_id', 'roomId', 'screen_id', 'screenId')),
    roomName: toOptionalString(valueOf(raw, 'room_name', 'roomName')),
    startTime: String(startTime ?? ''),
    endTime: toOptionalString(valueOf(raw, 'end_time', 'endTime')),
    date: raw.date ? String(raw.date) : startTime ? String(startTime).slice(0, 10) : undefined,
    basePrice: toNumber(valueOf(raw, 'base_price', 'basePrice')),
    status: normalizeShowtimeStatus(raw.status),
    availableSeats: valueOf(raw, 'available_seats', 'availableSeats') === undefined ? undefined : toNumber(valueOf(raw, 'available_seats', 'availableSeats')),
    totalSeats: valueOf(raw, 'total_seats', 'totalSeats') === undefined ? undefined : toNumber(valueOf(raw, 'total_seats', 'totalSeats')),
    language: toOptionalString(raw.language),
    subtitle: toOptionalString(raw.subtitle),
    format: toOptionalString(raw.format),
  };
};

export const mapShowtimeList = (payload: unknown): Showtime[] => {
  const data = unwrapApiResponse(payload);
  if (!Array.isArray(data)) return [];

  return data.flatMap((item) => {
    const raw = asObject(item);
    const nested = raw.showtimes ?? raw.items ?? raw.schedules;
    if (Array.isArray(nested)) {
      return nested.map((showtime) => {
        const mapped = mapShowtime(showtime);
        return {
          ...mapped,
          cinemaId: mapped.cinemaId || toNumber(valueOf(raw, 'cinema_id', 'cinemaId', 'id')),
          cinemaName: mapped.cinemaName || toOptionalString(valueOf(raw, 'cinema_name', 'cinemaName', 'name')),
        };
      });
    }
    return mapShowtime(item);
  });
};

export const mapSeat = (payload: unknown): Seat => {
  const raw = asObject(unwrapApiResponse(payload));
  const seatId = toNumber(valueOf(raw, 'seat_id', 'seatId', 'id'));
  const seatNumber = String(valueOf(raw, 'seat_code', 'seatCode') ?? `${valueOf(raw, 'seat_row', 'seatRow', 'row') ?? ''}${valueOf(raw, 'seat_number', 'seatNumber', 'column') ?? ''}`);

  return {
    id: seatId,
    row: String(valueOf(raw, 'seat_row', 'seatRow', 'row') ?? ''),
    column: toNumber(valueOf(raw, 'seat_number', 'seatNumber', 'column')),
    seatNumber,
    type: normalizeSeatType(valueOf(raw, 'seat_type_name', 'seatTypeName', 'seat_type', 'seatType', 'type')),
    status: normalizeSeatStatus(raw.status),
    price: toNumber(raw.price),
    roomId: valueOf(raw, 'room_id', 'roomId') === undefined ? undefined : toNumber(valueOf(raw, 'room_id', 'roomId')),
  };
};

export const mapBooking = (payload: unknown): Booking => {
  const raw = asObject(unwrapApiResponse(payload));
  const seatNumbers = valueOf(raw, 'seat_numbers', 'seatNumbers') ? toStringArray(valueOf(raw, 'seat_numbers', 'seatNumbers')) : toStringArray(valueOf(raw, 'seat_codes', 'seatCodes'));
  const status = String(raw.status ?? 'PENDING') as BookingStatus;
  const isPaidLikeStatus = status === 'PAID' || status === 'CHECKED_IN' || status === 'COMPLETED';
  const paymentStatus: Booking['paymentStatus'] =
    status === 'REFUNDED' ? 'REFUNDED' : isPaidLikeStatus ? 'PAID' : 'UNPAID';
  const totalAmount = toNumber(valueOf(raw, 'total_amount', 'totalAmount', 'final_amount', 'finalAmount'));
  const ticketTotal = toNumber(valueOf(raw, 'ticket_total', 'ticketTotal', 'subtotal_ticket', 'subtotalTicket'));
  const comboTotal = toNumber(valueOf(raw, 'combo_total', 'comboTotal', 'subtotal_food', 'subtotalFood'));
  const tickets = Array.isArray(raw.tickets) ? raw.tickets.map(mapTicketInfo) : [];
  const primaryTicket = tickets.find((ticket) => ticket.status === 'VALID') || tickets[0];
  const qrCode = primaryTicket?.qrUrl || primaryTicket?.qrToken || primaryTicket?.ticketCode || toOptionalString(valueOf(raw, 'qr_code', 'qrCode', 'booking_code', 'bookingCode'));

  return {
    id: toNumber(raw.id),
    userId: toNumber(valueOf(raw, 'user_id', 'userId')),
    showtimeId: toNumber(valueOf(raw, 'showtime_id', 'showtimeId')),
    movieId: valueOf(raw, 'movie_id', 'movieId') === undefined ? undefined : toNumber(valueOf(raw, 'movie_id', 'movieId')),
    movieTitle: toOptionalString(valueOf(raw, 'movie_title', 'movieTitle')),
    moviePoster: toOptionalString(valueOf(raw, 'movie_poster', 'moviePoster', 'poster_url', 'posterUrl')),
    cinemaName: toOptionalString(valueOf(raw, 'cinema_name', 'cinemaName')),
    cinemaAddress: toOptionalString(valueOf(raw, 'cinema_address', 'cinemaAddress')),
    roomName: toOptionalString(valueOf(raw, 'room_name', 'roomName')),
    startTime: toOptionalString(valueOf(raw, 'start_time', 'startTime', 'showtime_start_time', 'showtimeStartTime')),
    date: toOptionalString(raw.date),
    seatNumbers,
    discountAmount: toNumber(valueOf(raw, 'discount_amount', 'discountAmount')),
    pointsUsed: toNumber(valueOf(raw, 'points_used', 'pointsUsed')),
    pointsDiscount: toNumber(valueOf(raw, 'points_discount', 'pointsDiscount')),
    ticketTotal,
    comboTotal,
    totalAmount,
    status,
    paymentStatus,
    qrCode,
    bookingCode: toOptionalString(valueOf(raw, 'booking_code', 'bookingCode')),
    refundable: Boolean(valueOf(raw, 'refundable')),
    refundDeadline: toOptionalString(valueOf(raw, 'refund_deadline', 'refundDeadline')),
    tickets,
    createdAt: toOptionalString(valueOf(raw, 'created_at', 'createdAt')),
    expiresAt: toOptionalString(valueOf(raw, 'expires_at', 'expiresAt')),
    combos: Array.isArray(raw.combos) ? raw.combos.map(mapComboOrderItem) : undefined,
  };
};

const mapTicketInfo = (payload: unknown): TicketInfo => {
  const raw = asObject(payload);
  return {
    id: toNumber(raw.id),
    bookingDetailId: valueOf(raw, 'booking_detail_id', 'bookingDetailId') === undefined ? undefined : toNumber(valueOf(raw, 'booking_detail_id', 'bookingDetailId')),
    ticketCode: String(valueOf(raw, 'ticket_code', 'ticketCode') ?? ''),
    qrToken: toOptionalString(valueOf(raw, 'qr_token', 'qrToken')),
    qrUrl: toOptionalString(valueOf(raw, 'qr_url', 'qrUrl')),
    status: String(raw.status ?? 'VALID') as TicketInfo['status'],
    checkedIn: Boolean(valueOf(raw, 'checked_in', 'checkedIn') ?? false),
    checkedInAt: toOptionalString(valueOf(raw, 'checked_in_at', 'checkedInAt')),
    createdAt: toOptionalString(valueOf(raw, 'created_at', 'createdAt')),
  };
};

export const mapCombo = (payload: unknown): Combo => {
  const raw = asObject(unwrapApiResponse(payload));
  return {
    id: toNumber(raw.id),
    name: String(raw.name ?? ''),
    description: toOptionalString(raw.description),
    price: toNumber(raw.price),
    imageUrl: toOptionalString(valueOf(raw, 'image_url', 'imageUrl')),
    isAvailable: Boolean(valueOf(raw, 'is_available', 'isAvailable', 'is_active', 'isActive') ?? true),
  };
};

export const mapPromotion = (payload: unknown, index = 0): Promotion => {
  if (typeof payload === 'string') {
    return {
      id: -(index + 1),
      code: payload,
      name: payload,
      discountType: 'FIXED',
      discountValue: 0,
      status: 'USABLE',
    };
  }

  const raw = asObject(unwrapApiResponse(payload));
  const code = String(valueOf(raw, 'code', 'promo_title', 'promoTitle', 'title', 'name') ?? '');
  return {
    id: toNumber(raw.id, -(index + 1)),
    code,
    name: String(raw.name ?? raw.title ?? code),
    description: toOptionalString(raw.description),
    discountType: String(valueOf(raw, 'discount_type', 'discountType') ?? 'FIXED') as Promotion['discountType'],
    discountValue: toNumber(valueOf(raw, 'discount_value', 'discountValue')),
    minOrderAmount: valueOf(raw, 'min_order_value', 'min_order_amount', 'minOrderAmount') === undefined ? undefined : toNumber(valueOf(raw, 'min_order_value', 'min_order_amount', 'minOrderAmount')),
    maxDiscount: valueOf(raw, 'max_discount', 'maxDiscount') === undefined ? undefined : toNumber(valueOf(raw, 'max_discount', 'maxDiscount')),
    expiresAt: toOptionalString(valueOf(raw, 'end_time', 'expires_at', 'expiresAt')),
    status: String(raw.status ?? 'USABLE') as Promotion['status'],
  };
};

export const mapNews = (payload: unknown): News => {
  const raw = asObject(unwrapApiResponse(payload));
  return {
    id: toNumber(raw.id),
    title: String(raw.title ?? ''),
    content: toOptionalString(raw.content),
    summary: toOptionalString(raw.summary),
    thumbnailUrl: toOptionalString(valueOf(raw, 'thumbnail_url', 'thumbnailUrl')),
    imageUrl: toOptionalString(valueOf(raw, 'image_url', 'imageUrl', 'thumbnail_url', 'thumbnailUrl')),
    category: toOptionalString(raw.category),
    publishedAt: toOptionalString(valueOf(raw, 'published_at', 'publishedAt', 'created_at', 'createdAt')),
    author: toOptionalString(raw.author),
  };
};

export const mapPaymentInitiation = (payload: unknown): InitiatePaymentResponse => {
  const data = unwrapApiResponse(payload);
  if (typeof data === 'string') return { paymentUrl: data };

  const raw = asObject(data);
  return {
    paymentUrl: toOptionalString(valueOf(raw, 'payment_url', 'paymentUrl')),
    orderCode: toOptionalString(valueOf(raw, 'order_code', 'orderCode')),
    qrCode: toOptionalString(valueOf(
      raw,
      'qr_url',
      'qrUrl',
      'qr_code',
      'qrCode',
      'qr_image_url',
      'qrImageUrl',
      'qr_image',
      'qrImage',
      'image_url',
      'imageUrl'
    )),
    amount: raw.amount === undefined ? undefined : toNumber(raw.amount),
    transferContent: toOptionalString(valueOf(raw, 'transfer_content', 'transferContent', 'order_code', 'orderCode')),
  };
};

export const mapPaymentStatus = (payload: unknown, orderCode: string): PaymentStatusResponse => {
  const data = unwrapApiResponse(payload);
  if (typeof data === 'string') {
    return { orderCode, status: normalizePaymentStatus(data) };
  }

  const raw = asObject(data);
  return {
    orderCode: String(valueOf(raw, 'order_code', 'orderCode') ?? orderCode),
    status: normalizePaymentStatus(raw.status),
    amount: raw.amount === undefined ? undefined : toNumber(raw.amount),
    paidAt: toOptionalString(valueOf(raw, 'paid_at', 'paidAt')),
  };
};

export const mapReview = (payload: unknown) => {
  const raw = asObject(unwrapApiResponse(payload));
  return {
    id: toNumber(raw.id),
    userId: toNumber(valueOf(raw, 'user_id', 'userId')),
    userName: toOptionalString(valueOf(raw, 'user_name', 'userName', 'full_name', 'fullName')),
    userAvatar: toOptionalString(valueOf(raw, 'user_avatar', 'userAvatar', 'avatar_url', 'avatarUrl')),
    movieId: toNumber(valueOf(raw, 'movie_id', 'movieId')),
    rating: toNumber(raw.rating),
    comment: String(valueOf(raw, 'comment', 'content') ?? ''),
    createdAt: toOptionalString(valueOf(raw, 'created_at', 'createdAt')),
    likes: valueOf(raw, 'likes', 'like_count', 'likeCount') === undefined ? undefined : toNumber(valueOf(raw, 'likes', 'like_count', 'likeCount')),
  };
};

const mapComboOrderItem = (payload: unknown) => {
  const raw = asObject(payload);
  return {
    comboId: toNumber(valueOf(raw, 'combo_id', 'comboId', 'concession_id', 'concessionId', 'id')),
    comboName: toOptionalString(valueOf(raw, 'combo_name', 'comboName', 'name')),
    quantity: toNumber(raw.quantity, 1),
    price: raw.price === undefined ? undefined : toNumber(raw.price),
    comboPrice: valueOf(raw, 'combo_price', 'comboPrice') === undefined ? undefined : toNumber(valueOf(raw, 'combo_price', 'comboPrice')),
  };
};

const normalizeRole = (value: unknown): User['role'] => {
  if (value === 'STAFF' || value === 'ROLE_STAFF' || value === 2) return 'STAFF';
  if (value === 'ADMIN' || value === 'ROLE_ADMIN' || value === 1) return 'ADMIN';
  return 'USER';
};

const normalizeAgeRating = (value: unknown): Movie['ageRating'] => {
  const age = toNumber(value, -1);
  if (age === 13) return 'C13';
  if (age === 16) return 'C16';
  if (age === 18) return 'C18';
  if (age === 0) return 'P';
  return value ? String(value) : undefined;
};

const normalizeShowtimeStatus = (value: unknown): Showtime['status'] => {
  const status = String(value ?? 'ACTIVE').toUpperCase();
  if (status === 'CANCELLED') return 'CANCELLED';
  if (status === 'FULL') return 'FULL';
  if (status === 'ENDED') return 'ENDED';
  if (status === 'ONGOING') return 'ONGOING';
  return 'ACTIVE';
};

const normalizeSeatType = (value: unknown): SeatType => {
  const type = String(value ?? 'STANDARD').toUpperCase();
  if (type.includes('VIP')) return 'VIP';
  if (type.includes('COUPLE') || type.includes('DOUBLE')) return 'COUPLE';
  return 'STANDARD';
};

const normalizeSeatStatus = (value: unknown): SeatStatus => {
  const status = String(value ?? 'AVAILABLE').toUpperCase();
  if (status === 'BOOKED') return 'BOOKED';
  if (status === 'HELD') return 'HELD';
  if (status === 'MAINTENANCE' || status === 'UNAVAILABLE') return 'UNAVAILABLE';
  return 'AVAILABLE';
};

const normalizePaymentStatus = (value: unknown): PaymentResultStatus => {
  const status = String(value ?? 'PENDING').toUpperCase();
  if (status === 'SUCCESS' || status === 'PAID') return 'SUCCESS';
  if (status === 'FAILED') return 'FAILED';
  if (status === 'EXPIRED') return 'EXPIRED';
  return 'PENDING';
};

const asObject = (value: unknown): RawObject => (isObject(value) ? value : {});

export const valueOf = (raw: RawObject, ...keys: string[]): unknown => {
  for (const key of keys) {
    if (raw[key] !== undefined && raw[key] !== null) return raw[key];
  }
  return undefined;
};

const toOptionalString = (value: unknown): string | undefined =>
  value === undefined || value === null || value === '' ? undefined : String(value);

const isObject = (value: unknown): value is RawObject =>
  typeof value === 'object' && value !== null && !Array.isArray(value);
