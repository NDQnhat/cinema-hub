# Đặc tả Frontend User-only cho Web App Đặt Vé Xem Phim Cinema Hub

Tài liệu này mô tả toàn bộ phần frontend cần xây dựng cho web app đặt vé xem phim **Cinema Hub**, chỉ bao gồm phần dành cho **Public** và **User**, đã loại bỏ toàn bộ phần **Staff/Admin**.

---

## 1. Phạm vi frontend chỉ dành cho User

Frontend sẽ gồm 2 nhóm chính:

| Khu vực | Đối tượng | Mục tiêu |
|---|---|---|
| Public | Khách chưa đăng nhập | Xem phim, rạp, suất chiếu, tin tức, tìm kiếm |
| User | Người dùng đã đăng nhập | Đặt vé, chọn ghế, combo, voucher, thanh toán, đánh giá |

Không còn các phần:

```txt
/staff
/staff/checkin
/staff/users
/staff/bookings
/staff/payments
```

---

## 2. Cấu trúc route frontend sau khi bỏ staff

```txt
/
├── /movies
├── /movies/:id
├── /movies/coming-soon
├── /movies/search
├── /cinemas
├── /cinemas/:id
├── /cinemas/city/:city
├── /showtimes
├── /booking/:showtimeId/seats
├── /booking/:bookingId/combos
├── /booking/:bookingId/checkout
├── /payment/result
├── /news
├── /news/category/:category
├── /news/:id
├── /login
├── /register
├── /profile
├── /my-bookings
├── /my-bookings/:id
├── /my-promotions
├── /reviews/create/:movieId
```

---

## 3. Header chính

Header dùng cho toàn bộ website user.

```txt
Logo Cinema Hub

Menu:
- Trang chủ
- Phim
- Rạp
- Lịch chiếu
- Tin tức
- Khuyến mãi
```

Nếu chưa đăng nhập:

```txt
[Đăng nhập] [Đăng ký]
```

Nếu đã đăng nhập:

```txt
Xin chào, {name}
[Đơn vé của tôi]
[Voucher của tôi]
[Tài khoản]
[Đăng xuất]
```

---

## 4. Footer

```txt
Cinema Hub
- Giới thiệu
- Liên hệ
- Điều khoản sử dụng
- Chính sách bảo mật
- Hỗ trợ khách hàng
- Hotline
- Email
- Mạng xã hội
```

---

## 5. Trang chủ `/`

Trang Home nên là trang giới thiệu và đặt vé nhanh.

### 5.1 Hero banner

Hiển thị phim nổi bật.

```txt
Poster / banner phim lớn
Tên phim
Mô tả ngắn
Thể loại
Thời lượng
Nút: Xem chi tiết
Nút: Đặt vé ngay
```

API có thể dùng:

```http
GET /movies
```

---

### 5.2 Phim đang chiếu

```txt
Tiêu đề: Phim đang chiếu

MovieCard:
- Poster
- Tên phim
- Thể loại
- Thời lượng
- Độ tuổi
- Rating
- Nút Chi tiết
- Nút Đặt vé
```

API:

```http
GET /movies?status=NOW_SHOWING
```

---

### 5.3 Phim sắp chiếu

```txt
Tiêu đề: Phim sắp chiếu

MovieCard:
- Poster
- Tên phim
- Thể loại
- Ngày khởi chiếu
- Thời lượng
- Nút Xem chi tiết
```

API:

```http
GET /movies/coming-soon
```

---

### 5.4 Phim theo thể loại

Hiển thị dạng tab:

```txt
Tất cả | Hành động | Hài | Kinh dị | Tình cảm | Hoạt hình | Phiêu lưu
```

Khi chọn thể loại:

```http
GET /movies/by-type?type=ACTION
```

---

### 5.5 Tìm rạp gần bạn

```txt
Tiêu đề: Tìm rạp gần bạn

[Nhập thành phố]
[Dùng vị trí hiện tại]
```

API:

```http
GET /cinemas/city/{city}
GET /cinemas/nearby?lat={lat}&lng={lng}&radius={radius}
```

Hiển thị:

```txt
CinemaCard:
- Tên rạp
- Địa chỉ
- Thành phố
- Khoảng cách nếu có
- Nút Xem chi tiết
- Nút Xem lịch chiếu
```

---

### 5.6 Tin tức mới nhất

API:

```http
GET /movies/news
```

Hiển thị:

```txt
NewsCard:
- Ảnh thumbnail
- Tiêu đề
- Danh mục
- Ngày đăng
- Mô tả ngắn
- Nút Đọc tiếp
```

---

## 6. Trang danh sách phim `/movies`

API:

```http
GET /movies
GET /movies/search
GET /movies/by-type
GET /movies/sort-by-duration
```

### Giao diện

```txt
Tiêu đề: Danh sách phim

Bộ lọc:
- Trạng thái phim
- Thể loại
- Quốc gia
- Năm
- Sắp xếp
- Từ khóa tìm kiếm

Danh sách phim dạng grid
Pagination
```

### Bộ lọc nên có

```txt
Trạng thái:
- Đang chiếu
- Sắp chiếu
- Ngừng chiếu

Thể loại:
- ACTION
- COMEDY
- ROMANCE
- HORROR
- ANIMATION
- DRAMA

Quốc gia:
- Việt Nam
- Mỹ
- Hàn Quốc
- Nhật Bản
- Trung Quốc

Sắp xếp:
- Mới nhất
- Theo thời lượng tăng dần
- Theo thời lượng giảm dần
```

---

## 7. Trang phim sắp chiếu `/movies/coming-soon`

API:

```http
GET /movies/coming-soon
```

### Giao diện

```txt
Tiêu đề: Phim sắp chiếu

Danh sách phim:
- Poster
- Tên phim
- Thể loại
- Quốc gia
- Thời lượng
- Ngày khởi chiếu
- Nút Xem chi tiết
```

### Tính năng

```txt
- Lọc theo thể loại
- Lọc theo tháng khởi chiếu
- Tìm kiếm phim sắp chiếu
```

---

## 8. Trang tìm kiếm phim `/movies/search`

API:

```http
GET /movies/search?keyword=&genre=&type=&country=&year=
```

### Giao diện

```txt
Ô tìm kiếm lớn

Bộ lọc nâng cao:
- Từ khóa
- Thể loại
- Loại phim
- Quốc gia
- Năm

Danh sách kết quả
```

### UX nên có

```txt
- Debounce khi nhập từ khóa
- Loading khi đang tìm
- Empty state nếu không có kết quả
- Nút xóa bộ lọc
```

Ví dụ empty state:

```txt
Không tìm thấy phim phù hợp với từ khóa của bạn.
```

---

## 9. Trang chi tiết phim `/movies/:id`

API:

```http
GET /movies/{id}
GET /showtimes/by-movie/dates
GET /showtimes/by-movie
POST /reviews
```

### Giao diện chính

```txt
Poster phim
Tên phim
Trailer
Thể loại
Thời lượng
Quốc gia
Năm sản xuất
Ngày khởi chiếu
Đạo diễn
Diễn viên
Độ tuổi
Mô tả phim
Rating
Nút Đặt vé
```

---

### Section lịch chiếu

Người dùng chọn:

```txt
Ngày chiếu
Rạp
Suất chiếu
```

Flow:

```txt
Chọn ngày
↓
Hiển thị các rạp có suất chiếu
↓
Chọn giờ chiếu
↓
Đi đến trang chọn ghế
```

API:

```http
GET /showtimes/by-movie/dates?movieId={movieId}

GET /showtimes/by-movie?movieId={movieId}&date={date}
```

Khi chọn suất chiếu:

```txt
Redirect đến /booking/:showtimeId/seats
```

---

### Section đánh giá phim

```txt
Tiêu đề: Đánh giá từ người xem

Hiển thị:
- Điểm trung bình
- Tổng số đánh giá
- Danh sách review
- Nút Viết đánh giá
```

