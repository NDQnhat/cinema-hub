# Cập nhật Movie Type

## 1. Tạo enum `MovieType`

**File:** `src/main/java/com/ptit/movie/entity/enums/MovieType.java`

Các giá trị: `ACTION`, `COMEDY`, `DRAMA`, `HORROR`, `ROMANCE`, `SCI_FI`, `THRILLER`, `ANIMATION`, `DOCUMENTARY`, `FANTASY`, `MUSICAL`, `ADVENTURE`, `WAR`, `HISTORICAL`, `CRIME`, `MYSTERY`, `FAMILY`, `WESTERN`, `BIOGRAPHY`, `SPORT`

## 2. Thêm cột `type` vào bảng `movies`

**File:** `src/main/resources/db/schema.sql`

```sql
`type` varchar(30) DEFAULT NULL,
```

- Cột `type` kiểu VARCHAR(30) lưu tên enum (vd: `ACTION`, `COMEDY`,...)
- Có thể NULL (không bắt buộc nhập)

## 3. Cập nhật Entity

**File:** `src/main/java/com/ptit/movie/entity/Movie.java`

```java
@Enumerated(EnumType.STRING)
@Column(name = "type", length = 30)
private MovieType type;
```

## 4. Cập nhật DTOs

### MovieCreateRequest (`MovieCreateRequest.java`)
- Thêm field: `private MovieType type;`

### MovieUpdateRequest (`MovieUpdateRequest.java`)
- Thêm field: `private MovieType type;` (có `@JsonAlias("type")`)

### MovieResponseDTO (`MovieResponseDTO.java`)
- Thêm field: `private MovieType type;`

## 5. Cập nhật Mapper

**File:** `MovieMapper.java`

- Map `movie.getType()` vào `type` trong `toResponseDTO()`

## 6. Cập nhật Service

### MovieService (`MovieService.java`)
- Update method `searchMovies`: thêm tham số `MovieType type`

### MovieServiceImpl (`MovieServiceImpl.java`)
- `mapCreateRequestToMovie()`: set `movie.setType(request.getType())`
- `applyUpdateRequestToMovie()`: set `movie.setType(request.getType())` nếu != null
- `searchMovies()`: truyền `type` vào `MovieSpecification.filterMovies()`

## 7. Cập nhật Specification

**File:** `MovieSpecification.java`

```java
if (type != null) {
    predicates.add(criteriaBuilder.equal(root.get("type"), type));
}
```

## 8. API Endpoints

### Client API (`/api/v1/movies`)

| Method | Endpoint | Mô tả |
|--------|----------|------|
| GET | `/movies/search?type=ACTION` | Lọc phim theo type |

Thêm query param `type` vào `/movies/search`.

### Admin API (`/api/v1/admin`)

| Method | Endpoint | Mô tả |
|--------|----------|------|
| GET | `/admin/movies/search?type=ACTION` | Lọc phim theo type (admin) |

Thêm query param `type` vào `/admin/movies/search`.

### Ví dụ request:

```
GET /api/v1/movies/search?type=ACTION&page=0&size=10
GET /api/v1/admin/movies/search?type=COMEDY&status=NOW_SHOWING
```

### Request body tạo/update phim với type:

```json
{
  "title": "Avengers",
  "type": "ACTION",
  "status": "NOW_SHOWING",
  ...
}
```

## 9. File đã thay đổi

