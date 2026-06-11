# Postman API Test Template - Movie Booking System

This document provides a ready-to-use Postman testing template for the full REST API.
Base URL default: `http://localhost:8080/api/v1`

## 1) Quick setup (Postman)

1. Create a new Environment named `MovieAPI-Local`.
2. Add the variables below:

| Variable | Initial Value | Current Value |
|---|---|---|
| base_url | http://localhost:8080/api/v1 | http://localhost:8080/api/v1 |
| access_token | | |
| refresh_token | | |
| user_id | 1 | 1 |
| admin_token | | |
| staff_token | | |

3. Create a new Collection named `Movie API`.
4. In Collection -> Authorization:
   - Type: Bearer Token
   - Token: `{{access_token}}`
5. For admin-only requests, override Authorization with `{{admin_token}}`.
6. For staff-only requests, override Authorization with `{{staff_token}}`.

## 2) Common test snippets (copy into each request -> Tests)

### 2.1 Success wrapper check
```javascript
pm.test("status is 200/201", function () {
  pm.expect(pm.response.code).to.be.oneOf([200, 201]);
});

pm.test("response has success flag", function () {
  const json = pm.response.json();
  pm.expect(json).to.have.property("success", true);
});
```

### 2.2 Error wrapper check
```javascript
pm.test("error response format", function () {
  const json = pm.response.json();
  pm.expect(json).to.have.property("success", false);
  pm.expect(json).to.have.property("message");
});
```

## 3) AUTH module

### 3.1 Register
- Method: POST
- URL: `{{base_url}}/auth/register`
- Auth: Public
- Body (JSON):
```json
{
  "fullName": "Nguyen Van A",
  "email": "user1@example.com",
  "password": "12345678",
  "phone": "0901234567"
}
```

### 3.2 Login
- Method: POST
- URL: `{{base_url}}/auth/login`
- Auth: Public
- Body (JSON):
```json
{
  "email": "user1@example.com",
  "password": "12345678"
}
```
- Tests (save tokens):
```javascript
const json = pm.response.json();
pm.environment.set("access_token", json.data.access_token || json.data.accessToken);
pm.environment.set("refresh_token", json.data.refresh_token || json.data.refreshToken);
pm.environment.set("user_id", json.data.user?.id || pm.environment.get("user_id"));
```

### 3.3 Refresh token
- Method: POST
- URL: `{{base_url}}/auth/refresh`
- Auth: Public
- Body (JSON):
```json
{
  "refresh_token": "{{refresh_token}}"
}
```

### 3.4 Logout
- Method: POST
- URL: `{{base_url}}/auth/logout`
- Auth: Public
- Body (JSON):
```json
{
  "refresh_token": "{{refresh_token}}"
}
```

## 4) MOVIE module

### 4.1 List movies
- Method: GET
- URL: `{{base_url}}/movies?status=NOW_SHOWING&page=0&size=10`
- Auth: Public

### 4.2 Movie detail
- Method: GET
- URL: `{{base_url}}/movies/1`
- Auth: Public

### 4.3 Coming soon
- Method: GET
- URL: `{{base_url}}/movies/coming-soon?page=0&size=10`
- Auth: Public

### 4.4 Search
- Method: GET
- URL: `{{base_url}}/movies/search?keyword=avenger&genreId=1&country=US&year=2026&page=0&size=10`
- Auth: Public

### 4.5 [ADMIN] Create movie
- Method: POST
- URL: `{{base_url}}/movies/admin`
- Auth: Bearer `{{admin_token}}`
- Body (JSON):
```json
{
  "title": "Movie Title",
  "description": "Movie description",
  "duration_minutes": 120,
  "release_date": "2026-06-01",
  "age_limit": 16,
  "poster_url": "https://example.com/poster.jpg",
  "trailer_url": "https://example.com/trailer",
  "status": "COMING_SOON",
  "country": "VN",
  "director_id": 1,
  "genre_ids": [1, 2],
  "actor_ids": [1, 2]
}
```

### 4.6 [ADMIN] Update movie
- Method: PUT
- URL: `{{base_url}}/movies/admin/1`
- Auth: Bearer `{{admin_token}}`
- Body: same as Create movie

### 4.7 [ADMIN] Delete movie
- Method: DELETE
- URL: `{{base_url}}/movies/admin/1`
- Auth: Bearer `{{admin_token}}`