Tạo review:

```http
POST /reviews
```

Điều kiện:

```txt
- User phải đăng nhập
- User phải từng mua vé phim này
```

Nếu chưa mua vé:

```txt
Bạn cần mua vé phim này trước khi đánh giá.
```

---

## 10. Trang tin tức `/news`

API:

```http
GET /movies/news
```

### Giao diện

```txt
Tiêu đề: Tin tức điện ảnh

Danh mục:
- Tất cả
- Phim mới
- Khuyến mãi
- Sự kiện
- Góc điện ảnh

Danh sách bài viết
Pagination
```

### NewsCard

```txt
Ảnh thumbnail
Danh mục
Tiêu đề
Ngày đăng
Mô tả ngắn
Nút Đọc tiếp
```

---

## 11. Trang tin tức theo danh mục `/news/category/:category`

API:

```http
GET /movies/news/category/{category}
```

### Giao diện

```txt
Breadcrumb:
Trang chủ > Tin tức > {category}

Danh sách bài viết theo danh mục
Pagination
```

---

## 12. Trang chi tiết tin tức `/news/:id`

API:

```http
GET /movies/news/{id}
```

### Giao diện

```txt
Tiêu đề bài viết
Ảnh cover
Ngày đăng
Danh mục
Nội dung bài viết
Tin liên quan
Nút chia sẻ
```

---

## 13. Trang danh sách rạp `/cinemas`

API:

```http
GET /cinemas
GET /cinemas/city/{city}
GET /cinemas/nearby
```

### Giao diện

```txt
Tiêu đề: Hệ thống rạp

Bộ lọc:
- Thành phố
- Dùng vị trí hiện tại
- Bán kính tìm kiếm

Danh sách rạp
Bản đồ rạp nếu có
```

### CinemaCard

```txt
Tên rạp
Địa chỉ
Thành phố
Trạng thái hoạt động
Khoảng cách nếu dùng nearby
Nút Xem chi tiết
Nút Xem lịch chiếu
```

---

## 14. Trang chi tiết rạp `/cinemas/:id`

API:

```http
GET /cinemas/{id}
GET /showtimes/by-cinema
```

### Giao diện

```txt
Tên rạp
Ảnh rạp
Địa chỉ
Thành phố
Bản đồ
Mô tả
Tiện ích
Trạng thái hoạt động
```

### Section lịch chiếu theo rạp

```txt
Chọn ngày

Danh sách phim đang chiếu tại rạp:
- Poster phim nhỏ
- Tên phim
- Thể loại
- Thời lượng
- Các giờ chiếu
```

API:

```http
GET /showtimes/by-cinema?cinemaId={cinemaId}&date={date}
```

Khi bấm giờ chiếu:

```txt
Đi đến /booking/:showtimeId/seats
```

---

## 15. Trang lịch chiếu tổng hợp `/showtimes`

Trang này giúp user tìm suất chiếu nhanh.

### Giao diện

```txt
Tiêu đề: Lịch chiếu phim

Bộ lọc:
- Chọn phim
- Chọn rạp
- Chọn thành phố
- Chọn ngày
```

### Có 2 chế độ tìm

#### Tìm theo phim

```http
GET /showtimes/by-movie?movieId={movieId}&date={date}
```

#### Tìm theo rạp

```http
GET /showtimes/by-cinema?cinemaId={cinemaId}&date={date}
```

### ShowtimeCard

```txt
Tên phim
Poster nhỏ
Tên rạp
Phòng chiếu
Ngày chiếu
Giờ bắt đầu
Giá từ
Nút Chọn ghế
```

---

## 16. Flow đặt vé user

Flow chính:

```txt
Chọn phim / chọn rạp
        ↓
Chọn suất chiếu
        ↓
Chọn ghế
        ↓
Tạo booking
        ↓
Chọn combo
        ↓
Áp dụng voucher
        ↓
Thanh toán
        ↓
Nhận vé điện tử / QR
```

---

## 17. Trang chọn ghế `/booking/:showtimeId/seats`