| STT | File | Thao tác |
|-----|------|----------|
| 1 | `src/main/java/com/ptit/movie/entity/enums/MovieType.java` | Thêm mới |
| 2 | `src/main/java/com/ptit/movie/entity/Movie.java` | Sửa |
| 3 | `src/main/java/com/ptit/movie/dto/request/MovieCreateRequest.java` | Sửa |
| 4 | `src/main/java/com/ptit/movie/dto/request/MovieUpdateRequest.java` | Sửa |
| 5 | `src/main/java/com/ptit/movie/dto/response/MovieResponseDTO.java` | Sửa |
| 6 | `src/main/java/com/ptit/movie/mapper/MovieMapper.java` | Sửa |
| 7 | `src/main/java/com/ptit/movie/service/MovieService.java` | Sửa |
| 8 | `src/main/java/com/ptit/movie/service/impl/MovieServiceImpl.java` | Sửa |
| 9 | `src/main/java/com/ptit/movie/repository/specification/MovieSpecification.java` | Sửa |
| 10 | `src/main/java/com/ptit/movie/controller/client/MovieController.java` | Sửa |
| 11 | `src/main/java/com/ptit/movie/controller/admin/AdminMovieController.java` | Sửa |
| 12 | `src/main/resources/db/schema.sql` | Sửa |
| 13 | `src/main/resources/db/generate_sql.py` | Sửa |

# Cập nhật Logic và API Chọn Giờ Xem (Showtime Selection)

Để tối ưu hóa trải nghiệm đặt vé xem phim của người dùng (Client/User) và giải quyết việc hiển thị lịch chiếu thực tế:

## 1. Logic lọc lịch chiếu
- **Lọc lịch chiếu hợp lệ:** Các API lấy lịch chiếu cho người dùng (`/showtimes/by-movie` và `/showtimes/by-cinema`) đã được cập nhật để chỉ hiển thị các lịch chiếu có trạng thái `SCHEDULED` (đã lên lịch và sẵn sàng đặt vé).
- **Lọc giờ chiếu trong tương lai:** 
  - Nếu ngày truy vấn là **ngày hôm nay**, hệ thống chỉ hiển thị các suất chiếu có thời gian bắt đầu lớn hơn hoặc bằng thời gian hiện tại (`startTime >= LocalDateTime.now()`). Tránh hiển thị các suất chiếu trong quá khứ của ngày hôm nay.
  - Nếu ngày truy vấn là **một ngày trong quá khứ**, hệ thống trả về danh sách rỗng.

## 2. API lấy danh sách các ngày có lịch chiếu của phim
Để Client có thể hiển thị các tab/nút ngày đặt vé một cách chính xác mà không cần giả lập (mock), hệ thống cung cấp API mới:

- **Method:** `GET`
- **Endpoint:** `/api/v1/showtimes/by-movie/dates`
- **Query Params:** `movieId` (Long, bắt buộc)
- **Mô tả:** Trả về danh sách các ngày (`LocalDate`) sắp tới có ít nhất một lịch chiếu ở trạng thái `SCHEDULED` và thời gian chiếu bắt đầu từ thời điểm hiện tại.
- **Ví dụ Response:**
  ```json
  {
    "success": true,
    "message": "Success",
    "data": [
      "2026-06-19",
      "2026-06-20",
      "2026-06-21"
    ],
    "timestamp": "2026-06-19T17:21:00"
  }
  ```

## 3. Các file đã thay đổi thêm
Dưới đây là các file được cập nhật/thêm mới để hỗ trợ tính năng chọn giờ chiếu:

| STT | File | Thao tác | Mô tả |
|-----|------|----------|-------|
| 14 | `src/main/java/com/ptit/movie/repository/ShowtimeRepository.java` | Sửa | Thêm query lấy danh sách thời gian bắt đầu của suất chiếu khả dụng |
| 15 | `src/main/java/com/ptit/movie/service/ShowtimeService.java` | Sửa | Thêm khai báo hàm `getShowtimeDatesByMovie` |
| 16 | `src/main/java/com/ptit/movie/service/impl/ShowtimeServiceImpl.java` | Sửa | Triển khai logic lọc lịch chiếu (theo trạng thái, tương lai) và lấy các ngày chiếu khả dụng |
| 17 | `src/main/java/com/ptit/movie/controller/client/ShowtimeController.java` | Sửa | Thêm endpoint `/showtimes/by-movie/dates` |
