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