API:

```http
GET /seats/showtime/{showtimeId}
POST /bookings
```

### Giao diện

```txt
Thông tin suất chiếu:
- Tên phim
- Rạp
- Phòng chiếu
- Ngày chiếu
- Giờ chiếu
- Thời lượng

Sơ đồ ghế:
- Màn hình chiếu
- Danh sách ghế
- Chú thích trạng thái ghế

Sidebar:
- Ghế đã chọn
- Giá từng ghế
- Tổng tiền
- Nút Tiếp tục
```

### Trạng thái ghế

```txt
Ghế trống
Ghế đang chọn
Ghế đã đặt
Ghế đang được giữ
Ghế VIP
Ghế đôi
Ghế không khả dụng
```

### Chức năng bắt buộc

```txt
- Hiển thị sơ đồ ghế theo hàng/cột
- Không cho chọn ghế đã đặt
- Không cho chọn ghế không khả dụng
- Cho chọn nhiều ghế
- Cho bỏ chọn ghế
- Tính tổng tiền realtime
- Validate phải chọn ít nhất 1 ghế
- Hiển thị loading khi lấy ghế
- Cập nhật trạng thái ghế realtime hoặc polling
```

Nếu dùng polling:

```txt
Gọi lại GET /seats/showtime/{showtimeId} mỗi 5–10 giây
```

Khi bấm tiếp tục:

```http
POST /bookings
```

Payload ví dụ:

```json
{
  "showtimeId": 123,
  "seatIds": [1, 2, 3]
}
```

Sau khi tạo booking thành công:

```txt
Redirect đến /booking/:bookingId/combos
```

---

## 18. Trang chọn combo `/booking/:bookingId/combos`

API:

```http
GET /combos
POST /combos/add-to-booking
```

### Giao diện

```txt
Tiêu đề: Chọn bắp nước

Danh sách combo:
- Ảnh combo
- Tên combo
- Mô tả
- Giá
- Nút giảm số lượng
- Số lượng
- Nút tăng số lượng

Sidebar:
- Vé đã chọn
- Ghế đã chọn
- Combo đã chọn
- Tổng tiền tạm tính
- Nút Tiếp tục thanh toán
- Nút Bỏ qua combo
```

### Chức năng

```txt
- Hiển thị combo đang bán
- Tăng/giảm số lượng
- Không cho số lượng âm
- Có thể bỏ qua combo
- Tính tiền combo realtime
- Thêm combo vào booking
```

API thêm combo:

```http
POST /combos/add-to-booking
```

Payload ví dụ:

```json
{
  "bookingId": 456,
  "comboItems": [
    {
      "comboId": 1,
      "quantity": 2
    }
  ]
}
```

Sau đó:

```txt
Redirect đến /booking/:bookingId/checkout
```

---

## 19. Trang checkout `/booking/:bookingId/checkout`

API:

```http
POST /promotions/apply
POST /promotions/save
GET /promotions/saved
POST /payments/initiate
POST /payments/sepay/create
GET /payments/sepay/check-status/{orderCode}
PUT /bookings/{id}/confirm
PUT /bookings/{id}/cancel
```

### Giao diện

```txt
Tiêu đề: Thanh toán

Cột trái:
- Thông tin phim
- Rạp
- Phòng chiếu
- Ngày giờ chiếu
- Ghế đã chọn
- Combo đã chọn
- Voucher
- Phương thức thanh toán

Cột phải:
- Giá vé
- Giá combo
- Giảm giá
- Tổng thanh toán
- Nút Thanh toán
```

---

### Voucher section

```txt
Ô nhập mã voucher
Nút Áp dụng

Danh sách voucher đã lưu:
- Mã voucher
- Mô tả
- Giá trị giảm
- Điều kiện
- Nút Dùng ngay
```

API:

```http
GET /promotions/saved
POST /promotions/apply
POST /promotions/save
```

---

### Phương thức thanh toán

Frontend nên hỗ trợ:

```txt
VNPay
SePay QR
Mock payment cho môi trường dev
```

---

### Thanh toán VNPay

Khi user chọn VNPay:

```http
POST /payments/initiate
```

Frontend nhận URL thanh toán rồi redirect:

```js
window.location.href = paymentUrl;
```

Sau khi thanh toán xong, user quay về:

```txt
/payment/result
```

---

### Thanh toán SePay QR

Khi user chọn SePay:

```http
POST /payments/sepay/create
```

Frontend hiển thị:

```txt
QR code
Mã đơn hàng
Số tiền cần chuyển
Nội dung chuyển khoản
Hướng dẫn thanh toán
Trạng thái thanh toán
```

Sau đó kiểm tra trạng thái:

```http
GET /payments/sepay/check-status/{orderCode}
```

Frontend nên polling mỗi vài giây:

```txt
Nếu PAID:
- Hiển thị thanh toán thành công
- Chuyển đến /payment/result

Nếu PENDING:
- Tiếp tục chờ

Nếu FAILED / EXPIRED:
- Hiển thị thất bại
```

---

### Mock payment

Chỉ dùng khi dev/test:

```http
POST /payments/mock-success/{bookingId}
```

Không nên hiển thị ở production.

---

### Hủy booking

Nếu user bấm hủy:

```http
PUT /bookings/{id}/cancel
```

Modal xác nhận:

```txt
Bạn có chắc muốn hủy đặt vé này không?
Ghế đã chọn sẽ được giải phóng.
```

---

## 20. Trang kết quả thanh toán `/payment/result`

### Trạng thái thành công

```txt
Thanh toán thành công!

Thông tin vé:
- Mã booking
- Tên phim
- Rạp
- Phòng
- Ngày chiếu
- Giờ chiếu
- Ghế
- Combo
- Tổng tiền
- QR vé

Nút:
- Xem vé của tôi
- Về trang chủ
```

---

### Trạng thái thất bại

```txt
Thanh toán thất bại

Hiển thị:
- Mã booking
- Lý do thất bại nếu có
- Trạng thái thanh toán

Nút:
- Thử lại thanh toán
- Hủy booking
- Về trang chủ
```

---

### Trạng thái đang xử lý

```txt
Đang kiểm tra trạng thái thanh toán...
Vui lòng không tắt trang.
```

---

## 21. Trang vé của tôi `/my-bookings`

Trong danh sách endpoint ban đầu chưa có API user để lấy booking cá nhân. Frontend vẫn nên có trang này, nhưng backend nên bổ sung:

```http
GET /bookings/my
GET /bookings/{id}
```

### Giao diện

```txt
Tiêu đề: Vé của tôi

Tabs:
- Sắp tới
- Đã xem
- Đã hủy
- Tất cả
```

### BookingCard

```txt
Poster phim
Tên phim
Rạp
Phòng chiếu
Ngày chiếu
Giờ chiếu
Ghế
Tổng tiền
Trạng thái booking
Trạng thái thanh toán
QR vé nếu đã thanh toán
Nút Xem chi tiết
Nút Hủy vé nếu còn cho phép
Nút Đánh giá nếu đã xem
```

### Trạng thái booking

```txt
PENDING
CONFIRMED
CANCELLED
EXPIRED
CHECKED_IN
```

---

## 22. Trang chi tiết vé `/my-bookings/:id`

Nên có để user xem vé điện tử.

API đề xuất bổ sung:

```http
GET /bookings/{id}
```

### Giao diện

```txt
Vé điện tử

QR code vé
Mã booking
Tên phim
Poster
Rạp
Địa chỉ rạp
Phòng chiếu
Ngày chiếu
Giờ chiếu
Ghế
Combo
Voucher
Tổng tiền
Trạng thái thanh toán
Trạng thái check-in
```

Nút:

```txt
Tải vé PDF
Chia sẻ vé
Hủy booking
Đánh giá phim
```

---

## 23. Trang voucher của tôi `/my-promotions`

API:

```http
GET /promotions/saved
POST /promotions/save
```