## 5) CINEMA module

### 5.1 List cinemas
- Method: GET
- URL: `{{base_url}}/cinemas`
- Auth: Public

### 5.2 Cinema detail
- Method: GET
- URL: `{{base_url}}/cinemas/1`
- Auth: Public

### 5.3 Cinemas by city
- Method: GET
- URL: `{{base_url}}/cinemas/city/HaNoi`
- Auth: Public

## 6) SHOWTIME module

### 6.1 Showtimes by movie
- Method: GET
- URL: `{{base_url}}/showtimes/by-movie?movieId=1&date=2026-05-28`
- Auth: Public

### 6.2 Showtimes by cinema
- Method: GET
- URL: `{{base_url}}/showtimes/by-cinema?cinemaId=1&date=2026-05-28`
- Auth: Public

### 6.3 [ADMIN] Create showtime
- Method: POST
- URL: `{{base_url}}/showtimes`
- Auth: Bearer `{{admin_token}}`
- Body (JSON):
```json
{
  "movie_id": 1,
  "room_id": 1,
  "start_time": "2026-05-28T14:00:00",
  "base_price": 90000
}
```

## 7) SEAT module

### 7.1 Seats by showtime
- Method: GET
- URL: `{{base_url}}/seats/showtime/1`
- Auth: Public

## 8) BOOKING module

### 8.1 Create booking
- Method: POST
- URL: `{{base_url}}/bookings`
- Auth: Bearer `{{access_token}}`
- Body (JSON):
```json
{
  "user_id": {{user_id}},
  "showtime_id": 1,
  "seat_ids": [1, 2]
}
```

### 8.2 Confirm booking
- Method: PUT
- URL: `{{base_url}}/bookings/1/confirm`
- Auth: Bearer `{{access_token}}`

### 8.3 Cancel booking
- Method: PUT
- URL: `{{base_url}}/bookings/1/cancel?userId={{user_id}}`
- Auth: Bearer `{{access_token}}`

## 9) PAYMENT module

### 9.1 Initiate payment
- Method: POST
- URL: `{{base_url}}/payments/initiate?bookingId=1`
- Auth: Bearer `{{access_token}}`

### 9.2 Payment webhook (public)
- Method: POST
- URL: `{{base_url}}/payments/webhook`
- Auth: Public
- Body (JSON):
```json
{
  "transactionCode": "VNP_A1B2C3D4E5",
  "vnp_ResponseCode": "00"
}
```

## 10) REVIEW module

### 10.1 Create review
- Method: POST
- URL: `{{base_url}}/reviews`
- Auth: Bearer `{{access_token}}`
- Body (JSON):
```json
{
  "user_id": {{user_id}},
  "movie_id": 1,
  "rating": 5,
  "comment": "Phim hay",
  "is_spoiler": false
}
```

## 11) COMBO module

### 11.1 List combos
- Method: GET
- URL: `{{base_url}}/combos`
- Auth: Public

### 11.2 Add combo to booking
- Method: POST
- URL: `{{base_url}}/combos/add-to-booking?bookingId=1&concessionId=1&quantity=2`
- Auth: Bearer `{{access_token}}`

## 12) PROMOTION module

### 12.1 Apply promotion
- Method: POST
- URL: `{{base_url}}/promotions/apply?bookingId=1&code=SUMMER2026`
- Auth: Bearer `{{access_token}}`

## 13) STAFF module

### 13.1 Check-in ticket (QR)
- Method: POST
- URL: `{{base_url}}/staff/checkin?qrCode=QR_TOKEN&staffId=1`
- Auth: Bearer `{{staff_token}}`

## 14) ADMIN analytics module

### 14.1 Revenue analytics
- Method: GET
- URL: `{{base_url}}/admin/analytics/revenue?from=2026-01-01&to=2026-05-28`
- Auth: Bearer `{{admin_token}}`

### 14.2 Tickets analytics
- Method: GET
- URL: `{{base_url}}/admin/analytics/tickets?period=WEEKLY`
- Auth: Bearer `{{admin_token}}`

### 14.3 Top movies
- Method: GET
- URL: `{{base_url}}/admin/analytics/top-movies?limit=10`
- Auth: Bearer `{{admin_token}}`

