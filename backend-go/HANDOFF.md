# HANDOFF — Cinema Hub Spring Boot (`backend/`) → Go (`backend-go/`)

- **Ngày cập nhật:** 2026-12-26
- **Trạng thái hiện tại:** **`READY_WITH_LIMITATIONS`** — đã hoàn thành **10/10 waves** (`0` → `6`), `stopped_early: false`, `0` lỗi Critical / `0` lỗi High còn mở, **`187/187`** route khớp 1-1 với Java + Actuator.
- **Vị trí file này:** `backend-go/HANDOFF.md` (giữ cô lập tuyệt đối — chỉ ghi trong `backend-go/`, không sửa gì bên ngoài).

---

## 1. Bối cảnh & Cô lập Workspace

- **Phương án đã chọn:** **Option 2 (Hybrid)** — workflow đa wave (`deep-investigation` → `plan` → `complex-task-execution` → `final-audit` + vòng sửa lỗi/re-audit có giới hạn) kết hợp runner đối chiếu tự viết `cmd/parity`, giữ nguyên `backend/` làm oracle tham chiếu.
- **Git topology thực tế:** Monorepo dùng **1 `.git` duy nhất** ở root, nhánh **`main`**, HEAD **`c1de452`** (lưu ý: `AGENTS.md` cũ ghi 3 repo riêng trên `master`).
- **Trạng thái `git status -s` ở root:** chỉ `?? backend-go/` — `backend/`, `user-web/`, `admin-web/`, và `.agent-state/` ở root hoàn toàn không bị chỉnh sửa.
- **Ràng buộc an toàn bắt buộc cho phiên tiếp theo:**
  - Không đọc, in, sao chép hoặc commit secret từ `backend/.env`.
  - Không `DROP` / `TRUNCATE` / `ALTER` / mutate database thật `cinema_db` (mọi test live MySQL phải dùng schema cô lập như `cinema_hub_go_test`).
  - Không chạy `git push` trừ khi người dùng yêu cầu rõ.
  - Shell là **Windows PowerShell 5.1**: dùng `;` thay cho `&&` / `||` và kiểm tra `$LASTEXITCODE`.

---

## 2. Kiến trúc & Quy mô `backend-go/`

| Hạng mục | Giá trị đã xác minh trên đĩa |
|---|---|
| Go toolchain | `go1.26.1 windows/amd64`, `gcc 12.1.0` (MinGW-W64, cần cho `-race`) |
| Số packages | **19** (`cmd/server`, `cmd/parity` + **17** packages trong `internal/`) |
| Số file Go | **149** file (**77** file non-test: `36,007` dòng; **72** file `*_test.go`: `21,121` dòng; tổng `57,128` dòng) |
| Route parity | **187/187** route (`/api/v1/...`): **184** từ **38** concrete Java controller + **3** Actuator (`chi.Walk`, 0 missing/extra/duplicate) |
| Database migrations | **5/5** (`V0`–`V4`) copy nguyên bản byte-for-byte (SHA-256) từ `backend/src/main/resources/db/migration/` (**42** `CREATE TABLE`); runner Go dùng bảng riêng `go_schema_migrations` |
| Env keys | **48** key trong `backend-go/.env.example` (đủ **31/31** key từ `backend/.env.example` + **17** key runtime Go) |
| Concurrency & hygiene | `FOR UPDATE`: **50**, `ORDER BY [alias.]id ASC`: **49**, `.AfterCommit(`: **19**, `WithTxDecision(`: **4**, `hmac.Equal`/`ConstantTimeCompare`: **3**, `TODO/FIXME/HACK/t.Skip/Print`: **0** |

### Phân bổ packages (19)

- **Commands (2):** `cmd/server`, `cmd/parity`
- **Platform (9):** `internal/config`, `internal/database`, `internal/domain`, `internal/httpx`, `internal/security`, `internal/cache`, `internal/mail`, `internal/scheduler`, `internal/server`
- **Domains (8):** `internal/auth` (14), `internal/catalog` (27), `internal/admincatalog` (32), `internal/adminvenue` (25), `internal/adminops` (24), `internal/booking` (21), `internal/payment` (26), `internal/staff` (15)

### Tóm tắt kết quả 10 Waves (`workflow-checkpoint.json`)