### Giao diện

```txt
Tiêu đề: Voucher của tôi

Danh sách voucher:
- Mã voucher
- Tên khuyến mãi
- Mô tả
- Giá trị giảm
- Điều kiện áp dụng
- Hạn sử dụng
- Trạng thái
```

### Trạng thái voucher

```txt
Có thể dùng
Đã dùng
Hết hạn
Không đủ điều kiện
```

---

## 24. Trang đánh giá phim `/reviews/create/:movieId`

API:

```http
POST /reviews
```

### Giao diện

```txt
Tên phim
Poster phim
Rating sao 1–5
Ô nhập nội dung đánh giá
Nút Gửi đánh giá
```

### Validate

```txt
- Phải đăng nhập
- Phải từng mua vé phim này
- Rating bắt buộc
- Nội dung không được để trống
- Nội dung giới hạn số ký tự
```

Payload ví dụ:

```json
{
  "movieId": 123,
  "rating": 5,
  "comment": "Phim rất hay, hình ảnh đẹp và âm thanh tốt."
}
```

---

## 25. Trang đăng ký `/register`

API:

```http
POST /auth/register
```

### Giao diện

```txt
Họ tên
Email
Số điện thoại
Mật khẩu
Nhập lại mật khẩu
Nút Đăng ký
Link Đăng nhập
```

### Validate frontend

```txt
- Họ tên không được để trống
- Email đúng định dạng
- Số điện thoại hợp lệ
- Mật khẩu đủ mạnh
- Mật khẩu nhập lại phải khớp
```

Sau khi đăng ký thành công:

```txt
Chuyển đến trang đăng nhập
```

---

## 26. Trang đăng nhập `/login`

API:

```http
POST /auth/login
```

### Giao diện

```txt
Email hoặc username
Mật khẩu
Ghi nhớ đăng nhập
Nút Đăng nhập
Link Đăng ký
```

Sau khi đăng nhập thành công:

```txt
- Nếu user đang đặt vé: quay lại bước đặt vé trước đó
- Nếu không: chuyển về trang chủ
```

### Token handling

Frontend cần xử lý:

```txt
Lưu access token
Lưu refresh token
Lưu thông tin user
Tự refresh token khi access token hết hạn
Logout khi refresh token hết hạn
```

API:

```http
POST /auth/refresh
POST /auth/logout
```

---

## 27. Trang profile `/profile`

Backend chưa có endpoint profile riêng, nên frontend nên đề xuất bổ sung:

```http
GET /auth/me
PUT /users/me
```

### Giao diện

```txt
Thông tin tài khoản:
- Họ tên
- Email
- Số điện thoại
- Role
- Ngày tạo tài khoản

Liên kết nhanh:
- Vé của tôi
- Voucher của tôi
- Đăng xuất
```

---

## 28. Phân quyền frontend

### Public route

Không cần đăng nhập:

```txt
/
 /movies
 /movies/:id
 /movies/coming-soon
 /movies/search
 /cinemas
 /cinemas/:id
 /showtimes
 /news
 /news/:id
 /login
 /register
```

### User route

Cần đăng nhập:

```txt
/booking/:showtimeId/seats
/booking/:bookingId/combos
/booking/:bookingId/checkout
/payment/result
/my-bookings
/my-bookings/:id
/my-promotions
/reviews/create/:movieId
/profile
```

Nếu chưa đăng nhập mà vào route user:

```txt
Redirect đến /login
Sau khi login thành công thì quay lại trang trước đó
```

---

## 29. State management frontend cần có

```txt
authStore:
- user
- accessToken
- refreshToken
- isAuthenticated
- role

movieStore:
- movies
- selectedMovie
- filters
- searchKeyword

cinemaStore:
- cinemas
- selectedCinema
- city
- lat
- lng

showtimeStore:
- selectedDate
- selectedShowtime
- showtimes

bookingStore:
- selectedSeats
- bookingId
- selectedCombos
- appliedPromotion
- totalPrice

paymentStore:
- paymentMethod
- paymentStatus
- orderCode
- qrCode

uiStore:
- loading
- error
- modal
- toast
```

