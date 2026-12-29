package staff

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"log/slog"
	"math"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/adminops"
	"cinema-hub-backend-go/internal/booking"
	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/security"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/go-sql-driver/mysql"
	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
)

type fakeStaffRepo struct {
	mu sync.Mutex

	ticketsByToken map[string]*TicketScanTarget
	ticketsByURL   map[string]*TicketScanTarget
	ticketsByPair  map[string]*TicketScanTarget
	tickets        map[int64]*LockedTicket
	bookings       map[int64]*LockedBooking
	detailBooking  map[int64]*int64
	showtimes      map[int64]*ShowtimeCheckInfo
	usersExist     map[int64]bool
	concessions    map[int64]*LockedConcession
	usersByEmail   map[string]int64
	rolesBySlug    map[string]RoleRecord
	userRoles      map[int64][]RoleRecord
	customers      []UserRecord

	lockOrder       []string
	scans           []scanCall
	comboInserts    []comboInsertCall
	onCreateWalkIn  func(email string) (int64, error)
	nextUserID      int64
	nextRoleID      int
	checkedInTicket *int64
	updatedStatus   map[int64]domain.BookingStatus
}

type scanCall struct {
	ticketID int64
	staffID  int64
	action   domain.ScanAction
}

type comboInsertCall struct {
	bookingID    int64
	concessionID int64
	quantity     int
	unitPrice    int64
}

func newFakeStaffRepo() *fakeStaffRepo {
	return &fakeStaffRepo{
		ticketsByToken: make(map[string]*TicketScanTarget),
		ticketsByURL:   make(map[string]*TicketScanTarget),
		ticketsByPair:  make(map[string]*TicketScanTarget),
		tickets:        make(map[int64]*LockedTicket),
		bookings:       make(map[int64]*LockedBooking),
		detailBooking:  make(map[int64]*int64),
		showtimes:      make(map[int64]*ShowtimeCheckInfo),
		usersExist:     make(map[int64]bool),
		concessions:    make(map[int64]*LockedConcession),
		usersByEmail:   make(map[string]int64),
		rolesBySlug:    make(map[string]RoleRecord),
		userRoles:      make(map[int64][]RoleRecord),
		updatedStatus:  make(map[int64]domain.BookingStatus),
		nextUserID:     100,
		nextRoleID:     10,
	}
}

func (f *fakeStaffRepo) FindTicketByQRToken(_ context.Context, tok string) (*TicketScanTarget, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t := f.ticketsByToken[tok]
	if t == nil {
		return nil, nil
	}
	cp := *t
	return &cp, nil
}

func (f *fakeStaffRepo) FindTicketByQRURL(_ context.Context, u string) (*TicketScanTarget, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t := f.ticketsByURL[u]
	if t == nil {
		return nil, nil
	}
	cp := *t
	return &cp, nil
}

func (f *fakeStaffRepo) FindTicketByCodeAndQRToken(_ context.Context, code, tok string) (*TicketScanTarget, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t := f.ticketsByPair[code+"|"+tok]
	if t == nil {
		return nil, nil
	}
	cp := *t
	return &cp, nil
}

func (f *fakeStaffRepo) LockBookingByID(_ context.Context, id int64) (*LockedBooking, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lockOrder = append(f.lockOrder, "booking")
	b := f.bookings[id]
	if b == nil {
		return nil, nil
	}
	cp := *b
	return &cp, nil
}

func (f *fakeStaffRepo) LockTicketByID(_ context.Context, id int64) (*LockedTicket, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lockOrder = append(f.lockOrder, "ticket")
	t := f.tickets[id]
	if t == nil {
		return nil, nil
	}
	cp := *t
	return &cp, nil
}

func (f *fakeStaffRepo) FindBookingDetailBookingID(_ context.Context, detailID int64) (*int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	bid := f.detailBooking[detailID]
	if bid == nil {
		return nil, nil
	}
	v := *bid
	return &v, nil
}

func (f *fakeStaffRepo) FindShowtimeCheckInfo(_ context.Context, showtimeID int64) (*ShowtimeCheckInfo, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	st := f.showtimes[showtimeID]
	if st == nil {
		return nil, nil
	}
	cp := *st
	return &cp, nil
}

func (f *fakeStaffRepo) UserExistsByID(_ context.Context, id int64) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.usersExist[id], nil
}

