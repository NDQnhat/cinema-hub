# 📘 MOVIE BOOKING SYSTEM — REST API DOCUMENTATION
> Version: 1.0.0 | Base URL: `http://localhost:8080/api/v1`
> Authentication: Bearer JWT Token

---

## 📐 Versioning Strategy
- URL-based versioning: `/api/v1/...`
- Configured via `server.servlet.context-path=/api/v1`

## 🔑 JWT Authentication Flow
```
1. POST /auth/register  →  Tạo tài khoản
2. POST /auth/login     →  Nhận accessToken (15 phút) + refreshToken (7 ngày)
3. Authorization: Bearer <accessToken>  →  Đính kèm trong header mọi request
4. POST /auth/refresh   →  Đổi refreshToken cũ lấy cặp token mới (Token Rotation)
5. POST /auth/logout    →  Revoke refreshToken
```

## 📊 Standard Response Format
### Success Response
```json
{
  "success": true,
  "message": "Success",
  "data": { ... },
  "timestamp": "2026-05-16T10:00:00"
}
```
### Error Response
```json
{
  "success": false,
  "message": "Validation failed",
  "errors": ["email: must not be blank"],
  "errorId": "a1b2c3d4-uuid",
  "timestamp": "2026-05-16T10:00:00"
}
```

### HTTP Status Code Convention
| Code | Meaning |
|------|---------|
| 200  | OK — Thao tác thành công |
| 201  | Created — Tạo mới thành công |
| 400  | Bad Request — Dữ liệu không hợp lệ / Business logic lỗi |
| 401  | Unauthorized — Chưa đăng nhập / Token hết hạn |
| 403  | Forbidden — Không có quyền truy cập |
| 404  | Not Found — Tài nguyên không tồn tại |
| 409  | Conflict — Xung đột dữ liệu (vd: email đã tồn tại) |
| 500  | Internal Server Error — Lỗi hệ thống (kèm errorId để trace) |

---

## 1️⃣ AUTHENTICATION MODULE

### 1.1 Đăng ký tài khoản
```
POST /auth/register
```
**Auth:** Public | **Roles:** Không yêu cầu

**Request Body:**
```json
{
  "full_name": "Nguyễn Văn A",
  "email": "user@gmail.com",
  "phone": "0901234567",
  "password": "SecurePass@123"
}
```
**Response (201):**
```json
{
  "success": true,
  "message": "User registered successfully",
  "data": null,
  "timestamp": "2026-05-16T10:00:00"
}
```
**Validation Rules:**
- `email`: Required, unique, valid email format
- `password`: Required, min 8 ký tự
- `fullName`: Required
- `phone`: Optional, format đầu số VN (`@ValidPhoneNumber`)

**Errors:**
- `EMAIL_ALREADY_EXISTS` (409)
- `INVALID_PASSWORD_FORMAT` (400)
- `VALIDATION_FAILED` (400)

---

### 1.2 Đăng nhập
```
POST /auth/login
```
**Auth:** Public | **Roles:** Không yêu cầu

