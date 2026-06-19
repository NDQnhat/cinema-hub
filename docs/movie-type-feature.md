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
- Thêm `getMoviesSortedByDuration(String order, Pageable pageable)`
- Thêm `getMoviesByType(MovieType type, Pageable pageable)`
- Update `searchMovies`: thêm tham số `MovieType type`

### MovieServiceImpl (`MovieServiceImpl.java`)
- `getMoviesSortedByDuration()`: sắp xếp theo `durationMinutes` (ASC/DESC)
- `getMoviesByType()`: lọc phim theo `type` dùng `movieRepository.findByType()`
- `mapCreateRequestToMovie()`: set `movie.setType(request.getType())`
- `applyUpdateRequestToMovie()`: set `movie.setType(request.getType())` nếu != null
- `searchMovies()`: truyền `type` vào `MovieSpecification.filterMovies()`

## 7. Repository

**File:** `MovieRepository.java`

- Thêm: `Page<Movie> findByType(MovieType type, Pageable pageable)` với `@EntityGraph`

## 8. Cập nhật Specification

**File:** `MovieSpecification.java`

```java
if (type != null) {
    predicates.add(criteriaBuilder.equal(root.get("type"), type));
}
```

## 9. API Endpoints cho Client (Android)

### Danh sách API public

| Method | Endpoint | Mô tả |
|--------|----------|-------|
| GET | `/movies` | Danh sách phim (có filter theo status) |
| GET | `/movies/coming-soon` | Phim sắp chiếu |
| GET | `/movies/sort-by-duration?order=asc` | Sắp xếp phim theo thời lượng (asc/desc) |
| GET | `/movies/by-type?type=ACTION` | Lọc phim theo thể loại |
| GET | `/movies/search?keyword=&type=&genreId=&country=&year=` | Tìm kiếm nâng cao |

### API 1: Sắp xếp theo thời lượng phim

```
GET /api/v1/movies/sort-by-duration?order=asc&page=0&size=10
GET /api/v1/movies/sort-by-duration?order=desc&page=0&size=10
```

- `order`: `asc` (tăng dần) hoặc `desc` (giảm dần). Mặc định: `asc`
- `page`: số trang (mặc định 0)
- `size`: số lượng mỗi trang (mặc định 10)

### API 2: Lọc phim theo thể loại

```
GET /api/v1/movies/by-type?type=ACTION&page=0&size=10
GET /api/v1/movies/by-type?type=COMEDY&page=0&size=10
GET /api/v1/movies/by-type?type=HORROR&page=0&size=10
```

- `type` (bắt buộc): `ACTION`, `COMEDY`, `DRAMA`, `HORROR`, `ROMANCE`, `SCI_FI`, `THRILLER`, `ANIMATION`, `DOCUMENTARY`, `FANTASY`, `MUSICAL`, `ADVENTURE`, `WAR`, `HISTORICAL`, `CRIME`, `MYSTERY`, `FAMILY`, `WESTERN`, `BIOGRAPHY`, `SPORT`
- `page`: số trang (mặc định 0)
- `size`: số lượng mỗi trang (mặc định 10)

### API Search (có filter type)

```
GET /api/v1/movies/search?type=ACTION&keyword=batman&page=0&size=10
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

### Ví dụ response:

```json
{
  "success": true,
  "message": "Success",
  "data": {
    "content": [
      {
        "id": 1,
        "title": "Avengers",
        "type": "ACTION",
        "durationMinutes": 180,
        ...
      }
    ],
    "page": 0,
    "size": 10,
    "totalElements": 1,
    "totalPages": 1
  }
}
```

## 10. File đã thay đổi

| STT | File | Thao tác |
|-----|------|----------|
| 1 | `src/main/java/com/ptit/movie/entity/enums/MovieType.java` | Thêm mới |
| 2 | `src/main/java/com/ptit/movie/entity/Movie.java` | Sửa |
| 3 | `src/main/java/com/ptit/movie/dto/request/MovieCreateRequest.java` | Sửa |
| 4 | `src/main/java/com/ptit/movie/dto/request/MovieUpdateRequest.java` | Sửa |
| 5 | `src/main/java/com/ptit/movie/dto/response/MovieResponseDTO.java` | Sửa |
| 6 | `src/main/java/com/ptit/movie/mapper/MovieMapper.java` | Sửa |
| 7 | `src/main/java/com/ptit/movie/repository/MovieRepository.java` | Sửa |
| 8 | `src/main/java/com/ptit/movie/service/MovieService.java` | Sửa |
| 9 | `src/main/java/com/ptit/movie/service/impl/MovieServiceImpl.java` | Sửa |
| 10 | `src/main/java/com/ptit/movie/repository/specification/MovieSpecification.java` | Sửa |
| 11 | `src/main/java/com/ptit/movie/controller/client/MovieController.java` | Sửa |
| 12 | `src/main/resources/db/schema.sql` | Sửa |
| 13 | `src/main/resources/db/generate_sql.py` | Sửa |
