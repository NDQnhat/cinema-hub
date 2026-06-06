# Admin API Endpoints

- **Base path:** `/admin`
- **Auth:** tất cả API trong nhóm này đều yêu cầu role `ADMIN` (`@PreAuthorize("hasRole('ADMIN')")`).
- **Response wrapper chung:** mọi API trả về `ApiResponse<T>`.

## 1) Response format chung

### `ApiResponse<T>`
```json
{
  "success": true,
  "message": "Success",
  "data": {},
  "timestamp": "2026-06-06T12:00:00"
}
```

### `PagedResponse<T>`
```json
{
  "content": [],
  "pageNo": 0,
  "pageSize": 10,
  "totalElements": 0,
  "totalPages": 0,
  "last": true
}
```

## 2) `BaseAdminController`

- Base mapping: `/admin`
- Không khai báo endpoint riêng, chỉ dùng để gom cấu hình chung cho toàn bộ admin API.

## 3) `AdminDashboardController`

- Chưa có endpoint được triển khai trong file này.

## 4) `AdminMovieController`

### `GET /admin/movies`
- Query params:
```json
{
  "status": "NOW_SHOWING",
  "page": 0,
  "size": 10
}
```
- Response:
```json
{
  "success": true,
  "message": "Success",
  "data": {
	"content": [
	  {
		"id": 1,
		"title": "Movie title",
		"description": "Description",
		"durationMinutes": 120,
		"releaseDate": "2026-06-06",
		"ageLimit": 13,
		"posterUrl": "https://example.com/poster.jpg",
		"trailerUrl": "https://example.com/trailer.mp4",
		"status": "NOW_SHOWING",
		"country": "VN",
		"directorName": "Director name",
		"genreNames": ["Action", "Drama"],
		"actorNames": ["Actor 1", "Actor 2"]
	  }
	],
	"pageNo": 0,
	"pageSize": 10,
	"totalElements": 1,
	"totalPages": 1,
	"last": true
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `GET /admin/movies/{id}`
- Path params: `id`
- Response:
```json
{
  "success": true,
  "message": "Success",
  "data": {
	"id": 1,
	"title": "Movie title",
	"description": "Description",
	"durationMinutes": 120,
	"releaseDate": "2026-06-06",
	"ageLimit": 13,
	"posterUrl": "https://example.com/poster.jpg",
	"trailerUrl": "https://example.com/trailer.mp4",
	"status": "NOW_SHOWING",
	"country": "VN",
	"directorName": "Director name",
	"genreNames": ["Action"],
	"actorNames": ["Actor 1"]
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `GET /admin/movies/now-playing`
- Query params:
```json
{
  "page": 0,
  "size": 10
}
```
- Response:
```json
{
  "success": true,
  "message": "Success",
  "data": {
    "content": [
      {
        "id": 2,
        "title": "Now playing movie",
        "description": "Description",
        "durationMinutes": 115,
        "releaseDate": "2026-05-20",
        "ageLimit": 13,
        "posterUrl": "https://example.com/poster-now.jpg",
        "trailerUrl": "https://example.com/trailer-now.mp4",
        "status": "NOW_SHOWING",
        "country": "US",
        "directorName": "Director A",
        "genreNames": ["Action"],
        "actorNames": ["Actor A", "Actor B"]
      }
    ],
    "pageNo": 0,
    "pageSize": 10,
    "totalElements": 1,
    "totalPages": 1,
    "last": true
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `GET /admin/movies/upcoming`
- Query params:
```json
{
  "page": 0,
  "size": 10
}
```
- Response:
```json
{
  "success": true,
  "message": "Success",
  "data": {
    "content": [
      {
        "id": 3,
        "title": "Upcoming movie",
        "description": "Description",
        "durationMinutes": 130,
        "releaseDate": "2026-07-01",
        "ageLimit": 16,
        "posterUrl": "https://example.com/poster-upcoming.jpg",
        "trailerUrl": "https://example.com/trailer-upcoming.mp4",
        "status": "COMING_SOON",
        "country": "KR",
        "directorName": "Director B",
        "genreNames": ["Drama", "Romance"],
        "actorNames": ["Actor C", "Actor D"]
      }
    ],
    "pageNo": 0,
    "pageSize": 10,
    "totalElements": 1,
    "totalPages": 1,
    "last": true
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `GET /admin/movies/search`
- Query params:
```json
{
  "keyword": "avengers",
  "genreId": 1,
  "country": "US",
  "year": 2026,
  "page": 0,
  "size": 10
}
```
- Response:
```json
{
  "success": true,
  "message": "Success",
  "data": {
    "content": [
      {
        "id": 4,
        "title": "Avengers style movie",
        "description": "Description",
        "durationMinutes": 142,
        "releaseDate": "2026-06-15",
        "ageLimit": 13,
        "posterUrl": "https://example.com/poster-search.jpg",
        "trailerUrl": "https://example.com/trailer-search.mp4",
        "status": "NOW_SHOWING",
        "country": "US",
        "directorName": "Director C",
        "genreNames": ["Action", "Adventure"],
        "actorNames": ["Actor E", "Actor F"]
      }
    ],
    "pageNo": 0,
    "pageSize": 10,
    "totalElements": 1,
    "totalPages": 1,
    "last": true
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `POST /admin/movies`
- Body:
```json
{
  "title": "Movie title",
  "description": "Description",
  "durationMinutes": 120,
  "releaseDate": "2026-06-06",
  "ageLimit": 13,
  "posterUrl": "https://example.com/poster.jpg",
  "trailerUrl": "https://example.com/trailer.mp4",
  "status": "COMING_SOON",
  "country": "VN",
  "directorId": 1,
  "genreIds": [1, 2],
  "actorIds": [10, 11]
}
```
- Response:
```json
{
  "success": true,
  "message": "Created successfully",
  "data": {
	"id": 1,
	"title": "Movie title",
	"description": "Description",
	"durationMinutes": 120,
	"releaseDate": "2026-06-06",
	"ageLimit": 13,
	"posterUrl": "https://example.com/poster.jpg",
	"trailerUrl": "https://example.com/trailer.mp4",
	"status": "COMING_SOON",
	"country": "VN",
	"directorName": "Director name",
	"genreNames": ["Action", "Drama"],
	"actorNames": ["Actor 1", "Actor 2"]
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `PUT /admin/movies/{id}`
- Path params: `id`
- Body:
```json
{
  "title": "Updated movie title",
  "description": "Updated description",
  "durationMinutes": 125,
  "releaseDate": "2026-06-10",
  "ageLimit": 16,
  "posterUrl": "https://example.com/poster-updated.jpg",
  "trailerUrl": "https://example.com/trailer-updated.mp4",
  "status": "NOW_SHOWING",
  "country": "VN",
  "directorId": 2,
  "genreIds": [2, 3],
  "actorIds": [12, 13]
}
```
- Response:
```json
{
  "success": true,
  "message": "Updated successfully",
  "data": {
    "id": 1,
    "title": "Updated movie title",
    "description": "Updated description",
    "durationMinutes": 125,
    "releaseDate": "2026-06-10",
    "ageLimit": 16,
    "posterUrl": "https://example.com/poster-updated.jpg",
    "trailerUrl": "https://example.com/trailer-updated.mp4",
    "status": "NOW_SHOWING",
    "country": "VN",
    "directorName": "Director Updated",
    "genreNames": ["Drama", "Thriller"],
    "actorNames": ["Actor X", "Actor Y"]
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `DELETE /admin/movies/{id}`
- Path params: `id`
- Response:
```json
{
  "success": true,
  "message": "Deleted successfully",
  "data": null,
  "timestamp": "2026-06-06T12:00:00"
}
```

## 5) `AdminGenreController`

### `GET /admin/genres`
- Response:
```json
{
  "success": true,
  "message": "Success",
  "data": [
	{
	  "id": 1,
	  "name": "Action",
	  "slug": "action"
	}
  ],
  "timestamp": "2026-06-06T12:00:00"
}
```

### `GET /admin/genres/{id}`
- Path params: `id`
- Response:
```json
{
  "success": true,
  "message": "Success",
  "data": {
	"id": 1,
	"name": "Action",
	"slug": "action"
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `POST /admin/genres`
- Body:
```json
{
  "name": "Action",
  "slug": "action"
}
```
- Response:
```json
{
  "success": true,
  "message": "Created successfully",
  "data": {
	"id": 1,
	"name": "Action",
	"slug": "action"
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `PUT /admin/genres/{id}`
- Path params: `id`
- Body:
```json
{
  "name": "Drama",
  "slug": "drama"
}
```
- Response:
```json
{
  "success": true,
  "message": "Updated successfully",
  "data": {
    "id": 1,
    "name": "Drama",
    "slug": "drama"
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `DELETE /admin/genres/{id}`
- Path params: `id`
- Response:
```json
{
  "success": true,
  "message": "Deleted successfully",
  "data": null,
  "timestamp": "2026-06-06T12:00:00"
}
```

## 6) `AdminCinemaController`

### `GET /admin/cinemas`
- Response:
```json
{
  "success": true,
  "message": "Success",
  "data": [
	{
	  "id": 1,
	  "name": "Cinema 1",
	  "address": "123 Street",
	  "city": "Hanoi",
	  "phone": "0123456789",
	  "parkingInfo": "Basement parking",
	  "latitude": 21.0278,
	  "longitude": 105.8342,
	  "isActive": true,
	  "roomCount": 5
	}
  ],
  "timestamp": "2026-06-06T12:00:00"
}
```

### `GET /admin/cinemas/{id}`
- Path params: `id`
- Response:
```json
{
  "success": true,
  "message": "Success",
  "data": {
	"id": 1,
	"name": "Cinema 1",
	"address": "123 Street",
	"city": "Hanoi",
	"phone": "0123456789",
	"parkingInfo": "Basement parking",
	"latitude": 21.0278,
	"longitude": 105.8342,
	"isActive": true,
	"roomCount": 5
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `GET /admin/cinemas/city/{city}`
- Path params: `city`
- Response:
```json
{
  "success": true,
  "message": "Success",
  "data": [
    {
      "id": 1,
      "name": "Cinema 1",
      "address": "123 Street",
      "city": "Hanoi",
      "phone": "0123456789",
      "parkingInfo": "Basement parking",
      "latitude": 21.0278,
      "longitude": 105.8342,
      "isActive": true,
      "roomCount": 5
    },
    {
      "id": 2,
      "name": "Cinema 2",
      "address": "456 Avenue",
      "city": "Hanoi",
      "phone": "0987654321",
      "parkingInfo": "Outdoor parking",
      "latitude": 21.03,
      "longitude": 105.84,
      "isActive": true,
      "roomCount": 3
    }
  ],
  "timestamp": "2026-06-06T12:00:00"
}
```

### `POST /admin/cinemas`
- Body:
```json
{
  "name": "Cinema 1",
  "address": "123 Street",
  "city": "Hanoi",
  "phone": "0123456789",
  "parkingInfo": "Basement parking",
  "latitude": 21.0278,
  "longitude": 105.8342,
  "isActive": true
}
```
- Response:
```json
{
  "success": true,
  "message": "Created successfully",
  "data": {
    "id": 1,
    "name": "Cinema 1",
    "address": "123 Street",
    "city": "Hanoi",
    "phone": "0123456789",
    "parkingInfo": "Basement parking",
    "latitude": 21.0278,
    "longitude": 105.8342,
    "isActive": true,
    "roomCount": 0
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `PUT /admin/cinemas/{id}`
- Path params: `id`
- Body:
```json
{
  "name": "Cinema 1 Updated",
  "address": "789 New Street",
  "city": "Hanoi",
  "phone": "0111222333",
  "parkingInfo": "Basement parking",
  "latitude": 21.028,
  "longitude": 105.835,
  "isActive": false
}
```
- Response:
```json
{
  "success": true,
  "message": "Updated successfully",
  "data": {
    "id": 1,
    "name": "Cinema 1 Updated",
    "address": "789 New Street",
    "city": "Hanoi",
    "phone": "0111222333",
    "parkingInfo": "Basement parking",
    "latitude": 21.028,
    "longitude": 105.835,
    "isActive": false,
    "roomCount": 5
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `DELETE /admin/cinemas/{id}`
- Path params: `id`
- Response:
```json
{
  "success": true,
  "message": "Deleted successfully",
  "data": null,
  "timestamp": "2026-06-06T12:00:00"
}
```

## 7) `AdminTheaterController`

> Controller này đang dùng chung `CinemaService` và cùng kiểu dữ liệu với phần rạp chiếu phim.

### `GET /admin/theaters`
- Response:
```json
{
  "success": true,
  "message": "Success",
  "data": [
    {
      "id": 1,
      "name": "Theater 1",
      "address": "123 Street",
      "city": "Hanoi",
      "phone": "0123456789",
      "parkingInfo": "Basement parking",
      "latitude": 21.0278,
      "longitude": 105.8342,
      "isActive": true,
      "roomCount": 5
    }
  ],
  "timestamp": "2026-06-06T12:00:00"
}
```

### `GET /admin/theaters/{id}`
- Path params: `id`
- Response:
```json
{
  "success": true,
  "message": "Success",
  "data": {
    "id": 1,
    "name": "Theater 1",
    "address": "123 Street",
    "city": "Hanoi",
    "phone": "0123456789",
    "parkingInfo": "Basement parking",
    "latitude": 21.0278,
    "longitude": 105.8342,
    "isActive": true,
    "roomCount": 5
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `POST /admin/theaters`
- Body:
```json
{
  "name": "Theater 1",
  "address": "123 Street",
  "city": "Hanoi",
  "phone": "0123456789",
  "parkingInfo": "Basement parking",
  "latitude": 21.0278,
  "longitude": 105.8342,
  "isActive": true
}
```
- Response:
```json
{
  "success": true,
  "message": "Created successfully",
  "data": {
    "id": 1,
    "name": "Theater 1",
    "address": "123 Street",
    "city": "Hanoi",
    "phone": "0123456789",
    "parkingInfo": "Basement parking",
    "latitude": 21.0278,
    "longitude": 105.8342,
    "isActive": true,
    "roomCount": 0
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `PUT /admin/theaters/{id}`
- Path params: `id`
- Body:
```json
{
  "name": "Theater 1 Updated",
  "address": "789 New Street",
  "city": "Hanoi",
  "phone": "0111222333",
  "parkingInfo": "Basement parking",
  "latitude": 21.028,
  "longitude": 105.835,
  "isActive": false
}
```
- Response:
```json
{
  "success": true,
  "message": "Updated successfully",
  "data": {
    "id": 1,
    "name": "Theater 1 Updated",
    "address": "789 New Street",
    "city": "Hanoi",
    "phone": "0111222333",
    "parkingInfo": "Basement parking",
    "latitude": 21.028,
    "longitude": 105.835,
    "isActive": false,
    "roomCount": 5
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `DELETE /admin/theaters/{id}`
- Path params: `id`
- Response:
```json
{
  "success": true,
  "message": "Deleted successfully",
  "data": null,
  "timestamp": "2026-06-06T12:00:00"
}
```

## 8) `AdminScreenController`

### `GET /admin/screens`
- Response:
```json
{
  "success": true,
  "message": "Success",
  "data": [
    {
      "id": 1,
      "cinemaId": 1,
      "name": "Room 1",
      "roomType": "2D",
      "capacity": 100,
      "isActive": true
    }
  ],
  "timestamp": "2026-06-06T12:00:00"
}
```

### `GET /admin/screens/{id}`
- Path params: `id`
- Response:
```json
{
  "success": true,
  "message": "Success",
  "data": {
    "id": 1,
    "cinemaId": 1,
    "name": "Room 1",
    "roomType": "2D",
    "capacity": 100,
    "isActive": true
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `POST /admin/screens`
- Body:
```json
{
  "cinemaId": 1,
  "name": "Room 1",
  "roomType": "2D",
  "capacity": 100,
  "isActive": true
}
```
- Response:
```json
{
  "success": true,
  "message": "Created successfully",
  "data": {
    "id": 1,
    "cinemaId": 1,
    "name": "Room 1",
    "roomType": "2D",
    "capacity": 100,
    "isActive": true
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `PUT /admin/screens/{id}`
- Path params: `id`
- Body:
```json
{
  "cinemaId": 1,
  "name": "Room 1 Updated",
  "roomType": "3D",
  "capacity": 120,
  "isActive": false
}
```
- Response:
```json
{
  "success": true,
  "message": "Updated successfully",
  "data": {
    "id": 1,
    "cinemaId": 1,
    "name": "Room 1 Updated",
    "roomType": "3D",
    "capacity": 120,
    "isActive": false
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `DELETE /admin/screens/{id}`
- Path params: `id`
- Response:
```json
{
  "success": true,
  "message": "Deleted successfully",
  "data": null,
  "timestamp": "2026-06-06T12:00:00"
}
```

## 9) `AdminScreenSeatController`

### `GET /admin/screen-seats`
- Response:
```json
{
  "success": true,
  "message": "Success",
  "data": [
    {
      "id": 1,
      "roomId": 1,
      "row": "A",
      "seatNumber": 1,
      "seatType": "VIP",
      "isActive": true
    }
  ],
  "timestamp": "2026-06-06T12:00:00"
}
```

### `GET /admin/screen-seats/{id}`
- Path params: `id`
- Response:
```json
{
  "success": true,
  "message": "Success",
  "data": {
    "id": 1,
    "roomId": 1,
    "row": "A",
    "seatNumber": 1,
    "seatType": "VIP",
    "isActive": true
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `GET /admin/screen-seats/room/{roomId}`
- Path params: `roomId`
- Response:
```json
{
  "success": true,
  "message": "Success",
  "data": [
    {
      "id": 1,
      "roomId": 1,
      "row": "A",
      "seatNumber": 1,
      "seatType": "VIP",
      "isActive": true
    },
    {
      "id": 2,
      "roomId": 1,
      "row": "A",
      "seatNumber": 2,
      "seatType": "VIP",
      "isActive": true
    }
  ],
  "timestamp": "2026-06-06T12:00:00"
}
```

### `POST /admin/screen-seats`
- Body:
```json
{
  "roomId": 1,
  "row": "A",
  "seatNumber": 1,
  "seatType": "VIP",
  "isActive": true
}
```
- Response:
```json
{
  "success": true,
  "message": "Created successfully",
  "data": {
    "id": 1,
    "roomId": 1,
    "row": "A",
    "seatNumber": 1,
    "seatType": "VIP",
    "isActive": true
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `PUT /admin/screen-seats/{id}`
- Path params: `id`
- Body:
```json
{
  "roomId": 1,
  "row": "B",
  "seatNumber": 10,
  "seatType": "NORMAL",
  "isActive": false
}
```
- Response:
```json
{
  "success": true,
  "message": "Updated successfully",
  "data": {
    "id": 1,
    "roomId": 1,
    "row": "B",
    "seatNumber": 10,
    "seatType": "NORMAL",
    "isActive": false
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `DELETE /admin/screen-seats/{id}`
- Path params: `id`
- Response:
```json
{
  "success": true,
  "message": "Deleted successfully",
  "data": null,
  "timestamp": "2026-06-06T12:00:00"
}
```

## 10) `AdminBookingController`

### `GET /admin/bookings`
- Response:
```json
{
  "success": true,
  "message": "Success",
  "data": [
    {
      "id": 1,
      "bookingCode": "BK0001",
      "userId": 1,
      "showtimeId": 10,
      "subtotalTicket": 200000,
      "subtotalFood": 0,
      "discountAmount": 0,
      "finalAmount": 200000,
      "status": "PENDING",
      "expiresAt": "2026-06-06T12:30:00",
      "createdAt": "2026-06-06T12:00:00"
    }
  ],
  "timestamp": "2026-06-06T12:00:00"
}
```

### `GET /admin/bookings/{id}`
- Path params: `id`
- Response:
```json
{
  "success": true,
  "message": "Success",
  "data": {
    "id": 1,
    "bookingCode": "BK0001",
    "userId": 1,
    "showtimeId": 10,
    "subtotalTicket": 200000,
    "subtotalFood": 0,
    "discountAmount": 0,
    "finalAmount": 200000,
    "status": "PENDING",
    "expiresAt": "2026-06-06T12:30:00",
    "createdAt": "2026-06-06T12:00:00"
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `GET /admin/bookings/user/{userId}`
- Path params: `userId`
- Response:
```json
{
  "success": true,
  "message": "Success",
  "data": [
    {
      "id": 1,
      "bookingCode": "BK0001",
      "userId": 1,
      "showtimeId": 10,
      "subtotalTicket": 200000,
      "subtotalFood": 0,
      "discountAmount": 0,
      "finalAmount": 200000,
      "status": "PAID",
      "expiresAt": "2026-06-06T12:30:00",
      "createdAt": "2026-06-06T12:00:00"
    },
    {
      "id": 2,
      "bookingCode": "BK0002",
      "userId": 1,
      "showtimeId": 11,
      "subtotalTicket": 150000,
      "subtotalFood": 50000,
      "discountAmount": 10000,
      "finalAmount": 190000,
      "status": "COMPLETED",
      "expiresAt": "2026-06-06T13:00:00",
      "createdAt": "2026-06-05T10:00:00"
    }
  ],
  "timestamp": "2026-06-06T12:00:00"
}
```

### `POST /admin/bookings`
- Body:
```json
{
  "userId": 1,
  "showtimeId": 10,
  "seatIds": [1001, 1002]
}
```
- Response:
```json
{
  "success": true,
  "message": "Created successfully",
  "data": {
	"id": 1,
	"bookingCode": "BK0001",
	"userId": 1,
	"showtimeId": 10,
	"subtotalTicket": 200000,
	"subtotalFood": 0,
	"discountAmount": 0,
	"finalAmount": 200000,
	"status": "PENDING",
	"expiresAt": "2026-06-06T12:30:00",
	"createdAt": "2026-06-06T12:00:00"
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `PUT /admin/bookings/{id}`
- Path params: `id`
- Body:
```json
{
  "status": "PAID"
}
```
- Response:
```json
{
  "success": true,
  "message": "Updated successfully",
  "data": null,
  "timestamp": "2026-06-06T12:00:00"
}
```

### `DELETE /admin/bookings/{id}`
- Path params: `id`
- Response:
```json
{
  "success": true,
  "message": "Deleted successfully",
  "data": null,
  "timestamp": "2026-06-06T12:00:00"
}
```

## 11) `AdminPaymentController`

### `GET /admin/payments`
- Response:
```json
{
  "success": true,
  "message": "Success",
  "data": [
    {
      "id": 1,
      "bookingId": 1,
      "provider": "VNPAY",
      "transactionCode": "TXN123",
      "amount": 200000,
      "status": "SUCCESS",
      "paidAt": "2026-06-06T12:05:00",
      "rawResponse": "{\"code\":\"00\"}",
      "createdAt": "2026-06-06T12:05:01"
    }
  ],
  "timestamp": "2026-06-06T12:00:00"
}
```

### `GET /admin/payments/{id}`
- Path params: `id`
- Response:
```json
{
  "success": true,
  "message": "Success",
  "data": {
    "id": 1,
    "bookingId": 1,
    "provider": "VNPAY",
    "transactionCode": "TXN123",
    "amount": 200000,
    "status": "SUCCESS",
    "paidAt": "2026-06-06T12:05:00",
    "rawResponse": "{\"code\":\"00\"}",
    "createdAt": "2026-06-06T12:05:01"
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `GET /admin/payments/booking/{bookingId}`
- Path params: `bookingId`
- Response:
```json
{
  "success": true,
  "message": "Success",
  "data": [
    {
      "id": 1,
      "bookingId": 1,
      "provider": "VNPAY",
      "transactionCode": "TXN123",
      "amount": 200000,
      "status": "SUCCESS",
      "paidAt": "2026-06-06T12:05:00",
      "rawResponse": "{\"code\":\"00\"}",
      "createdAt": "2026-06-06T12:05:01"
    },
    {
      "id": 2,
      "bookingId": 1,
      "provider": "MOMO",
      "transactionCode": "TXN124",
      "amount": 200000,
      "status": "PENDING",
      "paidAt": null,
      "rawResponse": "{}",
      "createdAt": "2026-06-06T12:06:01"
    }
  ],
  "timestamp": "2026-06-06T12:00:00"
}
```

### `POST /admin/payments`
- Body:
```json
{
  "bookingId": 1,
  "provider": "VNPAY",
  "transactionCode": "TXN123",
  "amount": 200000,
  "status": "SUCCESS",
  "paidAt": "2026-06-06T12:05:00",
  "rawResponse": "{\"code\":\"00\"}"
}
```
- Response: `PaymentResponse`

### `PUT /admin/payments/{id}`
- Path params: `id`
- Body: giống `POST /admin/payments`
- Response: `PaymentResponse`

### `DELETE /admin/payments/{id}`
- Path params: `id`
- Response:
```json
{
  "success": true,
  "message": "Deleted successfully",
  "data": null,
  "timestamp": "2026-06-06T12:00:00"
}
```

## 12) `AdminUserController`

### `GET /admin/users`
- Response:
```json
{
  "success": true,
  "message": "Success",
  "data": [
    {
      "id": 1,
      "email": "user@example.com",
      "phone": "0123456789",
      "fullName": "Nguyen Van A",
      "avatarUrl": "https://example.com/avatar.jpg",
      "dateOfBirth": "2000-01-01",
      "gender": "MALE",
      "roleId": 2,
      "isActive": true,
      "emailVerifiedAt": "2026-06-06T10:00:00",
      "lastLoginAt": "2026-06-06T11:00:00",
      "createdAt": "2026-06-06T09:00:00",
      "updatedAt": "2026-06-06T11:00:00"
    }
  ],
  "timestamp": "2026-06-06T12:00:00"
}
```

### `GET /admin/users/{id}`
- Path params: `id`
- Response:
```json
{
  "success": true,
  "message": "Success",
  "data": {
    "id": 1,
    "email": "user@example.com",
    "phone": "0123456789",
    "fullName": "Nguyen Van A",
    "avatarUrl": "https://example.com/avatar.jpg",
    "dateOfBirth": "2000-01-01",
    "gender": "MALE",
    "roleId": 2,
    "isActive": true,
    "emailVerifiedAt": "2026-06-06T10:00:00",
    "lastLoginAt": "2026-06-06T11:00:00",
    "createdAt": "2026-06-06T09:00:00",
    "updatedAt": "2026-06-06T11:00:00"
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `POST /admin/users`
- Body:
```json
{
  "email": "user@example.com",
  "phone": "0123456789",
  "password": "12345678",
  "fullName": "Nguyen Van A",
  "avatarUrl": "https://example.com/avatar.jpg",
  "dateOfBirth": "2000-01-01",
  "gender": "MALE",
  "roleId": 2,
  "isActive": true
}
```
- Response:
```json
{
  "success": true,
  "message": "Created successfully",
  "data": {
    "id": 1,
    "email": "user@example.com",
    "phone": "0123456789",
    "fullName": "Nguyen Van A",
    "avatarUrl": "https://example.com/avatar.jpg",
    "dateOfBirth": "2000-01-01",
    "gender": "MALE",
    "roleId": 2,
    "isActive": true,
    "emailVerifiedAt": null,
    "lastLoginAt": null,
    "createdAt": "2026-06-06T12:00:00",
    "updatedAt": "2026-06-06T12:00:00"
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `PUT /admin/users/{id}`
- Path params: `id`
- Body:
```json
{
  "email": "user.updated@example.com",
  "phone": "0987654321",
  "password": "newpassword",
  "fullName": "Nguyen Van A Updated",
  "avatarUrl": "https://example.com/avatar-updated.jpg",
  "dateOfBirth": "2000-01-01",
  "gender": "MALE",
  "roleId": 2,
  "isActive": false
}
```
- Response:
```json
{
  "success": true,
  "message": "Updated successfully",
  "data": {
    "id": 1,
    "email": "user.updated@example.com",
    "phone": "0987654321",
    "fullName": "Nguyen Van A Updated",
    "avatarUrl": "https://example.com/avatar-updated.jpg",
    "dateOfBirth": "2000-01-01",
    "gender": "MALE",
    "roleId": 2,
    "isActive": false,
    "emailVerifiedAt": "2026-06-06T10:00:00",
    "lastLoginAt": "2026-06-06T11:00:00",
    "createdAt": "2026-06-06T09:00:00",
    "updatedAt": "2026-06-06T12:00:00"
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `DELETE /admin/users/{id}`
- Path params: `id`
- Response:
```json
{
  "success": true,
  "message": "Deleted successfully",
  "data": null,
  "timestamp": "2026-06-06T12:00:00"
}
```

### `PUT /admin/users/{id}/ban`
- Path params: `id`
- Body: Không có
- Response:
```json
{
  "success": true,
  "message": "User banned",
  "data": {
	"id": 1,
	"email": "user@example.com",
	"phone": "0123456789",
	"fullName": "Nguyen Van A",
	"avatarUrl": "https://example.com/avatar.jpg",
	"dateOfBirth": "2000-01-01",
	"gender": "MALE",
	"roleId": 2,
	"isActive": false,
	"emailVerifiedAt": null,
	"lastLoginAt": null,
	"createdAt": "2026-06-06T12:00:00",
	"updatedAt": "2026-06-06T12:00:00"
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `PUT /admin/users/{id}/unban`
- Path params: `id`
- Body: Không có
- Response:
```json
{
  "success": true,
  "message": "User unbanned",
  "data": {
    "id": 1,
    "email": "user@example.com",
    "phone": "0123456789",
    "fullName": "Nguyen Van A",
    "avatarUrl": "https://example.com/avatar.jpg",
    "dateOfBirth": "2000-01-01",
    "gender": "MALE",
    "roleId": 2,
    "isActive": true,
    "emailVerifiedAt": null,
    "lastLoginAt": null,
    "createdAt": "2026-06-06T09:00:00",
    "updatedAt": "2026-06-06T12:00:00"
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

## 13) `AdminShowtimeController`

### `GET /admin/showtimes`
- Response:
```json
{
  "success": true,
  "message": "Success",
  "data": [
    {
      "id": 1,
      "movieId": 1,
      "roomId": 1,
      "startTime": "2026-06-06T19:00:00",
      "endTime": "2026-06-06T21:00:00",
      "basePrice": 75000,
      "status": "SCHEDULED",
      "createdAt": "2026-06-06T12:00:00"
    }
  ],
  "timestamp": "2026-06-06T12:00:00"
}
```

### `GET /admin/showtimes/{id}`
- Path params: `id`
- Response:
```json
{
  "success": true,
  "message": "Success",
  "data": {
    "id": 1,
    "movieId": 1,
    "roomId": 1,
    "startTime": "2026-06-06T19:00:00",
    "endTime": "2026-06-06T21:00:00",
    "basePrice": 75000,
    "status": "SCHEDULED",
    "createdAt": "2026-06-06T12:00:00"
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `POST /admin/showtimes`
- Body:
```json
{
  "movieId": 1,
  "roomId": 1,
  "startTime": "2026-06-06T19:00:00",
  "basePrice": 75000
}
```
- Response:
```json
{
  "success": true,
  "message": "Tạo suất chiếu thành công",
  "data": {
	"id": 1,
	"movieId": 1,
	"roomId": 1,
	"startTime": "2026-06-06T19:00:00",
	"endTime": "2026-06-06T21:00:00",
	"basePrice": 75000,
	"status": "SCHEDULED",
	"createdAt": "2026-06-06T12:00:00"
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `PUT /admin/showtimes/{id}`
- Path params: `id`
- Body:
```json
{
  "movieId": 1,
  "roomId": 1,
  "startTime": "2026-06-06T19:00:00",
  "endTime": "2026-06-06T21:00:00",
  "basePrice": 75000,
  "status": "SCHEDULED"
}
```
- Response:
```json
{
  "success": true,
  "message": "Cập nhật suất chiếu thành công",
  "data": {
	"id": 1,
	"movieId": 1,
	"roomId": 1,
	"startTime": "2026-06-06T19:00:00",
	"endTime": "2026-06-06T21:00:00",
	"basePrice": 75000,
	"status": "SCHEDULED",
	"createdAt": "2026-06-06T12:00:00"
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `DELETE /admin/showtimes/{id}`
- Path params: `id`
- Response:
```json
{
  "success": true,
  "message": "Xóa suất chiếu thành công",
  "data": null,
  "timestamp": "2026-06-06T12:00:00"
}
```

## 14) `AdminFestivalController`

> API này quản lý bài viết category `EVENT`.

### `GET /admin/festivals`
- Response:
```json
{
  "success": true,
  "message": "Success",
  "data": [
    {
      "id": 1,
      "title": "Festival title",
      "slug": "festival-title",
      "thumbnailUrl": "https://example.com/thumb.jpg",
      "summary": "Short summary",
      "content": "Full content",
      "category": "EVENT",
      "authorId": 1,
      "viewCount": 0,
      "isPublished": true,
      "createdAt": "2026-06-06T12:00:00"
    }
  ],
  "timestamp": "2026-06-06T12:00:00"
}
```

### `POST /admin/festivals`
- Body:
```json
{
  "title": "Festival title",
  "slug": "festival-title",
  "thumbnailUrl": "https://example.com/thumb.jpg",
  "summary": "Short summary",
  "content": "Full content",
  "category": "EVENT",
  "authorId": 1,
  "viewCount": 0,
  "isPublished": true
}
```
- Response:
```json
{
  "success": true,
  "message": "Created successfully",
  "data": {
    "id": 1,
    "title": "Festival title",
    "slug": "festival-title",
    "thumbnailUrl": "https://example.com/thumb.jpg",
    "summary": "Short summary",
    "content": "Full content",
    "category": "EVENT",
    "authorId": 1,
    "viewCount": 0,
    "isPublished": true,
    "createdAt": "2026-06-06T12:00:00"
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `PUT /admin/festivals/{id}`
- Path params: `id`
- Body:
```json
{
  "title": "Festival title updated",
  "slug": "festival-title-updated",
  "thumbnailUrl": "https://example.com/thumb-updated.jpg",
  "summary": "Updated summary",
  "content": "Updated content",
  "category": "EVENT",
  "authorId": 1,
  "viewCount": 10,
  "isPublished": false
}
```
- Response:
```json
{
  "success": true,
  "message": "Updated successfully",
  "data": {
    "id": 1,
    "title": "Festival title updated",
    "slug": "festival-title-updated",
    "thumbnailUrl": "https://example.com/thumb-updated.jpg",
    "summary": "Updated summary",
    "content": "Updated content",
    "category": "EVENT",
    "authorId": 1,
    "viewCount": 10,
    "isPublished": false,
    "createdAt": "2026-06-06T12:00:00"
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `DELETE /admin/festivals/{id}`
- Path params: `id`
- Response:
```json
{
  "success": true,
  "message": "Deleted successfully",
  "data": null,
  "timestamp": "2026-06-06T12:00:00"
}
```

## 15) `AdminNewsController`

### `GET /admin/news`
- Response:
```json
{
  "success": true,
  "message": "Success",
  "data": [
    {
      "id": 1,
      "title": "News title",
      "slug": "news-title",
      "thumbnailUrl": "https://example.com/thumb.jpg",
      "summary": "Short summary",
      "content": "Full content",
      "category": "NEWS",
      "authorId": 1,
      "viewCount": 0,
      "isPublished": true,
      "createdAt": "2026-06-06T12:00:00"
    }
  ],
  "timestamp": "2026-06-06T12:00:00"
}
```

### `GET /admin/news/{id}`
- Path params: `id`
- Response:
```json
{
  "success": true,
  "message": "Success",
  "data": {
    "id": 1,
    "title": "News title",
    "slug": "news-title",
    "thumbnailUrl": "https://example.com/thumb.jpg",
    "summary": "Short summary",
    "content": "Full content",
    "category": "NEWS",
    "authorId": 1,
    "viewCount": 0,
    "isPublished": true,
    "createdAt": "2026-06-06T12:00:00"
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `POST /admin/news`
- Body:
```json
{
  "title": "News title",
  "slug": "news-title",
  "thumbnailUrl": "https://example.com/thumb.jpg",
  "summary": "Short summary",
  "content": "Full content",
  "category": "NEWS",
  "authorId": 1,
  "viewCount": 0,
  "isPublished": true
}
```
- Response:
```json
{
  "success": true,
  "message": "Created successfully",
  "data": {
    "id": 1,
    "title": "News title",
    "slug": "news-title",
    "thumbnailUrl": "https://example.com/thumb.jpg",
    "summary": "Short summary",
    "content": "Full content",
    "category": "NEWS",
    "authorId": 1,
    "viewCount": 0,
    "isPublished": true,
    "createdAt": "2026-06-06T12:00:00"
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `PUT /admin/news/{id}`
- Path params: `id`
- Body:
```json
{
  "title": "News title updated",
  "slug": "news-title-updated",
  "thumbnailUrl": "https://example.com/thumb-updated.jpg",
  "summary": "Updated summary",
  "content": "Updated content",
  "category": "NEWS",
  "authorId": 1,
  "viewCount": 5,
  "isPublished": false
}
```
- Response:
```json
{
  "success": true,
  "message": "Updated successfully",
  "data": {
    "id": 1,
    "title": "News title updated",
    "slug": "news-title-updated",
    "thumbnailUrl": "https://example.com/thumb-updated.jpg",
    "summary": "Updated summary",
    "content": "Updated content",
    "category": "NEWS",
    "authorId": 1,
    "viewCount": 5,
    "isPublished": false,
    "createdAt": "2026-06-06T12:00:00"
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `DELETE /admin/news/{id}`
- Path params: `id`
- Response:
```json
{
  "success": true,
  "message": "Deleted successfully",
  "data": null,
  "timestamp": "2026-06-06T12:00:00"
}
```

## 16) `AdminPromotionController`

### `GET /admin/promotions`
- Response:
```json
{
  "success": true,
  "message": "Success",
  "data": [
    {
      "id": 1,
      "code": "SUMMER2026",
      "description": "Summer promotion",
      "discountType": "PERCENT",
      "discountValue": 10,
      "minOrderValue": 100000,
      "maxDiscount": 50000,
      "usageLimit": 1000,
      "usedCount": 0,
      "startTime": "2026-06-01T00:00:00",
      "endTime": "2026-06-30T23:59:59",
      "isActive": true,
      "createdAt": "2026-06-06T12:00:00"
    }
  ],
  "timestamp": "2026-06-06T12:00:00"
}
```

### `GET /admin/promotions/{id}`
- Path params: `id`
- Response:
```json
{
  "success": true,
  "message": "Success",
  "data": {
    "id": 1,
    "code": "SUMMER2026",
    "description": "Summer promotion",
    "discountType": "PERCENT",
    "discountValue": 10,
    "minOrderValue": 100000,
    "maxDiscount": 50000,
    "usageLimit": 1000,
    "usedCount": 0,
    "startTime": "2026-06-01T00:00:00",
    "endTime": "2026-06-30T23:59:59",
    "isActive": true,
    "createdAt": "2026-06-06T12:00:00"
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `POST /admin/promotions`
- Body:
```json
{
  "code": "SUMMER2026",
  "description": "Summer promotion",
  "discountType": "PERCENT",
  "discountValue": 10,
  "minOrderValue": 100000,
  "maxDiscount": 50000,
  "usageLimit": 1000,
  "usedCount": 0,
  "startTime": "2026-06-01T00:00:00",
  "endTime": "2026-06-30T23:59:59",
  "isActive": true
}
```
- Response:
```json
{
  "success": true,
  "message": "Created successfully",
  "data": {
    "id": 1,
    "code": "SUMMER2026",
    "description": "Summer promotion",
    "discountType": "PERCENT",
    "discountValue": 10,
    "minOrderValue": 100000,
    "maxDiscount": 50000,
    "usageLimit": 1000,
    "usedCount": 0,
    "startTime": "2026-06-01T00:00:00",
    "endTime": "2026-06-30T23:59:59",
    "isActive": true,
    "createdAt": "2026-06-06T12:00:00"
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `PUT /admin/promotions/{id}`
- Path params: `id`
- Body:
```json
{
  "code": "SUMMER2026",
  "description": "Summer promotion updated",
  "discountType": "PERCENT",
  "discountValue": 15,
  "minOrderValue": 150000,
  "maxDiscount": 60000,
  "usageLimit": 2000,
  "usedCount": 10,
  "startTime": "2026-06-01T00:00:00",
  "endTime": "2026-07-15T23:59:59",
  "isActive": false
}
```
- Response:
```json
{
  "success": true,
  "message": "Updated successfully",
  "data": {
    "id": 1,
    "code": "SUMMER2026",
    "description": "Summer promotion updated",
    "discountType": "PERCENT",
    "discountValue": 15,
    "minOrderValue": 150000,
    "maxDiscount": 60000,
    "usageLimit": 2000,
    "usedCount": 10,
    "startTime": "2026-06-01T00:00:00",
    "endTime": "2026-07-15T23:59:59",
    "isActive": false,
    "createdAt": "2026-06-06T12:00:00"
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `DELETE /admin/promotions/{id}`
- Path params: `id`
- Response:
```json
{
  "success": true,
  "message": "Deleted successfully",
  "data": null,
  "timestamp": "2026-06-06T12:00:00"
}
```

## 17) `AdminPriceTicketController`

### `GET /admin/price-tickets`
- Response:
```json
{
  "success": true,
  "message": "Success",
  "data": [
    {
      "id": 1,
      "dayType": "WEEKDAY",
      "timeSlot": "EVENING",
      "seatTypeId": 1,
      "hallType": "STANDARD",
      "surchargeAmount": 15000
    }
  ],
  "timestamp": "2026-06-06T12:00:00"
}
```

### `GET /admin/price-tickets/{id}`
- Path params: `id`
- Response:
```json
{
  "success": true,
  "message": "Success",
  "data": {
    "id": 1,
    "dayType": "WEEKDAY",
    "timeSlot": "EVENING",
    "seatTypeId": 1,
    "hallType": "STANDARD",
    "surchargeAmount": 15000
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `POST /admin/price-tickets`
- Body:
```json
{
  "dayType": "WEEKDAY",
  "timeSlot": "EVENING",
  "seatTypeId": 1,
  "hallType": "STANDARD",
  "surchargeAmount": 15000
}
```
- Response:
```json
{
  "success": true,
  "message": "Created successfully",
  "data": {
    "id": 1,
    "dayType": "WEEKDAY",
    "timeSlot": "EVENING",
    "seatTypeId": 1,
    "hallType": "STANDARD",
    "surchargeAmount": 15000
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `PUT /admin/price-tickets/{id}`
- Path params: `id`
- Body:
```json
{
  "dayType": "WEEKEND",
  "timeSlot": "MORNING",
  "seatTypeId": 1,
  "hallType": "VIP",
  "surchargeAmount": 25000
}
```
- Response:
```json
{
  "success": true,
  "message": "Updated successfully",
  "data": {
    "id": 1,
    "dayType": "WEEKEND",
    "timeSlot": "MORNING",
    "seatTypeId": 1,
    "hallType": "VIP",
    "surchargeAmount": 25000
  },
  "timestamp": "2026-06-06T12:00:00"
}
```

### `DELETE /admin/price-tickets/{id}`
- Path params: `id`
- Response:
```json
{
  "success": true,
  "message": "Deleted successfully",
  "data": null,
  "timestamp": "2026-06-06T12:00:00"
}
```

## 18) Ghi chú nhanh

- Tất cả endpoint đều nằm dưới base path `/admin`.
- Các response thành công đều được bọc trong `ApiResponse<T>`.
- Các endpoint trả về danh sách có thể là `List<T>` hoặc `PagedResponse<T>` trong trường `data`.
- Các endpoint `DELETE` thường trả về `data: null`.