func (f *fakeStaffRepo) MarkTicketCheckedIn(_ context.Context, ticketID int64, checkedInAt time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	id := ticketID
	f.checkedInTicket = &id
	if t := f.tickets[ticketID]; t != nil {
		yes := true
		t.CheckedIn = &yes
		t.CheckedInAt = &checkedInAt
		t.Status = domain.TicketStatusUsed
	}
	return nil
}

func (f *fakeStaffRepo) UpdateBookingStatus(_ context.Context, bookingID int64, status domain.BookingStatus) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.updatedStatus[bookingID] = status
	if b := f.bookings[bookingID]; b != nil {
		b.Status = status
	}
	return nil
}

func (f *fakeStaffRepo) InsertTicketScan(_ context.Context, ticketID, staffID int64, action domain.ScanAction, _ time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.scans = append(f.scans, scanCall{ticketID: ticketID, staffID: staffID, action: action})
	return nil
}

func (f *fakeStaffRepo) LockConcessionByID(_ context.Context, id int64) (*LockedConcession, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lockOrder = append(f.lockOrder, "concession")
	c := f.concessions[id]
	if c == nil {
		return nil, nil
	}
	cp := *c
	return &cp, nil
}

func (f *fakeStaffRepo) DecrementConcessionStock(_ context.Context, id int64, quantity int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if c := f.concessions[id]; c != nil {
		c.Stock -= quantity
	}
	return nil
}

func (f *fakeStaffRepo) InsertBookingConcession(_ context.Context, bookingID, concessionID int64, quantity int, unitPrice int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.comboInserts = append(f.comboInserts, comboInsertCall{bookingID, concessionID, quantity, unitPrice})
	return nil
}

func (f *fakeStaffRepo) UpdateBookingTotals(_ context.Context, bookingID, subtotalFood, finalAmount int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if b := f.bookings[bookingID]; b != nil {
		sf := subtotalFood
		b.SubtotalFood = &sf
		b.FinalAmount = finalAmount
	}
	return nil
}

func (f *fakeStaffRepo) FailPendingPaymentsByBookingID(_ context.Context, _ int64, _ time.Time) error {
	return nil
}

func (f *fakeStaffRepo) FindUserIDByEmail(_ context.Context, email string) (*int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	id, ok := f.usersByEmail[strings.ToLower(email)]
	if !ok {
		return nil, nil
	}
	cp := id
	return &cp, nil
}

func (f *fakeStaffRepo) FindRoleBySlug(_ context.Context, slug string) (*RoleRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	r, ok := f.rolesBySlug[slug]
	if !ok {
		return nil, nil
	}
	cp := r
	return &cp, nil
}

func (f *fakeStaffRepo) CreateRole(_ context.Context, name, slug string) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.nextRoleID++
	r := RoleRecord{ID: f.nextRoleID, Name: name, Slug: slug}
	f.rolesBySlug[slug] = r
	return r.ID, nil
}

func (f *fakeStaffRepo) CreateWalkInUser(_ context.Context, email, _ string, hash string, _ time.Time) (int64, error) {
	if hash == "" || !strings.HasPrefix(hash, "$2") {
		return 0, errors.New("expected bcrypt hash for walk-in password")
	}
	if f.onCreateWalkIn != nil {
		return f.onCreateWalkIn(email)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	key := strings.ToLower(email)
	if _, exists := f.usersByEmail[key]; exists {
		return 0, &mysql.MySQLError{Number: 1062, Message: "Duplicate entry"}
	}
	f.nextUserID++
	f.usersByEmail[key] = f.nextUserID
	return f.nextUserID, nil
}

func (f *fakeStaffRepo) AssignUserRole(_ context.Context, userID int64, roleID int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.userRoles[userID] = append(f.userRoles[userID], RoleRecord{ID: roleID})
	return nil
}

func (f *fakeStaffRepo) SearchCustomers(_ context.Context, _ string) ([]UserRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]UserRecord, len(f.customers))
	copy(out, f.customers)
	return out, nil
}

type fakeBookingService struct {
	mu                sync.Mutex
	lastCreateUserID  int64
	lastCreateShowID  int64
	lastCreateSeatIDs []int64
	getByIDResp       *booking.BookingResponse
	allResp           []booking.BookingResponse
	updateCalls       []bookingStatusCall
	updateErr         error
}