**Request Body:**
```json
{
  "email": "user@gmail.com",
  "password": "SecurePass@123"
}
```
**Response (200):**
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "accessToken": "eyJhbGciOiJIUzI1NiJ9...",
    "refreshToken": "eyJhbGciOiJIUzI1NiJ9...",
    "user": {
      "id": 1,
      "email": "user@gmail.com",
      "fullName": "Nguyễn Văn A",
      "avatarUrl": null,
      "isActive": true,
      "lastLoginAt": "2026-05-16T10:00:00"
    }
  }
}
```
**Errors:**
- `INVALID_CREDENTIALS` (401)
- `ACCOUNT_DISABLED` (403)

---

### 1.3 Refresh Token
```
POST /auth/refresh
```
**Auth:** Public | **Roles:** Không yêu cầu

**Request Body:**
```json
{
  "refreshToken": "eyJhbGciOiJIUzI1NiJ9..."
}
```
**Response (200):** Trả về cặp token mới (Token Rotation)
```json
{
  "success": true,
  "data": {
    "accessToken": "NEW_ACCESS_TOKEN",
    "refreshToken": "NEW_REFRESH_TOKEN",
    "user": { ... }
  }
}
```
**Errors:**
- `INVALID_REFRESH_TOKEN` (401)
- `TOKEN_EXPIRED_OR_REVOKED` (401)

---

### 1.4 Đăng xuất
```
POST /auth/logout
```
**Auth:** Public | **Roles:** Không yêu cầu

**Request Body:**
```json
{
  "refresh_token": "eyJhbGciOiJIUzI1NiJ9..."
}
```
**Response (200):**
```json
{
  "success": true,
  "message": "Logout successful",
  "data": null
}
```

---

## 2️⃣ MOVIE MODULE

### 2.1 Lấy danh sách phim (có phân trang & lọc)
```
GET /movies?status=NOW_SHOWING&page=0&size=10
```
**Auth:** Public | **Roles:** Không yêu cầu
**Cache:** `@Cacheable("movies")` — TTL 10 phút

**Query Parameters:**
| Param  | Type       | Required | Description |
|--------|-----------|----------|-------------|
| status | enum      | No       | `NOW_SHOWING`, `COMING_SOON`, `ENDED` |
| page   | int       | No       | Default: 0 |
| size   | int       | No       | Default: 10 |

**Response (200):**
```json
{
  "success": true,
  "data": {
    "content": [
      {
        "id": 1,
        "title": "Avengers: Endgame",
        "slug": "avengers-endgame-123",
        "description": "...",
        "durationMinutes": 182,
        "releaseDate": "2026-05-01",
        "posterUrl": "https://...",
        "trailerUrl": "https://youtube.com/...",
        "status": "NOW_SHOWING",
        "country": "US",
        "director": "Anthony Russo",
        "genres": ["Action", "Sci-Fi"],
        "actors": ["Robert Downey Jr.", "Chris Evans"]
      }
    ],
    "page": 0,
    "size": 10,
    "totalElements": 50,
    "totalPages": 5,
    "last": false
  }
}
```

---

### 2.2 Xem chi tiết phim
```
GET /movies/{id}
```
**Auth:** Public | **Roles:** Không yêu cầu

---

### 2.3 Phim sắp chiếu
```
GET /movies/coming-soon?page=0&size=10
```
**Auth:** Public

---

### 2.4 Tìm kiếm phim nâng cao
```
GET /movies/search?keyword=avenger&genreId=1&country=US&year=2026&page=0&size=10
```
**Auth:** Public
**Support:** Tìm theo tên (keyword gần đúng), thể loại, quốc gia, năm phát hành. Có thể kết hợp nhiều điều kiện.

---

### 2.5 [ADMIN] Tạo phim
```
POST /movies/admin
```
**Auth:** Bearer Token | **Roles:** `ROLE_ADMIN`

**Request Body:**
```json
{
  "title": "Avengers: Endgame",
  "description": "The epic conclusion...",
  "durationMinutes": 182,
  "releaseDate": "2026-05-01",
  "ageLimit": "PG13",
  "posterUrl": "https://...",
  "trailerUrl": "https://youtube.com/...",
  "status": "COMING_SOON",
  "country": "US",
  "directorId": 1,
  "genreIds": [1, 3],
  "actorIds": [5, 8, 12]
}
```
**Response (201):** MovieResponseDTO

---

### 2.6 [ADMIN] Cập nhật phim
```
PUT /movies/admin/{id}
```
**Auth:** Bearer Token | **Roles:** `ROLE_ADMIN`
**Cache:** `@CacheEvict("movies")` — tự động xóa cache khi cập nhật

---

### 2.7 [ADMIN] Xóa phim
```
DELETE /movies/admin/{id}
```
**Auth:** Bearer Token | **Roles:** `ROLE_ADMIN`

---

## 3️⃣ SHOWTIME MODULE

### 3.1 Lấy lịch chiếu theo phim và ngày
```
GET /showtimes?movieId=1&date=2026-05-16
```
**Auth:** Public
**⚠️ Status:** Stub implementation — trả về `List.of()`.

---

### 3.2 Lấy lịch chiếu theo rạp và ngày
```
GET /showtimes?cinemaId=1&date=2026-05-16
```
**Auth:** Public
**⚠️ Status:** Stub implementation.

---

### 3.3 [ADMIN] Tạo suất chiếu
```
POST /showtimes
```
**Auth:** Bearer Token | **Roles:** `ROLE_ADMIN`

**Request Body:**
```json
{
  "movieId": 1,
  "roomId": 3,
  "startTime": "2026-05-16T14:00:00",
  "basePrice": 85000
}
```
**Business Rules:**
- `endTime` tự động tính = `startTime` + durationMinutes + 15 phút dọn dẹp
- Kiểm tra xung đột giờ chiếu trong cùng phòng (conflict check)

**Errors:**
- `MOVIE_NOT_FOUND` (404)
- `ROOM_NOT_FOUND` (404)
- `SHOWTIME_CONFLICT` (409)

---

## 4️⃣ SEAT MANAGEMENT MODULE

### 4.1 Giữ ghế tạm thời (Hold Seats)
> Gọi nội bộ qua BookingService, không có REST endpoint riêng.

**Business Rules:**
- Sử dụng `@Lock(PESSIMISTIC_WRITE)` — SELECT ... FOR UPDATE
- Ghế giữ tối đa 5 phút
- Không cho 2 user đặt cùng 1 ghế

### 4.2 [BACKGROUND] Giải phóng ghế hết hạn
```
@Scheduled(fixedDelay = 60000)
releaseExpiredHeldSeats()
```
- Quét ghế `HELD` có `heldUntil < now()` → chuyển `AVAILABLE`

---

## 5️⃣ BOOKING MODULE

### 5.1 Tạo đơn đặt vé
```
POST /bookings
```
**Auth:** Bearer Token | **Roles:** `ROLE_USER`

**Request Body:**
```json
{
  "userId": 1,
  "showtimeId": 5,
  "seatIds": [10, 11, 12]
}
```
**Business Rules:**
- Hold ghế trước (Pessimistic Lock)
- Snapshot giá vé vào `BookingDetail.ticketPrice`
- Booking ở trạng thái `PENDING`, hết hạn sau 10 phút

**Response (201):** Booking object

---

### 5.2 Xác nhận đơn
```
PUT /bookings/{id}/confirm
```
**Auth:** Bearer Token

**Business Rules:** Chỉ booking `PENDING` mới được confirm.

---

### 5.3 Hủy đơn
```
PUT /bookings/{id}/cancel
```
**Auth:** Bearer Token

**Business Rules:**
- Chỉ user sở hữu booking mới được hủy
- Tự động giải phóng ghế về `AVAILABLE`

---

### 5.4 [BACKGROUND] Hủy booking hết hạn
```
@Scheduled(fixedDelay = 60000)
cancelExpiredBookings()
```
- Quét booking `PENDING` có `expiresAt < now()` → chuyển `EXPIRED` + giải phóng ghế

---

## 6️⃣ COMBO / CONCESSION MODULE

### 6.1 Danh sách combo
```
GET /combos
```
**Auth:** Public
**⚠️ Status:** Stub — trả về `List.of()`.

---

### 6.2 Thêm combo vào booking
```
POST /bookings/{id}/add-combo
```
**Auth:** Bearer Token

**Request Body:**
```json
{
  "concessionId": 1,
  "quantity": 2
}
```
**Business Rules:**
- Kiểm tra stock trước khi trừ (Pessimistic Lock)
- Ném `ComboOutOfStockException` nếu hết hàng
- Cập nhật `subtotalFood` và `finalAmount` trong booking

---

## 7️⃣ PROMOTION MODULE

### 7.1 Áp mã giảm giá
```
POST /bookings/{id}/apply-voucher
```
**Auth:** Bearer Token

**Request Body:**
```json
{
  "code": "SUMMER2026"
}
```
**Business Rules:**
- Validate: code tồn tại, còn hạn, `usedCount < usageLimit`
- PERCENT: `discount = min(value% × total, maxDiscount)`
- FIXED_AMOUNT: `discount = value`
- Optimistic Lock (`@Version`) trên `usedCount` chống race condition

**Errors:**
- `PROMOTION_NOT_FOUND` (404)
- `PROMOTION_NOT_VALID` (400)
- `PROMOTION_USAGE_LIMIT_REACHED` (409)
- `MIN_ORDER_VALUE_NOT_MET` (400)

---

## 8️⃣ PAYMENT MODULE

### 8.1 Khởi tạo thanh toán
```
POST /payments/initiate
```
**Auth:** Bearer Token

**Request Body:**
```json
{
  "bookingId": 1
}
```
**Response (200):**
```json
{
  "success": true,
  "data": "https://sandbox.vnpayment.vn/paymentv2/vpcpay.html?transactionCode=VNP_A1B2C3D4E5"
}
```
**Business Rules:**
- Booking phải ở trạng thái `PENDING` hoặc `CONFIRMED`
- Tạo record Payment với `PaymentStatus.PENDING`

---

### 8.2 Webhook thanh toán (VNPay Callback)
```
POST /payments/webhook
```
**Auth:** Public (VNPay server gọi)

**Request Body:**
```json
{
  "transactionCode": "VNP_A1B2C3D4E5",
  "vnp_ResponseCode": "00"
}
```
**Business Rules:**
- `vnp_ResponseCode = "00"` → Payment SUCCESS + Booking PAID
- Khác "00" → Payment FAILED + Booking CANCELLED
- **Atomic Transaction** đảm bảo Payment + Booking đồng bộ

---

## 9️⃣ MEMBERSHIP MODULE

### 9.1 Tích điểm thành viên
> Gọi nội bộ sau khi Payment SUCCESS. Chưa có REST endpoint.

**Service Method:**
```
MembershipService.awardPoints(userId, amount)
```
**Rank Logic:**
| Tier     | Điểm tích lũy |
|----------|---------------|
| BRONZE   | 0 — 999       |
| SILVER   | 1,000 — 4,999 |
| GOLD     | 5,000 — 9,999 |
| PLATINUM | 10,000+       |

---

## 🔟 REVIEW MODULE

### 10.1 Tạo review phim
```
POST /movies/{id}/reviews
```
**Auth:** Bearer Token | **Roles:** `ROLE_USER`

**Request Body:**
```json
{
  "rating": 5,
  "content": "Phim hay quá!"
}
```
**Business Rules:**
- Chỉ user có `Booking.status = PAID` cho movie đó mới được review
- Mỗi user chỉ review 1 lần / phim (`UNIQUE(user_id, movie_id)`)

**Errors:**
- `ALREADY_REVIEWED` (409)
- `MUST_PURCHASE_TICKET` (403)

---

## 1️⃣1️⃣ STAFF MODULE

### 11.1 Check-in vé bằng QR
```
POST /staff/checkin
```
**Auth:** Bearer Token | **Roles:** `ROLE_STAFF`

**Request Body:**
```json
{
  "qrCode": "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
}
```
**Business Rules:**
- Tìm Ticket theo `qrToken`
- Nếu đã check-in → ném `AlreadyCheckedInException`
- Set `checkedIn = true`, `checkedInAt = now()`

---

## 1️⃣2️⃣ ADMIN ANALYTICS MODULE

### 12.1 Báo cáo doanh thu
```
GET /admin/analytics/revenue?from=2026-01-01&to=2026-05-15
```
**Auth:** Bearer Token | **Roles:** `ROLE_ADMIN`, `ROLE_SUPER_ADMIN`
**⚠️ Status:** Stub — trả về `List.of()`.

### 12.2 Thống kê vé bán
```
GET /admin/analytics/tickets?period=WEEKLY
```
**⚠️ Status:** Stub.

### 12.3 Top phim theo doanh thu
```
GET /admin/analytics/top-movies?limit=10
```
**⚠️ Status:** Stub.

### 12.4 Thống kê người dùng
```
GET /admin/users/stats
```
**⚠️ Status:** Stub.

---

## 🔧 SYSTEM / INFRA ENDPOINTS

### Health Check
```
GET /actuator/health
```
**Auth:** Public (nên giới hạn trên Production)
- Custom `DatabaseHealthIndicator` ping MySQL connection

### Swagger UI
```
GET /swagger-ui.html
```
**Auth:** Public (Development only)

---

## ⚙️ Pagination Response Format
```json
{
  "content": [ ... ],
  "page": 0,
  "size": 10,
  "totalElements": 100,
  "totalPages": 10,
  "last": false
}
```

## 🔐 Security Notes
- Password: BCrypt hashing
- Token: HMAC-SHA256
- Session: Stateless (no HTTP session)
- CORS: Cho phép cấu hình qua `CorsConfig`
- CSRF: Disabled (do Stateless API)
- Rate Limit: Chưa triển khai — khuyến nghị thêm bucket4j hoặc API Gateway