### 14.4 Users analytics
- Method: GET
- URL: `{{base_url}}/admin/analytics/users`
- Auth: Bearer `{{admin_token}}`

## 15) System endpoints (optional)

### 15.1 Health check
- Method: GET
- URL: `{{base_url}}/actuator/health`
- Auth: Public

### 15.2 Swagger UI
- Method: GET
- URL: `{{base_url}}/swagger-ui.html`
- Auth: Public

## 16) NEW UPDATES (SPRINTS 6 - 9)

This section details all the new endpoints added to the system during Sprints 6 to 9 (News, Price Configuration, and Geolocation Mapping), keeping the original 15 sections above intact.

### 16.1 Geolocation: Find nearby cinemas
- Method: GET
- URL: `{{base_url}}/cinemas/nearby?lat=10.7952&lng=106.7218&radius=10.0`
- Auth: Public
- Description: Retrieves cinemas within a specified radius (in km) sorted by distance.

### 16.2 News: List all news posts
- Method: GET
- URL: `{{base_url}}/movies/news`
- Auth: Public

### 16.3 News: Get news posts by category
- Method: GET
- URL: `{{base_url}}/movies/news/category/NEWS`
- Auth: Public
- Path Variables: `category` (enum: `NEWS`, `REVIEW`, `PROMOTION`)

### 16.4 News: Get news post detail by ID
- Method: GET
- URL: `{{base_url}}/movies/news/1`
- Auth: Public

### 16.5 News [ADMIN]: List all news posts
- Method: GET
- URL: `{{base_url}}/admin/news`
- Auth: Bearer `{{admin_token}}`

### 16.6 News [ADMIN]: Get news post detail by ID
- Method: GET
- URL: `{{base_url}}/admin/news/1`
- Auth: Bearer `{{admin_token}}`

### 16.7 News [ADMIN]: Create news post
- Method: POST
- URL: `{{base_url}}/admin/news`
- Auth: Bearer `{{admin_token}}`
- Body (JSON):
```json
{
  "title": "Tin Tức Điện Ảnh Mới",
  "content": "Nội dung bài viết tin tức...",
  "category": "NEWS",
  "isActive": true,
  "imageUrl": "https://example.com/image.jpg"
}
```

### 16.8 News [ADMIN]: Update news post
- Method: PUT
- URL: `{{base_url}}/admin/news/1`
- Auth: Bearer `{{admin_token}}`
- Body (JSON): same as Create news post

### 16.9 News [ADMIN]: Delete news post
- Method: DELETE
- URL: `{{base_url}}/admin/news/1`
- Auth: Bearer `{{admin_token}}`

### 16.10 Price Config [ADMIN]: List all seat types
- Method: GET
- URL: `{{base_url}}/admin/seat-types`
- Auth: Bearer `{{admin_token}}`

### 16.11 Price Config [ADMIN]: List all price configs
- Method: GET
- URL: `{{base_url}}/admin/price-tickets`
- Auth: Bearer `{{admin_token}}`

### 16.12 Price Config [ADMIN]: Get price config detail by ID
- Method: GET
- URL: `{{base_url}}/admin/price-tickets/1`
- Auth: Bearer `{{admin_token}}`

### 16.13 Price Config [ADMIN]: Create price config
- Method: POST
- URL: `{{base_url}}/admin/price-tickets`
- Auth: Bearer `{{admin_token}}`
- Body (JSON):
```json
{
  "dayType": "WEEKDAY",
  "timeSlot": "MORNING",
  "seatType": "STANDARD",
  "hallType": "STANDARD_2D",
  "surcharge": 10000.0
}
```

### 16.14 Price Config [ADMIN]: Update price config
- Method: PUT
- URL: `{{base_url}}/admin/price-tickets/1`
- Auth: Bearer `{{admin_token}}`
- Body (JSON): same as Create price config

### 16.15 Price Config [ADMIN]: Delete price config
- Method: DELETE
- URL: `{{base_url}}/admin/price-tickets/1`
- Auth: Bearer `{{admin_token}}`

## 17) Notes

- This template follows the API list in `movie-api-docs.txt`.
- If your JSON naming strategy is snake_case, keep request fields in snake_case as shown.
- For endpoints marked as ADMIN/STAFF, make sure you login with appropriate role and set `admin_token` or `staff_token`.