| Idx | Wave | Routes | Verdict | Crit/High mở | Medium mở | Ghi chú |
|---:|---|---:|---|---:|---:|---|
| 0 | `0` Foundation, Schema, Core, Parity | `3/3` | `READY_WITH_LIMITATIONS` | `0` | `0`* | `M-1, M-2, M-3, L-3` đã đóng ở Wave 2 |
| 1 | `1` Public Catalog (8 ctrls) | `27/27` | `READY_WITH_LIMITATIONS` | `0` | `3` | `M-1` pagination overflow, `M-2` sqlmock gap, `M-3` test gap |
| 2 | `2` Auth, OTP, Google JWKS, 2 Crons | `14/14` | `READY_WITH_LIMITATIONS` | `0` | `2` | `M-W2-1` OTP gap-lock, `M-W2-2` JWKS mutex |
| 3 | `3a` Admin Catalog & Content (6 ctrls) | `32/32` | `READY_WITH_LIMITATIONS` | `0` | `2` | `M-1`, `M-2` test coverage gaps |
| 4 | `3b1` Admin Venue & Scheduling (5 ctrls) | `25/25` | `READY_WITH_LIMITATIONS` | `0` | `0` | Đã sửa 1 Critical (duplicate chi `/admin` mount) + 3 Medium |
| 5 | `3b2` Admin Ops, Pricing, Users (5 ctrls) | `24/24` | `READY_WITH_LIMITATIONS` | `0` | `2` | `F-1` MySQL `1264->400`, `F-2` `full_name=""` |
| 6 | `4` Booking, SSE, Notifications, 3 Crons | `21/21` | `READY_WITH_LIMITATIONS` | `0` | `3`* | `A-3` lock order đã sửa; còn `A-1, A-2, A-4` |
| 7 | `5a` Payments, Refunds, Loyalty (5 ctrls) | `26/26` | `READY_WITH_LIMITATIONS` | `0` | `0` | Repair #1 đóng `H-1, M-1, M-2, M-3`; re-audit sạch |
| 8 | `5b` Staff POS & QR Check-in (4 ctrls) | `15/15` | `READY_WITH_LIMITATIONS` | `0` | `3` | `A-1, A-2` (Java parity quirks), `A-3` sqlmock gap |
| 9 | `6` Global Audit, `-race`, Parity CLI | `184/184` (+3) | `READY_WITH_LIMITATIONS` | `0` | — | Báo cáo tổng hợp `final-audit-report.md` |

*\*Cột "Medium mở" phản ánh trạng thái sau khi trừ các mục đã đóng ở wave sau (xem chi tiết tại `.agent-state/final-audit-report.md §4`).*

### Workflow tái sử dụng

Script: [`workflow/migrate_workflow.py`](workflow/migrate_workflow.py)

- Tham số `Args`: `start_index` (int, mặc định `0`), `end_index` (int, mặc định `len(WAVES)-1`), `max_repairs` (int, mặc định `2`), `resume_exec_ids` (list wave id để bỏ qua Stage A/B và tiếp tục từ Stage C, ví dụ `["5a"]`).
- Lưu tiến trình sau mỗi wave tại [`.agent-state/workflow-checkpoint.json`](.agent-state/workflow-checkpoint.json).

---

## 3. Bằng chứng Kiểm chứng Đã Chạy (Wave 6)

Chạy từ `d:\PTIT-School\LTHDV\cinema_hub\backend-go`:

| Kiểm tra | Lệnh | Kết quả |
|---|---|---|
| Vet | `go vet ./...` | Exit `0` (`2165ms`) |
| Build | `go build ./...` | Exit `0` (`3335ms`) |
| Unit tests | `go test -count=1 ./...` | Exit `0`, **19/19 packages `ok`**, `0` fail, `0` skip (`19088ms`) |
| Full race gate | `.\scripts\verify.ps1 -Race` | Exit `0`, `VET=0 BUILD=0 TEST=0`, **19/19 packages `ok`**, `0` data race (`57676ms`) |
| Route parity | `go test -v -count=1 ./cmd/server -run 'TestRouteParity\|TestParseJavaControllerMappings\|TestProductionRouterComposition'` | `PASS` (`0.922s`), **`187/187`** khớp, các route cấm/Swagger vắng mặt |
| Parity CLI | `go test -v -count=1 ./cmd/parity` + smoke mock binary | `PASS` (`3.393s`); match exit `0`, diff exit `1` (`COOKIE_REDACTION=PASS`, `<REDACTED>`), invalid args exit `2` |
| Static hygiene | Python regex scan trên 77 non-test + 72 test `.go` | `TODO=0`, `SKIP=0`, `PRINT=0`, `backend/.env` reads = `0` |

> **Lưu ý:** Chạy lại `.\scripts\verify.ps1 -Race` bất cứ khi nào sửa code Go. Lưu ý `TestRouteParityAgainstJavaControllers` sẽ fail (không skip) nếu thiếu thư mục anh em `../backend/src/main/java/com/ptit/movie/controller`.

---