type bookingStatusCall struct {
	id     int64
	status *domain.BookingStatus
}

func (f *fakeBookingService) GetAllBookings(_ context.Context) ([]booking.BookingResponse, error) {
	return f.allResp, nil
}

func (f *fakeBookingService) GetBookingByID(_ context.Context, id int64) (*booking.BookingResponse, error) {
	if f.getByIDResp != nil {
		return f.getByIDResp, nil
	}
	return &booking.BookingResponse{ID: id, BookingCode: "BK", Status: domain.BookingStatusPending, Tickets: []booking.TicketResponse{}, Combos: []booking.BookingComboItemResponse{}}, nil
}

func (f *fakeBookingService) CreateBooking(_ context.Context, userID, showtimeID int64, seatIDs []int64) (*booking.BookingResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lastCreateUserID = userID
	f.lastCreateShowID = showtimeID
	f.lastCreateSeatIDs = append([]int64(nil), seatIDs...)
	return &booking.BookingResponse{ID: 500, BookingCode: "BK500", UserID: ptrI64(userID), ShowtimeID: ptrI64(showtimeID), Status: domain.BookingStatusPending, Tickets: []booking.TicketResponse{}, Combos: []booking.BookingComboItemResponse{}}, nil
}

func (f *fakeBookingService) UpdateBookingStatusByStaff(_ context.Context, bookingID int64, status *domain.BookingStatus) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.updateCalls = append(f.updateCalls, bookingStatusCall{id: bookingID, status: status})
	return f.updateErr
}

type fakeUserService struct {
	mu             sync.Mutex
	capturedCreate adminops.UserRequest
	getByIDResp    adminops.UserResponse
	getByIDErr     error
	createResp     adminops.UserResponse
	createErr      error
}

func (f *fakeUserService) GetUserByID(_ context.Context, id int64) (adminops.UserResponse, error) {
	if f.getByIDErr != nil {
		return adminops.UserResponse{}, f.getByIDErr
	}
	if f.getByIDResp.ID != 0 {
		return f.getByIDResp, nil
	}
	return adminops.UserResponse{ID: id, Email: "cust@test.com", FullName: "Khach"}, nil
}

func (f *fakeUserService) CreateUser(_ context.Context, req adminops.UserRequest) (adminops.UserResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.capturedCreate = req
	if f.createErr != nil {
		return adminops.UserResponse{}, f.createErr
	}
	if f.createResp.ID != 0 {
		return f.createResp, nil
	}
	role := "ROLE_USER"
	active := true
	return adminops.UserResponse{ID: 88, Email: derefStr(req.Email), FullName: derefStr(req.FullName), IsActive: &active, Role: &role}, nil
}

func ptrI64(v int64) *int64   { return &v }
func ptrBool(v bool) *bool    { return &v }
func ptrStr(v string) *string { return &v }
func derefStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func newQRCodeImage(t *testing.T, content, format string) []byte {
	t.Helper()
	matrix, err := qrcode.NewQRCodeWriter().Encode(content, gozxing.BarcodeFormat_QR_CODE, 256, 256, nil)
	if err != nil {
		t.Fatalf("QR encode: %v", err)
	}
	var buf bytes.Buffer
	switch format {
	case "png":
		err = png.Encode(&buf, matrix)
	case "jpeg":
		err = jpeg.Encode(&buf, matrix, &jpeg.Options{Quality: 95})
	case "gif":
		err = gif.Encode(&buf, matrix, nil)
	default:
		t.Fatalf("unsupported test format %q", format)
	}
	if err != nil {
		t.Fatalf("encode %s: %v", format, err)
	}
	return buf.Bytes()
}

