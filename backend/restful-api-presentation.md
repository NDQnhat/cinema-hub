# RESTful API — Backend Presentation

## Kiến trúc tổng quan

```
Client (React/Vue)
       |
   (HTTP/JSON)
       |
Spring Boot REST API  ←  JWT Auth
       |
   Services
       |
   Repositories (JPA)
       |
    MySQL
```

- Base URL: `/api/v1`
- Response chuẩn: `ApiResponse<T>` { success, message, data, timestamp }
- Pagination: `PagedResponse<T>` { content, pageNo, pageSize, totalElements, totalPages, last }
- Authentication: JWT (Access + Refresh Token)

---

## 1. Authentication (`/auth`)

| Method | Endpoint | Mô tả |
|--------|----------|-------|
| POST | `/auth/register` | Đăng ký tài khoản |
| POST | `/auth/login` | Đăng nhập → JWT |
| POST | `/auth/refresh` | Refresh token |
| POST | `/auth/logout` | Đăng xuất |

**Login Request:**
```json
{
  "email": "user@example.com",
  "password": "********"
}
```

**Login Response:**
```json
{
  "success": true,
  "data": {
    "accessToken": "eyJhbG...",
    "refreshToken": "dGhpcyBp...",
    "tokenType": "Bearer",
    "expiresIn": 900
  }
}
```

---

## 2. Movies (`/movies`)

| Method | Endpoint | Mô tả |
|--------|----------|-------|
| GET | `/movies` | Danh sách phim (phân trang, filter status) |
| GET | `/movies/{id}` | Chi tiết phim |
| GET | `/movies/coming-soon` | Phim sắp chiếu |
| GET | `/movies/sort-by-duration` | Sắp xếp theo thời lượng |
| GET | `/movies/by-type` | Lọc theo thể loại phim |
| GET | `/movies/search` | Tìm kiếm nâng cao |

**Search params:** `keyword`, `genreId`, `type`, `country`, `year`

**Movie Response:**
```json
{
  "id": 1,
  "title": "Inception",
  "description": "Một tên trộm đánh cắp bí mật từ tiềm thức...",
  "durationMinutes": 148,
  "releaseDate": "2010-07-16",
  "ageLimit": 16,
  "posterUrl": "https://...",
  "status": "NOW_SHOWING",
  "country": "US",
  "type": "SCI_FI",
  "genres": ["Hành động", "Khoa học viễn tưởng"],
  "director": "Christopher Nolan",
  "actors": ["Leonardo DiCaprio", "Joseph Gordon-Levitt"]
}
```

---

## 3. Cinemas (`/cinemas`)

| Method | Endpoint | Mô tả |
|--------|----------|-------|
| GET | `/cinemas` | Danh sách rạp đang hoạt động |
| GET | `/cinemas/{id}` | Chi tiết rạp |
| GET | `/cinemas/city/{city}` | Rạp theo thành phố |
| GET | `/cinemas/nearby` | Rạp gần đây (lat/lng/radius) |

**Cinema Response:**
```json
{
  "id": 1,
  "name": "CGV Vincom",
  "address": "Số 1 Nguyễn Huệ, Q.1",
  "city": "Hồ Chí Minh",
  "phone": "028 3925 8888",
  "parkingInfo": "Tầng hầm B1",
  "latitude": 10.7769,
  "longitude": 106.7009
}
```

---

## 4. Showtimes (`/showtimes`)

| Method | Endpoint | Mô tả |
|--------|----------|-------|
| GET | `/showtimes/by-movie?movieId=1&date=2026-06-20` | Suất chiếu theo phim + ngày |
| GET | `/showtimes/by-movie/dates?movieId=1` | Các ngày có suất chiếu |
| GET | `/showtimes/by-cinema?cinemaId=1&date=2026-06-20` | Suất chiếu theo rạp + ngày |

**Showtime Response:**
```json
{
  "id": 100,
  "movieId": 1,
  "movieTitle": "Inception",
  "cinemaName": "CGV Vincom",
  "roomName": "Phòng 3",
  "startTime": "2026-06-20T14:00:00",
  "endTime": "2026-06-20T16:28:00",
  "basePrice": 90000,
  "roomType": "STANDARD"
}
```

---

## 5. Seats (`/seats`)

| Method | Endpoint | Mô tả |
|--------|----------|-------|
| GET | `/seats/showtime/{showtimeId}` | Sơ đồ ghế cho suất chiếu |