---

## 30. API service nên chia file

```txt
services/
├── authService.ts
├── movieService.ts
├── newsService.ts
├── cinemaService.ts
├── showtimeService.ts
├── seatService.ts
├── bookingService.ts
├── comboService.ts
├── paymentService.ts
├── reviewService.ts
├── promotionService.ts
```

---

## 31. Mapping API theo từng màn hình

| Màn hình | API |
|---|---|
| Home | `GET /movies`, `GET /movies/coming-soon`, `GET /movies/news`, `GET /cinemas/nearby` |
| Movies | `GET /movies`, `GET /movies/search`, `GET /movies/by-type`, `GET /movies/sort-by-duration` |
| Movie Detail | `GET /movies/{id}`, `GET /showtimes/by-movie`, `GET /showtimes/by-movie/dates` |
| Coming Soon | `GET /movies/coming-soon` |
| News | `GET /movies/news` |
| News Category | `GET /movies/news/category/{category}` |
| News Detail | `GET /movies/news/{id}` |
| Cinemas | `GET /cinemas`, `GET /cinemas/city/{city}`, `GET /cinemas/nearby` |
| Cinema Detail | `GET /cinemas/{id}`, `GET /showtimes/by-cinema` |
| Showtimes | `GET /showtimes/by-movie`, `GET /showtimes/by-cinema` |
| Seat Selection | `GET /seats/showtime/{showtimeId}`, `POST /bookings` |
| Combo | `GET /combos`, `POST /combos/add-to-booking` |
| Checkout | `GET /promotions/saved`, `POST /promotions/apply`, `POST /payments/initiate`, `POST /payments/sepay/create` |
| Payment Result | `GET /payments/sepay/check-status/{orderCode}` |
| Review | `POST /reviews` |
| Login | `POST /auth/login` |
| Register | `POST /auth/register` |
| Logout | `POST /auth/logout` |
| Refresh Token | `POST /auth/refresh` |

---

## 32. Component cần build

```txt
Layout:
- MainLayout
- AuthLayout
- BookingLayout

Common:
- Button
- Input
- Select
- Modal
- Toast
- Loading
- Pagination
- EmptyState
- ErrorState

Movie:
- MovieCard
- MovieGrid
- MovieFilter
- MovieSearchBar
- MovieDetailHeader
- TrailerModal

Cinema:
- CinemaCard
- CinemaList
- CinemaMap
- CityFilter

Showtime:
- DateSelector
- ShowtimeCard
- ShowtimeList

Booking:
- SeatMap
- SeatItem
- BookingSummary
- BookingStepper
- ComboCard
- VoucherBox
- PaymentMethodSelector
- QRPaymentBox

User:
- BookingCard
- TicketQRCode
- PromotionCard
- ReviewForm

News:
- NewsCard
- NewsList
- NewsCategoryTabs
```

---

## 33. Layout flow đặt vé

```txt
------------------------------------------------
HEADER
------------------------------------------------
Stepper:
[1 Chọn ghế] → [2 Combo] → [3 Thanh toán] → [4 Hoàn tất]
------------------------------------------------
Nội dung chính
------------------------------------------------
Sidebar tóm tắt booking
------------------------------------------------
```

---

## 34. UI mẫu trang chọn ghế

```txt
------------------------------------------------
Tên phim: Doraemon Movie
Rạp: Cinema Hub Quận 1
Ngày: 22/06/2026
Giờ: 19:30
Phòng: Room 2
------------------------------------------------

                 MÀN HÌNH

A1 A2 A3 A4 A5 A6 A7 A8
B1 B2 B3 B4 B5 B6 B7 B8
C1 C2 C3 C4 C5 C6 C7 C8

Chú thích:
[Trống] [Đang chọn] [Đã đặt] [VIP] [Couple]

------------------------------------------------
Tóm tắt:
Ghế: A1, A2
Tiền vé: 180.000đ
Tổng: 180.000đ

[Tiếp tục]
------------------------------------------------
```