func buildPNGHeaderBomb(width, height uint32) []byte {
	var buf bytes.Buffer
	// PNG signature
	buf.Write([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'})
	// IHDR chunk (length 13)
	writeChunk := func(chunkType string, data []byte) {
		var lenBuf [4]byte
		binary.BigEndian.PutUint32(lenBuf[:], uint32(len(data)))
		buf.Write(lenBuf[:])
		buf.WriteString(chunkType)
		buf.Write(data)
		crc := crc32.NewIEEE()
		_, _ = crc.Write([]byte(chunkType))
		_, _ = crc.Write(data)
		var crcBuf [4]byte
		binary.BigEndian.PutUint32(crcBuf[:], crc.Sum32())
		buf.Write(crcBuf[:])
	}
	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[0:4], width)
	binary.BigEndian.PutUint32(ihdr[4:8], height)
	ihdr[8] = 8 // bit depth
	ihdr[9] = 2 // RGB
	writeChunk("IHDR", ihdr)
	writeChunk("IEND", nil)
	return buf.Bytes()
}

func TestCheckInTicketScenariosAndLockOrdering(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.Local)
	future := now.Add(2 * time.Hour)
	past := now.Add(-2 * time.Hour)
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))

	newFixture := func() (*Service, *fakeStaffRepo, sqlmock.Sqlmock, func()) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock.New: %v", err)
		}
		repo := newFakeStaffRepo()
		repo.usersExist[99] = true
		repo.bookings[10] = &LockedBooking{ID: 10, ShowtimeID: ptrI64(55), Status: domain.BookingStatusPaid, ExpiresAt: future}
		repo.showtimes[55] = &ShowtimeCheckInfo{Status: domain.ShowtimeStatusScheduled, EndTime: &future}
		repo.detailBooking[20] = ptrI64(10)
		repo.tickets[100] = &LockedTicket{
			ID: 100, BookingDetailID: ptrI64(20), TicketCode: "TK-123456",
			QRToken: "secret-token-abc", QRURL: ptrStr("https://cinema.local/checkin?ticketCode=TK-123456&qrToken=secret-token-abc"),
			Status: domain.TicketStatusValid, CheckedIn: ptrBool(false), CreatedAt: &now,
		}
		repo.ticketsByToken["secret-token-abc"] = &TicketScanTarget{TicketID: 100, BookingID: ptrI64(10)}
		repo.ticketsByURL["https://cinema.local/checkin?ticketCode=TK-123456&qrToken=secret-token-abc"] = &TicketScanTarget{TicketID: 100, BookingID: ptrI64(10)}
		repo.ticketsByPair["TK-123456|secret-token-abc"] = &TicketScanTarget{TicketID: 100, BookingID: ptrI64(10)}
		svc := NewService(db, repo, &fakeBookingService{}, &fakeUserService{}, security.NewBCryptEncoder(4), WithNow(func() time.Time { return now }), WithLogger(silent))
		return svc, repo, mock, func() { _ = db.Close() }
	}

	// Happy path: valid qr_token, lock order MUST be booking -> ticket!
	t.Run("valid qr_token locks booking before ticket", func(t *testing.T) {
		svc, repo, mock, done := newFixture()
		defer done()
		mock.ExpectBegin()
		mock.ExpectCommit()

		resp, err := svc.CheckInTicket(context.Background(), "secret-token-abc", 99)
		if err != nil {
			t.Fatalf("CheckInTicket: %v", err)
		}
		if resp.Status != domain.TicketStatusUsed || resp.CheckedIn == nil || !*resp.CheckedIn || resp.CheckedInAt == nil {
			t.Fatalf("unexpected TicketResponse: %+v", resp)
		}
		if !reflect.DeepEqual(repo.lockOrder, []string{"booking", "ticket"}) {
			t.Fatalf("lock order = %v, want [booking ticket]", repo.lockOrder)
		}
		if repo.bookings[10].Status != domain.BookingStatusCheckedIn || len(repo.scans) != 1 || repo.scans[0].action != domain.ScanActionScan {
			t.Fatalf("unexpected state: booking=%+v scans=%+v", repo.bookings[10], repo.scans)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("sqlmock unmet: %v", err)
		}
	})

	// Multi-ticket booking already CHECKED_IN is allowed.
	t.Run("booking already CHECKED_IN succeeds", func(t *testing.T) {
		svc, repo, mock, done := newFixture()
		defer done()
		repo.bookings[10].Status = domain.BookingStatusCheckedIn
		mock.ExpectBegin()
		mock.ExpectCommit()
		if _, err := svc.CheckInTicket(context.Background(), "secret-token-abc", 99); err != nil {
			t.Fatalf("expected second ticket check-in to succeed: %v", err)
		}
	})

	// URL lookup via ticketCode + qrToken (when direct qr_url not stored identically).
	t.Run("URL query ticketCode+qrToken", func(t *testing.T) {
		svc, _, mock, done := newFixture()
		defer done()
		mock.ExpectBegin()
		mock.ExpectCommit()
		if _, err := svc.CheckInTicket(context.Background(), "https://other.local/verify?ticketCode=TK-123456&qrToken=secret-token-abc", 99); err != nil {
			t.Fatalf("URL pair check-in failed: %v", err)
		}
	})

	// URL lookup via qrToken only.
	t.Run("URL query qrToken only", func(t *testing.T) {
		svc, _, mock, done := newFixture()
		defer done()
		mock.ExpectBegin()
		mock.ExpectCommit()
		if _, err := svc.CheckInTicket(context.Background(), "/checkin?qrToken=secret-token-abc", 99); err != nil {
			t.Fatalf("URL qrToken check-in failed: %v", err)
		}
	})

	// SECURITY: rejects guessable raw ticket_code -> 404.
	t.Run("rejects bare ticket_code", func(t *testing.T) {
		svc, repo, _, done := newFixture()
		defer done()
		var nf *domain.ResourceNotFoundException
		if _, err := svc.CheckInTicket(context.Background(), "TK-123456", 99); !errors.As(err, &nf) || nf.Message != "Không tìm thấy vé hợp lệ" {
			t.Fatalf("expected 404 Không tìm thấy vé hợp lệ, got %v", err)
		}
		if len(repo.scans) != 0 {
			t.Fatalf("must not record scan for raw ticket_code")
		}
	})

	// Blank -> 404.
	t.Run("blank value returns 404", func(t *testing.T) {
		svc, _, _, done := newFixture()
		defer done()
		var nf *domain.ResourceNotFoundException
		if _, err := svc.CheckInTicket(context.Background(), "   ", 99); !errors.As(err, &nf) {
			t.Fatalf("expected 404, got %v", err)
		}
	})

	// Negative business cases.
	cases := []struct {
		name    string
		mutate  func(r *fakeStaffRepo)
		wantErr string
		want404 bool
		want409 bool
	}{
		{
			name: "already checked in",
			mutate: func(r *fakeStaffRepo) {
				r.tickets[100].CheckedIn = ptrBool(true)
				t := now.Add(-time.Hour)
				r.tickets[100].CheckedInAt = &t
			},
			wantErr: "Vé đã được check-in trước đó lúc ",
		},
		{
			name:    "ticket status not VALID",
			mutate:  func(r *fakeStaffRepo) { r.tickets[100].Status = domain.TicketStatusCancelled },
			wantErr: "Không thể check-in vé với trạng thái: CANCELLED",
		},
		{
			name: "unlinked booking",
			mutate: func(r *fakeStaffRepo) {
				r.ticketsByToken["secret-token-abc"] = &TicketScanTarget{TicketID: 100, BookingID: nil}
				r.tickets[100].BookingDetailID = nil
			},
			wantErr: "Vé không liên kết với đơn đặt vé hợp lệ",
		},
		{
			name:    "unpaid booking",
			mutate:  func(r *fakeStaffRepo) { r.bookings[10].Status = domain.BookingStatusPending },
			wantErr: "Chỉ có thể check-in đơn đặt vé đã thanh toán",
		},
		{
			name:    "cancelled showtime",
			mutate:  func(r *fakeStaffRepo) { r.showtimes[55].Status = domain.ShowtimeStatusCancelled },
			wantErr: "Không thể check-in vé cho suất chiếu đã bị hủy",
		},
		{
			name:    "ended showtime",
			mutate:  func(r *fakeStaffRepo) { r.showtimes[55].EndTime = &past },
			wantErr: "Không thể check-in vé vì suất chiếu đã kết thúc",
		},
		{
			name:    "missing staff",
			mutate:  func(r *fakeStaffRepo) { delete(r.usersExist, 99) },
			wantErr: "Không tìm thấy nhân viên: 99",
			want404: true,
		},
		{
			name:    "concurrent booking drift",
			mutate:  func(r *fakeStaffRepo) { r.detailBooking[20] = ptrI64(999) },
			wantErr: "Trạng thái vé vừa thay đổi",
			want409: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, repo, mock, done := newFixture()
			defer done()
			tc.mutate(repo)
			mock.ExpectBegin()
			mock.ExpectRollback()

			_, err := svc.CheckInTicket(context.Background(), "secret-token-abc", 99)
			switch {
			case tc.want404:
				var nf *domain.ResourceNotFoundException
				if !errors.As(err, &nf) || !strings.Contains(nf.Message, tc.wantErr) {
					t.Fatalf("expected 404 containing %q, got %v", tc.wantErr, err)
				}
			case tc.want409:
				var cf *domain.ConflictException
				if !errors.As(err, &cf) || !strings.Contains(cf.Message, tc.wantErr) {
					t.Fatalf("expected 409 containing %q, got %v", tc.wantErr, err)
				}
			default:
				var be *domain.BusinessException
				if !errors.As(err, &be) || !strings.Contains(be.Message, tc.wantErr) {
					t.Fatalf("expected 400 containing %q, got %v", tc.wantErr, err)
				}
			}
		})
	}
}