**Seat Map Response:**
```json
{
  "showtimeId": 100,
  "roomName": "Phòng 3",
  "seats": [
    { "id": 1, "row": "A", "seatNumber": 1, "seatType": "STANDARD", "price": 90000, "status": "AVAILABLE" },
    { "id": 2, "row": "A", "seatNumber": 2, "seatType": "STANDARD", "price": 90000, "status": "BOOKED" },
    { "id": 20, "row": "B", "seatNumber": 5, "seatType": "VIP", "price": 130000, "status": "AVAILABLE" }
  ]
}
```

**Seat status:** `AVAILABLE`, `BOOKED`, `HOLD`

---

## 6. Bookings (`/bookings`) — Cần Auth USER

| Method | Endpoint | Mô tả |
|--------|----------|-------|
| POST | `/bookings` | Tạo booking mới |
| PUT | `/bookings/{id}/confirm` | Xác nhận booking |
| PUT | `/bookings/{id}/cancel` | Hủy booking |

**Booking Request:**
```json
{
  "showtimeId": 100,
  "seatIds": [1, 3, 5]
}
```

**Booking Lifecycle:**

```
PENDING ──→ CONFIRMED ──→ (Check-in tại rạp)
   │
   └──→ CANCELLED / EXPIRED
```

---

## 7. Combos (`/combos`)

| Method | Endpoint | Mô tả |
|--------|----------|-------|
| GET | `/combos` | Danh sách combo bắp nước |
| POST | `/combos/add-to-booking` | Thêm combo vào booking |

**Combo Response:**
```json
{
  "id": 1,
  "name": "Combo Tiết Kiệm",
  "description": "1 bắp lớn + 1 nước ngọt",
  "price": 55000,
  "category": "POPCORN_DRINK"
}
```

---

## 8. Promotions (`/promotions`)

| Method | Endpoint | Mô tả |
|--------|----------|-------|
| POST | `/promotions/apply` | Áp dụng mã giảm giá |

**Apply Request:**
```json
{
  "bookingId": 200,
  "promotionCode": "WELCOME20"
}
```

---

## 9. Reviews (`/reviews`)

| Method | Endpoint | Mô tả |
|--------|----------|-------|
| POST | `/reviews` | Gửi đánh giá phim |

**Review Request:**
```json
{
  "movieId": 1,
  "rating": 4,
  "comment": "Phim rất hay!",
  "isSpoiler": false
}
```

---

## 10. News (`/movies/news`)

| Method | Endpoint | Mô tả |
|--------|----------|-------|
| GET | `/movies/news` | Danh sách tin tức |
| GET | `/movies/news/{id}` | Chi tiết tin tức |
| GET | `/movies/news/category/{category}` | Tin tức theo danh mục |

---

## Error Handling

```json
{
  "success": false,
  "message": "Không tìm thấy tài nguyên",
  "code": 404,
  "errors": null,
  "data": null,
  "timestamp": "2026-06-20T10:30:00"
}
```

| HTTP Status | Ý nghĩa |
|-------------|---------|
| 400 | Validation lỗi / Business error |
| 401 | Unauthorized |
| 403 | Forbidden |
| 404 | Resource not found |
| 409 | Conflict (vd: ghế đã được đặt) |
| 500 | Internal server error |

---

## Bảo mật

- **JWT** với Access Token (15 phút) + Refresh Token (7 ngày)
- Role-based: `USER`, `STAFF`, `ADMIN` (qua `@PreAuthorize`)
- Endpoints public: `GET /movies/**`, `GET /cinemas/**`, `GET /showtimes/**`, `GET /seats/**`, `GET /combos/**`, `POST /auth/**`
- CORS giới hạn cho Vite dev servers (`localhost:5173-5176`)

---

## Caching

| Cache | TTL | Max |
|-------|-----|-----|
| movies | 10 phút | 500 items |
| seatMap | 10 phút | 500 items |
| showtimes | 10 phút | 500 items |

---

## Sơ đồ luồng dữ liệu chính

```
User ──→ Chọn phim ──→ Chọn rạp & suất chiếu ──→ Chọn ghế
                           │
                    GET /showtimes/by-movie
                           │
                    GET /seats/showtime/{id}
                           │
                    POST /bookings (giữ ghế)
                           │
                    POST /promotions/apply (giảm giá)
                           │
                    POST /payments/initiate (thanh toán)
                           │
                    PUT /bookings/{id}/confirm (xác nhận)
```