## 4. Những thứ ĐÃ / CHƯA kiểm chứng & Cảnh báo quan trọng

1. **MySQL 8 thực tế (`cinebooking_db`):** ĐÃ tạo schema độc lập `cinebooking_db` (giữ nguyên `cinema_db` 43 bảng không chạm), copy config từ `backend/.env` → `backend-go/.env` (53 keys, gitignored, không in secret), chạy thành công **5/5** migrations `V0`–`V4` trong `go_schema_migrations` (`43` bảng), `GET_LOCK`/`RELEASE_LOCK` trả `1/1`, và smoke test live server `:8081` (`health`, `movies`, `genres`, `cinemas`, `combos`, `promotions/public`, `movies/news` → `200`, `loyalty/tiers` → `401`). Chưa chạy integration test ghi dữ liệu đồng thời (concurrent `1213`/`1062` gap-lock, `REPEATABLE READ`).
2. **Cloudinary (`internal/cloudinary` + `POST /api/v1/uploads/image`):** ĐÃ triển khai đầy đủ upload ảnh signed SHA-1 / unsigned preset, kiểm tra magic bytes (JPEG/PNG/GIF/WebP, chặn SVG/HTML, tối đa 5 MB), RBAC (`avatars` cho mọi user đã đăng nhập; `movies`/`actors`/`directors`/`news`/`combos`/`users` chỉ `ADMIN`), fail-closed `503` khi chưa điền key Cloudinary trong `backend-go/.env`. **Chưa điền credential thật (`CLOUDINARY_*` đang trống)** và chưa sửa UI upload ở `admin-web/` / `user-web/`.
3. **PayOS / SePay:** `backend-go/.env` đã copy đủ key thật của PayOS (`PAYOS_API_URL=https://api-merchant.payos.vn`) và SePay (lưu ý `SEPAY_API_URL` từ `backend/.env` đang để `https://sandbox.sepay.vn/userapi/transactions/list` — đổi sang URL production nếu muốn chạy SePay thật). **Chưa phát sinh giao dịch tiền thật.**
4. **Spring Boot oracle JAR cũ:** `backend/build/libs/Movie-0.0.1-SNAPSHOT.jar` build từ `2026-06-11` (>6 tháng cũ hơn `application.properties` `2026-12-17`). **Không được dùng làm oracle** nếu chưa rebuild (`.\gradlew.bat bootJar` trong môi trường cô lập).
5. **Dịch vụ ngoài chưa có key / chưa test thật:** `MAIL_USER_NAME`/`MAIL_APP_PASSWORD`, `GOOGLE_CLIENT_ID`, `PAYMENT_WEBHOOK_SECRET` đang trống trong `backend/.env` (và `backend-go/.env`).
6. **Lỗi lệch contract có sẵn giữa `admin-web` và Java/Go (chỉ ghi nhận, không sửa):** `admin-web/src/admin/apis/cores/staff.apis.ts` đọc `concessionName`/`unitPrice` cho combo trong khi cả Java lẫn Go trả `combo_name`/`price`.
7. **Ngoại lệ `camelCase` chủ đích để khớp Java:** `adminops/dto.go` (`movieId`, `ticketCount`), `auth/dto.go` (`refreshToken` request alias), `payment/dto.go` / `payment/service.go` (`payOsPaymentLink` / `sepayTransaction` raw JSON nội bộ — giữ `omitempty` là **an toàn và khớp Java**, không gây lỗi).
8. **WebP QR:** `POST /staff/checkin/upload` hỗ trợ PNG/JPEG/GIF (chuẩn stdlib), chủ đích không hỗ trợ WebP để tránh kéo thêm `golang.org/x/image`. (Riêng upload Cloudinary hỗ trợ cả WebP.)

---

## 5. Backlog Ưu tiên cho Phiên tiếp theo