func TestCheckInTicketImageFormatsAndSecurityGuards(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.Local)
	future := now.Add(2 * time.Hour)
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))

	for _, format := range []string{"png", "jpeg", "gif"} {
		t.Run("decodes valid "+format+" QR", func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatalf("sqlmock.New: %v", err)
			}
			defer func() { _ = db.Close() }()
			repo := newFakeStaffRepo()
			repo.usersExist[99] = true
			repo.bookings[10] = &LockedBooking{ID: 10, ShowtimeID: ptrI64(55), Status: domain.BookingStatusPaid, ExpiresAt: future}
			repo.showtimes[55] = &ShowtimeCheckInfo{Status: domain.ShowtimeStatusScheduled, EndTime: &future}
			repo.detailBooking[20] = ptrI64(10)
			repo.tickets[100] = &LockedTicket{ID: 100, BookingDetailID: ptrI64(20), TicketCode: "TK-1", QRToken: "qr-tok-img", Status: domain.TicketStatusValid, CheckedIn: ptrBool(false)}
			repo.ticketsByToken["qr-tok-img"] = &TicketScanTarget{TicketID: 100, BookingID: ptrI64(10)}
			svc := NewService(db, repo, &fakeBookingService{}, &fakeUserService{}, nil, WithNow(func() time.Time { return now }), WithLogger(silent))

			mock.ExpectBegin()
			mock.ExpectCommit()

			imgBytes := newQRCodeImage(t, "qr-tok-img", format)
			resp, err := svc.CheckInTicketImage(context.Background(), imgBytes, 99)
			if err != nil || resp.Status != domain.TicketStatusUsed {
				t.Fatalf("format %s failed: resp=%+v err=%v", format, resp, err)
			}
		})
	}

	var blankPNG bytes.Buffer
	blankImg := image.NewRGBA(image.Rect(0, 0, 128, 128))
	for y := range 128 {
		for x := range 128 {
			blankImg.Set(x, y, color.White)
		}
	}
	if err := png.Encode(&blankPNG, blankImg); err != nil {
		t.Fatalf("encode blank png: %v", err)
	}

	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()
	svc := NewService(db, newFakeStaffRepo(), &fakeBookingService{}, &fakeUserService{}, nil, WithLogger(silent))

	for _, tc := range []struct {
		name string
		data []byte
		want string
	}{
		{"empty bytes", nil, MsgQRImageRequired},
		{"exceeds 5MB", make([]byte, MaxQRImageBytes+1), MsgQRImageTooLarge},
		{"html spoofed as image", []byte("<html>not an image</html>"), MsgQRImageUnsupportedFormat},
		{"corrupt png signature", append([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}, []byte("corrupt")...), MsgQRImageInvalid},
		{"dimension bomb 4097x1", buildPNGHeaderBomb(4097, 1), MsgQRImageDimensionsExceeded},
		{"blank png without QR", blankPNG.Bytes(), MsgQRCodeNotFoundInImage},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var be *domain.BusinessException
			if _, err := svc.CheckInTicketImage(context.Background(), tc.data, 99); !errors.As(err, &be) || be.Message != tc.want {
				t.Fatalf("got %v, want BusinessException(%q)", err, tc.want)
			}
		})
	}
}

