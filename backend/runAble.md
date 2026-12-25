# 🎬 Movie Booking System — Hướng Dẫn Chạy Dự Án

## 📋 Yêu Cầu Hệ Thống

| Tool | Version | Ghi chú |
|------|---------|---------|
| **Java JDK** | 21+ | Bắt buộc (dùng Virtual Threads) |
| **MySQL** | 8.0+ | Database server |
| **Gradle** | 9.4.1 | Đã có sẵn trong `gradlew` wrapper |

---

## 🚀 Các Bước Chạy Dự Án

### Bước 1: Chuẩn bị MySQL

Đảm bảo MySQL đang chạy trên `localhost:3306`.  
Database `db_service` sẽ được **tự động tạo** nhờ cấu hình `createDatabaseIfNotExist=true`.

> [!NOTE]
> Thông tin kết nối mặc định trong `application.properties`:
> ```
> URL:      jdbc:mysql://localhost:3306/db_service
> Username: root
> Password: 123456
> ```
> Có thể override bằng biến môi trường: `DB_USERNAME`, `DB_PASSWORD`

### Bước 2: Build dự án

Mở terminal tại thư mục gốc dự án:

```bash
./gradlew clean build -x test
```

Kết quả mong đợi:
```
BUILD SUCCESSFUL in Xs
6 actionable tasks: 6 executed
```

### Bước 3: Chạy ứng dụng

```bash
./gradlew bootRun
```

Hoặc chạy file JAR trực tiếp:

```bash
java -jar build/libs/Movie-0.0.1-SNAPSHOT.jar
```

Kết quả mong đợi trong console:
```
Started MovieBackendSerivceRESTFULLAPI in X.XXs
Tomcat started on port 8080
```

> [!TIP]
> Nếu muốn override cấu hình khi chạy:
> ```bash
> java -jar build/libs/Movie-0.0.1-SNAPSHOT.jar \
>   --DB_USERNAME=myuser \
>   --DB_PASSWORD=mypassword \
>   --server.port=9090
> ```

---

## 🌐 Các URL Quan Trọng

### Base URL
```
http://localhost:8080/api/v1
```

> [!IMPORTANT]
> Truy cập trực tiếp `http://localhost:8080/api/v1` sẽ trả về **401 Unauthorized**.  
> Đây là **đúng thiết kế** — root path không có endpoint nào, nên Spring Security chặn lại.  
> Hãy dùng các URL cụ thể bên dưới.

---

### 📖 Swagger UI — Xem toàn bộ API

```
http://localhost:8080/api/v1/swagger-ui/index.html
```

Swagger UI hiển thị:
- Tất cả **12 Controllers** với đầy đủ endpoints
- Request/Response schema
- Có thể **test API trực tiếp** trên giao diện

---

### 💚 Health Check

```
http://localhost:8080/api/v1/actuator/health
```

Response khi hệ thống hoạt động bình thường:
```json
{
  "status": "UP"
}
```

---

## 📡 Danh Sách API Endpoints (Public — Không cần đăng nhập)

| Method | URL | Mô tả |
|--------|-----|--------|
| `GET` | `/api/v1/movies` | Danh sách phim |
| `GET` | `/api/v1/movies/{id}` | Chi tiết phim |
| `GET` | `/api/v1/cinemas` | Danh sách rạp |
| `GET` | `/api/v1/cinemas/city/{city}` | Rạp theo thành phố |
| `GET` | `/api/v1/showtimes/by-movie?movieId=1&date=2026-01-01` | Lịch chiếu theo phim |
| `GET` | `/api/v1/showtimes/by-cinema?cinemaId=1&date=2026-01-01` | Lịch chiếu theo rạp |
| `GET` | `/api/v1/seats/showtime/{showtimeId}` | Sơ đồ ghế |
| `GET` | `/api/v1/combos` | Danh sách combo bắp nước |
| `POST` | `/api/v1/auth/register` | Đăng ký tài khoản |
| `POST` | `/api/v1/auth/login` | Đăng nhập |
| `POST` | `/api/v1/auth/refresh` | Refresh token |
| `GET` | `/api/v1/actuator/health` | Health check |
| `GET` | `/api/v1/swagger-ui/index.html` | Swagger UI |

## 🔐 API Cần Đăng Nhập (Gửi JWT Token)

Sau khi đăng nhập thành công, thêm header:
```
Authorization: Bearer <your_jwt_token>
```

| Method | URL | Role | Mô tả |
|--------|-----|------|--------|
| `POST` | `/api/v1/bookings` | USER | Đặt vé |
| `PUT` | `/api/v1/bookings/{id}/confirm` | USER/ADMIN | Xác nhận booking |
| `PUT` | `/api/v1/bookings/{id}/cancel` | USER | Hủy booking |
| `POST` | `/api/v1/payments/initiate` | USER | Thanh toán |
| `POST` | `/api/v1/reviews` | USER | Đánh giá phim |
| `POST` | `/api/v1/promotions/apply` | USER | Áp mã giảm giá |
| `POST` | `/api/v1/combos/add-to-booking` | USER | Thêm combo |
| `POST` | `/api/v1/staff/checkin` | STAFF/ADMIN | Quét vé QR |
| `GET` | `/api/v1/admin/analytics/*` | ADMIN | Thống kê |
| `POST` | `/api/v1/showtimes` | ADMIN | Tạo suất chiếu |

---

## 🧪 Test Nhanh Bằng cURL

### Đăng ký tài khoản
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "full_name": "Nguyen Van A",
    "email": "test@example.com",
    "password": "12345678",
    "phone": "0901234567"
  }'
```

### Đăng nhập
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "12345678"
  }'
```

### Xem danh sách phim (public)
```bash
curl http://localhost:8080/api/v1/movies
```

### Xem danh sách rạp (public)
```bash
curl http://localhost:8080/api/v1/cinemas
```

---

## 🔧 Troubleshooting

### ❌ `401 Unauthorized` khi truy cập root URL
**Đây là đúng thiết kế.** Dùng URL cụ thể như `/movies`, `/cinemas`, hoặc mở Swagger UI.

### ❌ `Connection refused` port 3306
MySQL chưa chạy. Khởi động MySQL service.

### ❌ `Access denied for user 'root'`
Sai password MySQL. Kiểm tra `application.properties` hoặc set biến `DB_PASSWORD`.

### ❌ Build failed
```bash
./gradlew --stop
Remove-Item -Recurse -Force build, .gradle
./gradlew clean build -x test --refresh-dependencies
```

---

## 📁 Cấu Trúc Dự Án

```
src/main/java/com/ptit/movie/
├── controller/     ← 12 REST Controllers
├── service/        ← Business logic interfaces
│   └── impl/       ← Service implementations
├── repository/     ← JPA Repositories
├── entity/         ← JPA Entities
│   └── enums/      ← Enum types
├── dto/
│   ├── request/    ← Request DTOs (with validation)
│   └── response/   ← Response DTOs
├── security/       ← JWT + Spring Security
├── exception/      ← Global exception handling
├── actuator/       ← Health indicators
└── config/         ← App configuration
```