---

## 35. UI mẫu checkout

```txt
------------------------------------------------
Thanh toán
------------------------------------------------

Thông tin vé:
Phim: Doraemon Movie
Rạp: Cinema Hub Quận 1
Suất: 22/06/2026 - 19:30
Ghế: A1, A2

Combo:
1x Combo Bắp nước lớn

Voucher:
[Nhập mã voucher] [Áp dụng]

Phương thức thanh toán:
( ) VNPay
( ) SePay QR

Tổng tiền:
Vé: 180.000đ
Combo: 75.000đ
Giảm giá: -20.000đ
Tổng thanh toán: 235.000đ

[Thanh toán]
------------------------------------------------
```

---

## 36. Những endpoint nên đề xuất backend bổ sung cho user

Hiện API user còn thiếu một số endpoint quan trọng cho frontend.

Nên bổ sung:

```http
GET /auth/me
GET /bookings/my
GET /bookings/{id}
GET /reviews/movie/{movieId}
GET /movies/{id}/reviews
GET /promotions/public
GET /movies/featured
GET /movies/now-showing
```

### Lý do

```txt
GET /auth/me
Lấy lại thông tin user sau khi reload trang.

GET /bookings/my
Hiển thị trang Vé của tôi.

GET /bookings/{id}
Hiển thị chi tiết vé sau thanh toán.

GET /reviews/movie/{movieId}
Hiển thị review trên trang chi tiết phim.

GET /promotions/public
Hiển thị khuyến mãi ở trang chủ.

GET /movies/featured
Hiển thị banner phim nổi bật.

GET /movies/now-showing
Lấy phim đang chiếu rõ ràng hơn thay vì query status.
```

---

## 37. Checklist frontend sau khi bỏ staff

### Public pages

```txt
[x] Trang chủ
[x] Danh sách phim
[x] Phim sắp chiếu
[x] Tìm kiếm phim
[x] Chi tiết phim
[x] Danh sách rạp
[x] Chi tiết rạp
[x] Lịch chiếu
[x] Tin tức
[x] Tin tức theo danh mục
[x] Chi tiết tin tức
[x] Đăng nhập
[x] Đăng ký
```

### User pages

```txt
[x] Chọn ghế
[x] Tạo booking
[x] Chọn combo
[x] Checkout
[x] Áp dụng voucher
[x] Thanh toán VNPay
[x] Thanh toán SePay QR
[x] Kết quả thanh toán
[x] Vé của tôi
[x] Chi tiết vé
[x] Voucher của tôi
[x] Đánh giá phim
[x] Profile
[x] Logout
```

---

## 38. Thứ tự nên build frontend

Nên làm theo thứ tự này để có flow chạy được sớm:

```txt
1. Layout chính: Header, Footer, routing
2. Auth: Đăng ký, đăng nhập, logout, refresh token
3. Trang Home
4. Danh sách phim
5. Chi tiết phim
6. Danh sách rạp
7. Chi tiết rạp
8. Lịch chiếu
9. Chọn ghế
10. Tạo booking
11. Chọn combo
12. Checkout
13. Thanh toán
14. Kết quả thanh toán
15. Vé của tôi
16. Voucher của tôi
17. Đánh giá phim
18. Tin tức
```

---

## 39. Tóm tắt bản user-only

Frontend sau khi bỏ staff sẽ tập trung vào flow:

```txt
Xem phim
↓
Xem lịch chiếu
↓
Chọn rạp / suất chiếu
↓
Chọn ghế
↓
Chọn combo
↓
Áp dụng voucher
↓
Thanh toán
↓
Nhận vé QR
↓
Đánh giá phim
```

Phần quan trọng nhất cần build kỹ là:

```txt
1. Movie detail
2. Showtime selection
3. Seat selection
4. Checkout
5. Payment result
6. My bookings
```

Đây là bộ trang cốt lõi để user có thể đặt vé hoàn chỉnh từ đầu đến cuối.