func TestWalkInCustomerAndCounterBookingRaceSafe(t *testing.T) {
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()
	mock.MatchExpectationsInOrder(false)

	repo := newFakeStaffRepo()
	bookingSvc := &fakeBookingService{}
	svc := NewService(db, repo, bookingSvc, &fakeUserService{}, security.NewBCryptEncoder(4), WithLogger(silent))

	// Explicit user_id bypasses walk-in creation.
	uid := int64(55)
	sid := int64(10)
	seat1 := int64(1)
	if _, err := svc.CreateCounterBooking(context.Background(), &booking.BookingRequest{UserID: &uid, ShowtimeID: &sid, SeatIDs: []*int64{&seat1}}); err != nil {
		t.Fatalf("CreateCounterBooking explicit user: %v", err)
	}
	if bookingSvc.lastCreateUserID != 55 {
		t.Fatalf("expected explicit user 55, got %d", bookingSvc.lastCreateUserID)
	}

	// Walk-in creation race across 6 goroutines: only 1 succeeds, others catch 1062 & re-query winner ID!
	var createCalls int
	var createMu sync.Mutex
	var winnerID int64 = 777
	repo.onCreateWalkIn = func(email string) (int64, error) {
		createMu.Lock()
		defer createMu.Unlock()
		createCalls++
		if createCalls == 1 {
			repo.mu.Lock()
			repo.usersByEmail[strings.ToLower(email)] = winnerID
			repo.mu.Unlock()
			return winnerID, nil
		}
		return 0, &mysql.MySQLError{Number: 1062, Message: "Duplicate entry"}
	}
	for range 6 {
		mock.ExpectBegin()
		mock.ExpectCommit()
		mock.ExpectRollback()
	}

	var wg sync.WaitGroup
	results := make(chan int64, 6)
	errs := make(chan error, 6)
	for range 6 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id, e := svc.GetOrCreateWalkInCustomer(context.Background())
			if e != nil {
				errs <- e
				return
			}
			results <- id
		}()
	}
	wg.Wait()
	close(results)
	close(errs)
	for e := range errs {
		t.Fatalf("concurrent walk-in error: %v", e)
	}
	for id := range results {
		if id != winnerID {
			t.Fatalf("expected winnerID %d, got %d", winnerID, id)
		}
	}
}