1. **Đã hoàn tất đợt sửa lỗi Medium ưu tiên & hygiene (2026-12-26):**
   - ✅ `Wave 2 M-W2-1`: `internal/auth/otp_service.go` — `loadOrCreateLocked` đã đổi sang insert-first/retry `1062` tránh deadlock gap-lock `1213` (đã cập nhật test `sqlmock`).
   - ✅ `Wave 2 M-W2-2`: `internal/auth/google_verifier.go` — đổi sang `sync.RWMutex` + `refreshMu` để warm-cache hit không bị chặn bởi HTTP fetch JWKS (có test concurrency chặn I/O).
   - ✅ `Wave 3B2 F-1`: `internal/httpx/error.go` (map MySQL `1264` → `400`) + `internal/adminops/dto.go` (`decodeIntField` parse `int32`).
   - ✅ `Wave 1 M-1` + `Wave 4 A-5`: `internal/catalog/service.go` & `internal/booking/service.go` — chặn tràn `int64` ở `safePage * safeSize` trả trang/danh sách rỗng.
   - ✅ `Wave 3B2 F-2`: `internal/adminops/service.go` — `CreateUser` trả `400 "Full name is required"` khi thiếu/`null` `full_name`.
   - ✅ `Low / Hygiene`: thêm `maskEmail` cho 5 dòng log `internal/mail/service.go`; bổ sung assertion thực cho `TestCacheMoviesConcurrentReadAndClearRace` (`internal/admincatalog/service_test.go`) và `TestAuthRateLimitTrustProxyMaxBucketsAndConcurrency` (`internal/security/ratelimit_test.go`).
   - *Đã kiểm chứng:* `.\scripts\verify.ps1 -Race` (`VET=0 BUILD=0 TEST=0`, 19/19 packages `ok`, 0 race) & `TestRouteParityAgainstJavaControllers` (`187/187`, `PARITY=0`).
2. **Integration test trên MySQL 8 cô lập:** Tạo schema riêng `cinema_hub_go_test` (không đụng `cinema_db`), chạy migration `V0`–`V4` qua `go_schema_migrations`, xác minh `BIT(1)`, `DATETIME(6)`, `DECIMAL`, `1062`/`1213`/`1451`, `GET_LOCK`/`RELEASE_LOCK` hai session, và các ca `REPEATABLE READ` (`Wave 4 A-1`, `A-2`).
3. **Live Parity Diff với Spring Boot mới:** Rebuild Java oracle ở môi trường cô lập, chạy Java `:8080` + Go `:8081` trên cùng bản copy dữ liệu test, chạy `go run ./cmd/parity --base-a http://localhost:8080/api/v1 --base-b http://localhost:8081/api/v1 --suite ...`.
4. **Kiểm thử tích hợp ngoài & E2E FE:** SMTP STARTTLS thật, Google JWKS thật, PayOS/SePay sandbox, và chạy thử `user-web` / `admin-web` trỏ vào Go backend (xử lý hoặc ghi nhận lệch `staff.apis.ts` nếu sửa FE).
5. **Khoảng trống `sqlmock` & `Low` còn lại:** Bổ sung `sqlmock` cho `catalog` (26 methods), `booking` (~35/45 methods), `staff` (9/21 methods), và xem xét giữ nguyên `PayOsPaymentLinkResponse` / `SePayTransaction` (`internal/payment/dto.go`) vì đang khớp raw JSON Java.

---

## 6. Lệnh Khởi động nhanh cho Phiên mới

```powershell
Set-Location 'd:\PTIT-School\LTHDV\cinema_hub\backend-go'

# 1. Xác nhận baseline cô lập
git -C 'd:\PTIT-School\LTHDV\cinema_hub' status -s

# 2. Chạy cổng kiểm chứng đầy đủ (gồm race detector)
.\scripts\verify.ps1 -Race

# 3. Chạy server (sau khi đã cấu hình backend-go/.env trỏ vào DB test cô lập)
go run ./cmd/server

# 4. Chạy đối chiếu parity giữa 2 server
go run ./cmd/parity --base-a http://localhost:8080/api/v1 --base-b http://localhost:8081/api/v1 --path /actuator/health
```

---

## 7. Tài liệu Tham chiếu

- Hướng dẫn vận hành & kiến trúc: [README.md](README.md)
- Báo cáo audit tổng thể (187 route + đầy đủ findings): [`.agent-state/final-audit-report.md`](.agent-state/final-audit-report.md)
- Audit Wave 6: [`.agent-state/wave-6-audit.md`](.agent-state/wave-6-audit.md)
- Tiến độ & quyết định kỹ thuật: [`.agent-state/progress.md`](.agent-state/progress.md), [`.agent-state/decisions.md`](.agent-state/decisions.md), [`.agent-state/verification.md`](.agent-state/verification.md), [`.agent-state/workflow-checkpoint.json`](.agent-state/workflow-checkpoint.json)
- Báo cáo từng wave: `.agent-state/wave-{0,1,2,3a,3b1,3b2,4,5a,5b,6}-{investigation,plan,verification,audit}.md`
- Artifact hội thoại: [backend-go-migration-plan.md](file:///C:/Users/DELL/.gemini/antigravity/brain/89ec3c86-63aa-457b-8d41-1059a8d475ba/backend-go-migration-plan.md), [walkthrough.md](file:///C:/Users/DELL/.gemini/antigravity/brain/89ec3c86-63aa-457b-8d41-1059a8d475ba/walkthrough.md)
