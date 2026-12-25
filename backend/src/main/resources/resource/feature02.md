# 📘 BÁO CÁO TỔNG HỢP SAU PHÁT TRIỂN (FEATURE02.MD)

Tài liệu này tổng hợp toàn bộ các tính năng mới đã được thiết kế, phát triển và tích hợp thành công vào hệ thống Đặt Vé Rạp Chiếu Phim. Báo cáo chi tiết các thay đổi ở cấp độ Cơ sở dữ liệu (Database Schema), cấu trúc các Lớp (Class Levels) và nhật ký chi tiết các Sprint / Task đã hoàn thành.

---

## I. TỔNG QUAN TÍNH NĂNG ĐÃ THAY ĐỔI & BỔ SUNG

### 1. Phân hệ Tin tức & Điện ảnh (Sprint 6 - News & Blog Module)
- **Client-facing Endpoints**: Bổ sung REST Controller công khai [NewsController.java](file:///f:/CNTT/HK%20I/PTIT/LTHuongDichVu/moive/MovieBackendSerivceRESTFULLAPI/src/main/java/com/ptit/movie/controller/client/NewsController.java) cho phép khách hàng duyệt xem tin tức điện ảnh mà không cần đăng nhập.
- **Tối ưu hóa SEO**: Sử dụng duy nhất chỉ mục index unique của `slug` trong bảng `news_posts` để tăng tốc truy xuất dữ liệu bài viết chuẩn SEO.

### 2. Phân hệ Ma trận Giá vé động (Sprint 7 - Pricing Matrix Engine)
- **Tái cấu trúc Seat Entity**: Loại bỏ thuộc tính String `seat_type` lưu tự do trong [Seat.java](file:///f:/CNTT/HK%20I/PTIT/LTHuongDichVu/moive/MovieBackendSerivceRESTFULLAPI/src/main/java/com/ptit/movie/entity/Seat.java), thay thế bằng liên kết `@ManyToOne` chuẩn hóa với thực thể loại ghế [SeatType.java](file:///f:/CNTT/HK%20I/PTIT/LTHuongDichVu/moive/MovieBackendSerivceRESTFULLAPI/src/main/java/com/ptit/movie/entity/SeatType.java) (cột khóa ngoại `seat_type_id`).
- **Thiết lập Lõi tính giá**: Triển khai thuật toán tính phụ thu động dựa trên ngày chiếu (Weekday/Weekend), khung giờ chiếu (Morning, Afternoon, Evening, Night), loại ghế ngồi (Standard, VIP, Couple) và định dạng phòng chiếu (2D, 3D, IMAX, 4DX).
- **Tự động áp dụng giá**: Tự động tính giá vé và sinh sơ đồ ghế realtime cho suất chiếu (`ShowtimeSeat`) ngay khi Admin tạo suất chiếu mới.

### 3. Phân hệ Định vị cụm rạp (Sprint 8 - Geolocation & Locations Mapping)
- **Công thức Haversine**: Cài đặt truy vấn Haversine trong database để tính toán khoảng cách địa lý bề mặt Trái Đất từ tọa độ GPS hiện tại của người dùng đến các cụm rạp.
- **Nearby Cinemas API**: Cung cấp endpoint công khai `/cinemas/nearby` sắp xếp rạp gần nhất theo bán kính (radius km) định vị.

### 4. Phân hệ Bắp nước & Chống Oversell (Sprint 9 - Concessions & Inventory Integration)
- **Locking cơ sở dữ liệu**: Sử dụng `@Lock(LockModeType.PESSIMISTIC_WRITE)` trên table `concessions` (kho combo) đảm bảo các luồng mua hàng đồng thời không gây race condition làm âm kho hoặc bán quá hạn mức (Oversell Prevention).
- **Cập nhật giỏ hàng**: Tự động đồng bộ trừ kho bắp nước và cộng dồn phụ thu món ăn vào đơn đặt vé của khách hàng.

---

## II. THAY ĐỔI CẤP CƠ SỞ DỮ LIỆU (DATABASE SCHEMA CHANGES)

| Tên bảng | Loại thay đổi | Chi tiết cột / Khóa ngoại / Chỉ mục (Constraints & Indexes) |
| -------- | ------------- | ----------------------------------------------------------- |
| `seats` | Tái cấu trúc | **Xóa bỏ** cột chuỗi `seat_type`. **Bổ sung** cột khóa ngoại `seat_type_id` (`BIGINT NOT NULL`) liên kết trực tiếp với bảng `seat_types(id)`. |
| `seat_types` | Cập nhật | Lưu trữ danh mục loại ghế và đơn giá phụ thu gốc (`extra_price`). |
| `news_posts` | Khởi tạo | Bổ sung unique index `UKarp8gpr2jgqj0im4u6lju45nd` trên cột `slug` để phục vụ tối ưu hóa SEO. |
| `price_configs` | Khởi tạo | Bảng ma trận phụ thu lưu các cấu hình surcharges theo DayType, TimeSlot, SeatType, HallType. |
| `concessions` | Cập nhật | Bổ sung ràng buộc tồn kho không được âm (`stock >= 0`). |
| `movie_genres_mapping` | Đồng bộ hóa | Đồng bộ hóa tên bảng liên kết `@ManyToMany` giữa `movies` và `genres`. **Xóa bỏ** hoàn toàn định nghĩa bảng cũ `movie_genres` và dọn dẹp các khối `INSERT` dư thừa dữ liệu trong `db_insert.sql`. |

---

## III. THAY ĐỔI CẤP CẤU TRÚC LỚP (CLASS-LEVEL CHANGES)

### 1. Thực thể & Truy vấn (Entity & Repository Layer)
- **[Seat.java](file:///f:/CNTT/HK%20I/PTIT/LTHuongDichVu/moive/MovieBackendSerivceRESTFULLAPI/src/main/java/com/ptit/movie/entity/Seat.java)**: Đổi kiểu thuộc tính `seatType` từ String sang `SeatType`.
- **[SeatTypeRepository.java](file:///f:/CNTT/HK%20I/PTIT/LTHuongDichVu/moive/MovieBackendSerivceRESTFULLAPI/src/main/java/com/ptit/movie/repository/SeatTypeRepository.java)**: Bổ sung phương thức truy vấn `Optional<SeatType> findByName(String name)`.
- **[PriceConfigRepository.java](file:///f:/CNTT/HK%20I/PTIT/LTHuongDichVu/moive/MovieBackendSerivceRESTFULLAPI/src/main/java/com/ptit/movie/repository/PriceConfigRepository.java)**: Bổ sung phương thức `findByDayTypeAndTimeSlotAndSeatTypeAndHallType` phục vụ engine tính phụ thu giá động.
- **[CinemaRepository.java](file:///f:/CNTT/HK%20I/PTIT/LTHuongDichVu/moive/MovieBackendSerivceRESTFULLAPI/src/main/java/com/ptit/movie/repository/CinemaRepository.java)**: Bổ sung phương thức truy vấn `@Query` chứa công thức Haversine tính toán khoảng cách GPS.

### 2. Nghiệp vụ Dịch vụ (Service Layer)
- **[SeatServiceImpl.java](file:///f:/CNTT/HK%20I/PTIT/LTHuongDichVu/moive/MovieBackendSerivceRESTFULLAPI/src/main/java/com/ptit/movie/service/impl/SeatServiceImpl.java)**: Inject thêm `SeatTypeRepository` để thực hiện đổi chuỗi String sang thực thể `SeatType` khi lưu ghế và trả về tên loại ghế trong DTO response.
- **[PriceConfigServiceImpl.java](file:///f:/CNTT/HK%20I/PTIT/LTHuongDichVu/moive/MovieBackendSerivceRESTFULLAPI/src/main/java/com/ptit/movie/service/impl/PriceConfigServiceImpl.java)**: Triển khai lõi thuật toán `calculateSeatPrice(Showtime, Seat)` bóc tách dữ liệu suất chiếu và ghế để tính surcharges chính xác.
- **[ShowtimeServiceImpl.java](file:///f:/CNTT/HK%20I/PTIT/LTHuongDichVu/moive/MovieBackendSerivceRESTFULLAPI/src/main/java/com/ptit/movie/service/impl/ShowtimeServiceImpl.java)**: Tích hợp `PriceConfigService` vào phương thức `createShowtime` để tự động hóa việc gán giá động cho từng ghế trong sơ đồ phòng.
- **[CinemaServiceImpl.java](file:///f:/CNTT/HK%20I/PTIT/LTHuongDichVu/moive/MovieBackendSerivceRESTFULLAPI/src/main/java/com/ptit/movie/service/impl/CinemaServiceImpl.java)**: Hiện thực hóa logic Geolocation trả về danh sách rạp sắp xếp theo khoảng cách GPS.

### 3. Bộ điều khiển API (Controller Layer)
- **[NewsController.java](file:///f:/CNTT/HK%20I/PTIT/LTHuongDichVu/moive/MovieBackendSerivceRESTFULLAPI/src/main/java/com/ptit/movie/controller/client/NewsController.java) [MỚI]**: Endpoint khách hàng xem tin tức điện ảnh.
- **[CinemaController.java](file:///f:/CNTT/HK%20I/PTIT/LTHuongDichVu/moive/MovieBackendSerivceRESTFULLAPI/src/main/java/com/ptit/movie/controller/client/CinemaController.java)**: Bổ sung endpoint `GET /cinemas/nearby` công khai định vị tìm rạp gần nhất.

---

## IV. NHẬT KÝ THỰC HIỆN SPRINT 6 ĐẾN SPRINT 9

### SPRINT 6 — NEWS & BLOG SYSTEM (5 SP)
- `[x] JpaRepository`: Hoàn thiện `NewsPostRepository`.
- `[x] News Service`: Triển khai `NewsPostServiceImpl` và các DTO Request/Response DTO Record.
- `[x] API Controllers`: Hoàn tất `AdminNewsController` và client `NewsController` mở rộng.
- `[x] Tests`: Viết unit tests [NewsPostServiceTest.java](file:///f:/CNTT/HK%20I/PTIT/LTHuongDichVu/moive/MovieBackendSerivceRESTFULLAPI/src/test/java/com/ptit/movie/service/NewsPostServiceTest.java) xác thực luồng CRUD tin tức thành công.

### SPRINT 7 — PRICING MATRIX ENGINE & SEAT REFACTORING (8 SP)
- `[x] Seat Entity migration`: Ánh xạ lại `Seat` -> `SeatType` thay thế string bằng khóa ngoại an toàn.
- `[x] Pricing Engine implementation`: Thiết lập logic tính toán surcharge động đa điều kiện tại `PriceConfigService`.
- `[x] Showtime integration`: Tự động áp dụng giá vé động ma trận khi sinh sơ đồ ghế của suất chiếu mới.
- `[x] Tests`: Bộ kiểm thử [PriceConfigServiceTest.java](file:///f:/CNTT/HK%20I/PTIT/LTHuongDichVu/moive/MovieBackendSerivceRESTFULLAPI/src/test/java/com/ptit/movie/service/PriceConfigServiceTest.java) kiểm định chính xác giá vé cơ bản cộng dồn phụ thu.

### SPRINT 8 — LOCATIONS & GEOLOCATION MAPPING (5 SP)
- `[x] Haversine Query`: Cài đặt công thức Haversine tìm rạp gần nhất hiệu năng cao bằng JPQL Native.
- `[x] Geolocation API`: Triển khai endpoint `/cinemas/nearby` phân lọc theo bán kính.
- `[x] Tests`: Bộ kiểm thử [ExtendedBookingServiceTest.java](file:///f:/CNTT/HK%20I/PTIT/LTHuongDichVu/moive/ExtendedBookingServiceTest.java) kiểm thử thành công API Haversine trả về rạp CGV theo khoảng cách sắp xếp tăng dần.

### SPRINT 9 — CONCESSIONS & INVENTORY INTEGRATION (8 SP)
- `[x] Concurrency control`: Đảm bảo Pessimistic Lock trên Concession trong ComboService hoạt động ổn định chống oversell.
- `[x] Hóa đơn đồng bộ`: Đồng bộ tính tiền bắp nước vào subtotalFood và finalAmount của Booking.
- `[x] Tests`: Viết test case out-of-stock trong [ExtendedBookingServiceTest.java](file:///f:/CNTT/HK%20I/PTIT/LTHuongDichVu/moive/ExtendedBookingServiceTest.java) xác thực hệ thống chặn giao dịch khi mua combo vượt quá tồn kho hiện tại.

---

## V. TÀI LIỆU KIỂM THỬ API QUA POSTMAN (POSTMAN API TESTS)

Chúng tôi đã đồng bộ hóa và cập nhật tài liệu hướng dẫn kiểm thử [postman-api-test.md](file:///f:/CNTT/HK%20I/PTIT/LTHuongDichVu/moive/MovieBackendSerivceRESTFULLAPI/src/main/resources/postman/postman-api-test.md) cùng tệp Postman Collection [MovieAPI.postman_collection.json](file:///f:/CNTT/HK%20I/PTIT/LTHuongDichVu/moive/MovieBackendSerivceRESTFULLAPI/src/main/resources/postman/MovieAPI.postman_collection.json) bao gồm các API mới phát triển:
1. **Phân hệ Định vị**: Thêm endpoint tìm rạp gần nhất `GET /api/v1/cinemas/nearby`.
2. **Phân hệ Tin tức (News)**: Thêm 3 endpoint public (lấy danh sách, chi tiết, theo danh mục) và 5 endpoint quản trị của Admin (CRUD tin tức).
3. **Phân hệ Giá vé (Price Config)**: Thêm các endpoint quản lý cấu hình phụ thu giá vé `GET/POST/PUT/DELETE /api/v1/admin/price-tickets` và danh mục loại ghế `GET /api/v1/admin/seat-types`.

---

*Tất cả kiểm thử biên dịch và chạy thành công trên JDK 21 local của hệ thống (BUILD SUCCESSFUL).*