func TestAddComboToBookingLockOrderAndGuards(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.Local)
	future := now.Add(10 * time.Minute)
	past := now.Add(-1 * time.Minute)
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))

	newFixture := func() (*Service, *fakeStaffRepo, sqlmock.Sqlmock, func()) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock.New: %v", err)
		}
		repo := newFakeStaffRepo()
		ticket := int64(90000)
		food := int64(20000)
		repo.bookings[10] = &LockedBooking{ID: 10, Status: domain.BookingStatusPending, SubtotalTicket: &ticket, SubtotalFood: &food, FinalAmount: 110000, ExpiresAt: future}
		repo.concessions[3] = &LockedConcession{ID: 3, Name: "Combo Doi", Price: 79000, Stock: 5, IsActive: ptrBool(true)}
		svc := NewService(db, repo, &fakeBookingService{}, &fakeUserService{}, nil, WithNow(func() time.Time { return now }), WithLogger(silent))
		return svc, repo, mock, func() { _ = db.Close() }
	}

	t.Run("happy path locks booking then concession and uses DB price", func(t *testing.T) {
		svc, repo, mock, done := newFixture()
		defer done()
		mock.ExpectBegin()
		mock.ExpectCommit()

		resp, err := svc.AddComboToBooking(context.Background(), 10, 3, 2)
		if err != nil || resp.ID != 10 {
			t.Fatalf("AddComboToBooking: resp=%+v err=%v", resp, err)
		}
		if !reflect.DeepEqual(repo.lockOrder, []string{"booking", "concession"}) {
			t.Fatalf("lock order = %v, want [booking concession]", repo.lockOrder)
		}
		if repo.concessions[3].Stock != 3 || *repo.bookings[10].SubtotalFood != 178000 || repo.bookings[10].FinalAmount != 268000 {
			t.Fatalf("unexpected totals/stock: conc=%+v booking=%+v", repo.concessions[3], repo.bookings[10])
		}
		if len(repo.comboInserts) != 1 || repo.comboInserts[0].unitPrice != 79000 {
			t.Fatalf("expected authoritative unit_price 79000, got %+v", repo.comboInserts)
		}
	})

	for _, tc := range []struct {
		name    string
		qty     int
		mutate  func(r *fakeStaffRepo)
		wantErr string
		want404 bool
		noTx    bool
	}{
		{name: "qty 0", qty: 0, wantErr: "greater than 0", noTx: true},
		{name: "qty 51", qty: 51, wantErr: "exceeds maximum", noTx: true},
		{name: "missing booking", qty: 1, mutate: func(r *fakeStaffRepo) { delete(r.bookings, 10) }, wantErr: "Booking not found: 10", want404: true},
		{name: "PAID booking", qty: 1, mutate: func(r *fakeStaffRepo) { r.bookings[10].Status = domain.BookingStatusPaid }, wantErr: "pending or confirmed"},
		{name: "expired booking", qty: 1, mutate: func(r *fakeStaffRepo) { r.bookings[10].ExpiresAt = past }, wantErr: "expired booking"},
		{name: "missing combo", qty: 1, mutate: func(r *fakeStaffRepo) { delete(r.concessions, 3) }, wantErr: "Combo not found: 3", want404: true},
		{name: "inactive combo", qty: 1, mutate: func(r *fakeStaffRepo) { r.concessions[3].IsActive = ptrBool(false) }, wantErr: "no longer available"},
		{name: "out of stock", qty: 6, wantErr: "Combo hết hàng"},
		{name: "int64 overflow", qty: 2, mutate: func(r *fakeStaffRepo) { r.concessions[3].Price = math.MaxInt64 }, wantErr: "overflows"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc, repo, mock, done := newFixture()
			defer done()
			if tc.mutate != nil {
				tc.mutate(repo)
			}
			if !tc.noTx {
				mock.ExpectBegin()
				mock.ExpectRollback()
			}
			_, err := svc.AddComboToBooking(context.Background(), 10, 3, tc.qty)
			if tc.want404 {
				var nf *domain.ResourceNotFoundException
				if !errors.As(err, &nf) || !strings.Contains(nf.Message, tc.wantErr) {
					t.Fatalf("expected 404 containing %q, got %v", tc.wantErr, err)
				}
			} else {
				var be *domain.BusinessException
				if !errors.As(err, &be) || !strings.Contains(be.Message, tc.wantErr) {
					t.Fatalf("expected 400 containing %q, got %v", tc.wantErr, err)
				}
			}
		})
	}
}

func TestSearchCustomersAndQuickCreateSanitization(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	repo := newFakeStaffRepo()
	repo.customers = []UserRecord{
		{ID: 1, Email: "cust@test.com", FullName: "Customer", IsActive: ptrBool(true), Roles: []RoleRecord{{ID: 2, Slug: "ROLE_USER"}}},
		{ID: 2, Email: "dual@test.com", FullName: "Dual Staff", IsActive: ptrBool(true), Roles: []RoleRecord{{ID: 2, Slug: "ROLE_USER"}, {ID: 3, Slug: "ROLE_STAFF"}}},
		{ID: 3, Email: "admin@test.com", FullName: "Admin", IsActive: ptrBool(true), Roles: []RoleRecord{{ID: 1, Slug: "ROLE_ADMIN"}}},
	}
	userSvc := &fakeUserService{}
	svc := NewService(db, repo, &fakeBookingService{}, userSvc, security.NewBCryptEncoder(4))

	list, err := svc.SearchCustomers(context.Background(), "")
	if err != nil || len(list) != 1 || list[0].ID != 1 {
		t.Fatalf("SearchCustomers should filter elevated roles, got %+v err=%v", list, err)
	}

	roleID := 1
	active := false
	email := "new@test.com"
	fullName := "Khach Moi"
	blank := "   "
	if _, err := svc.QuickCreateCustomer(context.Background(), adminops.UserRequest{
		Email: &email, FullName: &fullName, Password: &blank, RoleID: &roleID, IsActive: &active,
	}); err != nil {
		t.Fatalf("QuickCreateCustomer: %v", err)
	}
	if userSvc.capturedCreate.RoleID != nil {
		t.Fatalf("expected RoleID stripped to nil, got %v", *userSvc.capturedCreate.RoleID)
	}
	if userSvc.capturedCreate.IsActive == nil || !*userSvc.capturedCreate.IsActive {
		t.Fatalf("expected IsActive forced true")
	}
	if userSvc.capturedCreate.Password == nil || len(*userSvc.capturedCreate.Password) != 36 {
		t.Fatalf("expected generated UUID v4 password, got %v", userSvc.capturedCreate.Password)
	}
}
