package adminvenue

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/cache"
	"cinema-hub-backend-go/internal/catalog"
	"cinema-hub-backend-go/internal/domain"

	"github.com/DATA-DOG/go-sqlmock"
)

type fakeCatalogReader struct {
	cinemas  []catalog.CinemaResponse
	cinema   *catalog.CinemaResponse
	showtime *catalog.ShowtimeResponse
	err      error
}

func (f *fakeCatalogReader) GetAllCinemas(context.Context) ([]catalog.CinemaResponse, error) {
	return f.cinemas, f.err
}
func (f *fakeCatalogReader) GetCinemaByID(context.Context, int64) (catalog.CinemaResponse, error) {
	if f.err != nil {
		return catalog.CinemaResponse{}, f.err
	}
	if f.cinema == nil {
		return catalog.CinemaResponse{}, domain.NewResourceNotFoundException("Cinema not found: 99")
	}
	return *f.cinema, nil
}
func (f *fakeCatalogReader) GetCinemasByCity(context.Context, string) ([]catalog.CinemaResponse, error) {
	return f.cinemas, f.err
}
func (f *fakeCatalogReader) GetShowtimeByID(context.Context, int64) (catalog.ShowtimeResponse, error) {
	if f.err != nil {
		return catalog.ShowtimeResponse{}, f.err
	}
	if f.showtime == nil {
		return catalog.ShowtimeResponse{}, domain.NewResourceNotFoundException("Showtime not found: 99")
	}
	return *f.showtime, nil
}

type fakeCatalogLookup struct {
	roomCount int
	showtime  *catalog.ShowtimeRecord
	err       error
}

func (f *fakeCatalogLookup) CountRoomsForCinema(context.Context, int64) (int, error) {
	return f.roomCount, f.err
}
func (f *fakeCatalogLookup) GetShowtimeByID(context.Context, int64) (*catalog.ShowtimeRecord, error) {
	return f.showtime, f.err
}

type stubRepo struct {
	Repository
	mu sync.Mutex

	cinemaForUpdate   *CinemaRecord
	roomByID          *RoomRecord
	lockedRooms       map[int64]RoomRecord
	seatCountRoom     int64
	seatCountCinema   int64
	blockingShowtimes []domain.ShowtimeDeleteConstraint
	blockingTickets   []domain.TicketDeleteConstraint
	softDeleteCalls   []string
	roomLockCalls     []string
	lockRoomsCalls    [][]int64

	peekSeatFound  bool
	peekSeatRoomID *int64
	seatForUpdate  *SeatRecord
	seatMoveSeq    []*int64
	seatDup        bool
	seatType       *SeatTypeRecord
	seatHeldBooked bool
	createdSeat    SeatRecord
	updatedSeat    SeatRecord

	movieInfo           *MovieScheduleInfo
	peekShowtimeFound   bool
	peekShowtimeRoomID  int64
	showtimeForUpdate   *ShowtimeWriteRecord
	showtimeMoveSeq     []int64
	overlapExists       bool
	hasBookings         bool
	initSeats           []SeatInitRow
	insertedShowSeats   []ShowtimeSeatInsert
	priceRows           []ShowtimeSeatPriceRow
	updatedSeatPrices   map[int64]int64
	surcharge           int64
	surchargeCalls      int
	updatedShowtime     ShowtimeWriteRecord
	createdShowtime     ShowtimeWriteRecord
	deletedShowtimeStep []string
}

func (s *stubRepo) GetCinemaByIDForUpdate(context.Context, int64) (*CinemaRecord, error) {
	s.roomLockCalls = append(s.roomLockCalls, "lock_cinema")
	return s.cinemaForUpdate, nil
}
func (s *stubRepo) CreateCinema(context.Context, CinemaRecord) (int64, error) { return 11, nil }
func (s *stubRepo) UpdateCinema(context.Context, CinemaRecord) error          { return nil }
func (s *stubRepo) LockRoomIDsByCinema(context.Context, int64) ([]int64, error) {
	s.softDeleteCalls = append(s.softDeleteCalls, "lock_rooms")
	return []int64{1, 2}, nil
}
func (s *stubRepo) SoftDeleteSeatsByCinema(context.Context, int64, time.Time) error {
	s.softDeleteCalls = append(s.softDeleteCalls, "seats")
	return nil
}
func (s *stubRepo) SoftDeleteRoomsByCinema(context.Context, int64, time.Time) error {
	s.softDeleteCalls = append(s.softDeleteCalls, "rooms")
	return nil
}
func (s *stubRepo) SoftDeleteCinema(context.Context, int64, time.Time) error {
	s.softDeleteCalls = append(s.softDeleteCalls, "cinema")
	return nil
}

func (s *stubRepo) GetRoomByID(context.Context, int64) (*RoomRecord, error) {
	s.roomLockCalls = append(s.roomLockCalls, "get_room")
	return s.roomByID, nil
}
func (s *stubRepo) GetRoomByIDForUpdate(_ context.Context, id int64) (*RoomRecord, error) {
	s.roomLockCalls = append(s.roomLockCalls, "lock_room")
	if s.lockedRooms != nil {
		if r, ok := s.lockedRooms[id]; ok {
			rc := r
			return &rc, nil
		}
		return nil, nil
	}
	return s.roomByID, nil
}
func (s *stubRepo) LockRoomsByIDs(_ context.Context, ids []int64) (map[int64]RoomRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	copied := append([]int64(nil), ids...)
	s.lockRoomsCalls = append(s.lockRoomsCalls, copied)
	out := make(map[int64]RoomRecord, len(ids))
	for _, id := range ids {
		if r, ok := s.lockedRooms[id]; ok {
			out[id] = r
		}
	}
	return out, nil
}
func (s *stubRepo) CountSeatsByRoom(context.Context, int64) (int64, error) {
	return s.seatCountRoom, nil
}
func (s *stubRepo) CountSeatsByCinema(context.Context, int64) (int64, error) {
	return s.seatCountCinema, nil
}
func (s *stubRepo) CreateRoom(context.Context, RoomRecord) (int64, error) {
	s.roomLockCalls = append(s.roomLockCalls, "create_room")
	return 21, nil
}
func (s *stubRepo) UpdateRoom(context.Context, RoomRecord) error {
	s.roomLockCalls = append(s.roomLockCalls, "update_room")
	return nil
}
func (s *stubRepo) SoftDeleteSeatsByRoom(context.Context, int64, time.Time) error {
	s.softDeleteCalls = append(s.softDeleteCalls, "seats")
	return nil
}
func (s *stubRepo) SoftDeleteRoom(context.Context, int64, time.Time) error {
	s.softDeleteCalls = append(s.softDeleteCalls, "room")
	return nil
}
func (s *stubRepo) ListBlockingShowtimesByRoom(context.Context, int64, time.Time) ([]domain.ShowtimeDeleteConstraint, error) {
	return s.blockingShowtimes, nil
}
func (s *stubRepo) ListBlockingShowtimesByCinema(context.Context, int64, time.Time) ([]domain.ShowtimeDeleteConstraint, error) {
	return s.blockingShowtimes, nil
}
func (s *stubRepo) ListBlockingTicketsByRoom(context.Context, int64) ([]domain.TicketDeleteConstraint, error) {
	return s.blockingTickets, nil
}
func (s *stubRepo) ListBlockingTicketsByCinema(context.Context, int64) ([]domain.TicketDeleteConstraint, error) {
	return s.blockingTickets, nil
}

func (s *stubRepo) PeekSeatRoomID(context.Context, int64) (bool, *int64, error) {
	return s.peekSeatFound, s.peekSeatRoomID, nil
}
func (s *stubRepo) GetSeatByIDForUpdate(context.Context, int64) (*SeatRecord, error) {
	if s.seatForUpdate == nil {
		return nil, nil
	}
	cp := *s.seatForUpdate
	if len(s.seatMoveSeq) > 0 {
		next := s.seatMoveSeq[0]
		s.seatMoveSeq = s.seatMoveSeq[1:]
		cp.RoomID = next
	}
	return &cp, nil
}
func (s *stubRepo) ExistsSeatDuplicate(context.Context, int64, string, int) (bool, error) {
	return s.seatDup, nil
}
func (s *stubRepo) ExistsSeatDuplicateExclID(context.Context, int64, string, int, int64) (bool, error) {
	return s.seatDup, nil
}
func (s *stubRepo) HasHeldOrBookedShowtimeSeat(context.Context, int64) (bool, error) {
	return s.seatHeldBooked, nil
}
func (s *stubRepo) CreateSeat(_ context.Context, rec SeatRecord) (int64, error) {
	s.createdSeat = rec
	return 31, nil
}
func (s *stubRepo) UpdateSeat(_ context.Context, rec SeatRecord) error {
	s.updatedSeat = rec
	return nil
}
func (s *stubRepo) SoftDeleteSeat(context.Context, int64, time.Time) error { return nil }
func (s *stubRepo) GetSeatTypeByName(_ context.Context, name string) (*SeatTypeRecord, error) {
	if s.seatType != nil && s.seatType.Name == name {
		return s.seatType, nil
	}
	return nil, nil
}

func (s *stubRepo) GetMovieScheduleInfo(context.Context, int64) (*MovieScheduleInfo, error) {
	return s.movieInfo, nil
}
func (s *stubRepo) PeekShowtimeRoomID(context.Context, int64) (bool, int64, error) {
	return s.peekShowtimeFound, s.peekShowtimeRoomID, nil
}
func (s *stubRepo) GetShowtimeForUpdate(context.Context, int64) (*ShowtimeWriteRecord, error) {
	if s.showtimeForUpdate == nil {
		return nil, nil
	}
	cp := *s.showtimeForUpdate
	if len(s.showtimeMoveSeq) > 0 {
		cp.RoomID = s.showtimeMoveSeq[0]
		s.showtimeMoveSeq = s.showtimeMoveSeq[1:]
	}
	return &cp, nil
}
func (s *stubRepo) ExistsShowtimeOverlap(context.Context, int64, time.Time, time.Time) (bool, error) {
	return s.overlapExists, nil
}
func (s *stubRepo) ExistsShowtimeOverlapExclID(context.Context, int64, int64, time.Time, time.Time) (bool, error) {
	return s.overlapExists, nil
}
func (s *stubRepo) HasBookingsForShowtime(context.Context, int64) (bool, error) {
	return s.hasBookings, nil
}
func (s *stubRepo) CreateShowtime(_ context.Context, rec ShowtimeWriteRecord) (int64, error) {
	s.createdShowtime = rec
	return 41, nil
}
func (s *stubRepo) ListSeatsForShowtimeInit(context.Context, int64) ([]SeatInitRow, error) {
	return s.initSeats, nil
}
func (s *stubRepo) InsertShowtimeSeats(_ context.Context, rows []ShowtimeSeatInsert) error {
	s.insertedShowSeats = append([]ShowtimeSeatInsert(nil), rows...)
	return nil
}
func (s *stubRepo) UpdateShowtime(_ context.Context, rec ShowtimeWriteRecord) error {
	s.updatedShowtime = rec
	return nil
}
func (s *stubRepo) ListShowtimeSeatPrices(context.Context, int64) ([]ShowtimeSeatPriceRow, error) {
	return s.priceRows, nil
}
func (s *stubRepo) UpdateShowtimeSeatPrice(_ context.Context, id, price int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.updatedSeatPrices == nil {
		s.updatedSeatPrices = make(map[int64]int64)
	}
	s.updatedSeatPrices[id] = price
	return nil
}
func (s *stubRepo) DeleteShowtimeSeatsByShowtime(context.Context, int64) error {
	s.deletedShowtimeStep = append(s.deletedShowtimeStep, "showtime_seats")
	return nil
}
func (s *stubRepo) DeleteShowtime(context.Context, int64) error {
	s.deletedShowtimeStep = append(s.deletedShowtimeStep, "showtime")
	return nil
}
func (s *stubRepo) FindPriceSurcharge(context.Context, domain.PriceDayType, domain.TimeSlot, int64, string) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.surchargeCalls++
	return s.surcharge, nil
}

func newTxDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock, func()) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	return db, mock, func() { _ = db.Close() }
}

func seedCaches(cm *cache.Manager) {
	cm.Set(cache.CacheMovies, "m1", "keep")
	cm.Set(cache.CacheShowtimes, "s1", "clear")
	cm.Set(cache.CacheSeatMap, "sm1", "clear")
}

func assertCacheState(t *testing.T, cm *cache.Manager, wantMovies, wantShowtimes, wantSeatMap bool) {
	t.Helper()
	_, m := cm.Get(cache.CacheMovies, "m1")
	_, s := cm.Get(cache.CacheShowtimes, "s1")
	_, sm := cm.Get(cache.CacheSeatMap, "sm1")
	if m != wantMovies || s != wantShowtimes || sm != wantSeatMap {
		t.Fatalf("cache present (movies=%v, showtimes=%v, seatMap=%v), want (%v, %v, %v)",
			m, s, sm, wantMovies, wantShowtimes, wantSeatMap)
	}
}

func TestCinemaCreateAndDeleteBlockedVsSuccess(t *testing.T) {
	db, mock, cleanup := newTxDB(t)
	defer cleanup()
	cm := cache.NewManager()
	seedCaches(cm)
	name := "Galaxy"
	repo := &stubRepo{
		cinemaForUpdate:   &CinemaRecord{ID: 5, Name: &name},
		seatCountCinema:   20,
		blockingShowtimes: []domain.ShowtimeDeleteConstraint{{RoomName: "R1", MovieTitle: "M", StartTime: "2026-06-21T10:00:00", Status: "SCHEDULED"}},
	}
	svc := NewService(db, repo, &fakeCatalogReader{}, &fakeCatalogLookup{roomCount: 2}, cm)

	// Blocked delete -> rollback, caches untouched
	mock.ExpectBegin()
	mock.ExpectRollback()
	err := svc.DeleteCinema(context.Background(), 5)
	var blocked *domain.SoftDeleteBlockedException
	if !errors.As(err, &blocked) || blocked.Message != msgCinemaDeleteBlocked || blocked.Preview.TargetType != "CINEMA" || blocked.Preview.RoomCount != 2 {
		t.Fatalf("expected SoftDeleteBlockedException, got %v", err)
	}
	assertCacheState(t, cm, true, true, true)

	// Unblocked delete -> cascade seats->rooms->cinema, commit clears showtimes+seatMap, keeps movies
	repo.blockingShowtimes = nil
	mock.ExpectBegin()
	mock.ExpectCommit()
	if err := svc.DeleteCinema(context.Background(), 5); err != nil {
		t.Fatalf("DeleteCinema unblocked: %v", err)
	}
	if len(repo.softDeleteCalls) < 4 || repo.softDeleteCalls[len(repo.softDeleteCalls)-3] != "seats" || repo.softDeleteCalls[len(repo.softDeleteCalls)-2] != "rooms" || repo.softDeleteCalls[len(repo.softDeleteCalls)-1] != "cinema" {
		t.Fatalf("unexpected cascade order: %v", repo.softDeleteCalls)
	}
	assertCacheState(t, cm, true, false, false)

	// Create defaults is_active=true when omitted
	mock.ExpectBegin()
	mock.ExpectCommit()
	created, err := svc.CreateCinema(context.Background(), CinemaRequest{Name: &name})
	if err != nil || created.IsActive == nil || !*created.IsActive || created.RoomCount != 0 {
		t.Fatalf("CreateCinema = (%+v, %v)", created, err)
	}
}

func TestRoomUpdateCapacityAndDeleteBlocked(t *testing.T) {
	db, mock, cleanup := newTxDB(t)
	defer cleanup()
	cm := cache.NewManager()
	seedCaches(cm)
	cid := int64(1)
	inactive := false
	smallCap := 5
	validCap := 20
	cname := "CGV"
	repo := &stubRepo{
		cinemaForUpdate: &CinemaRecord{ID: 1, Name: &cname},
		lockedRooms:     map[int64]RoomRecord{2: {ID: 2, CinemaID: &cid, Name: "R2", RoomType: "2D", Capacity: 10}},
		roomByID:        &RoomRecord{ID: 2, CinemaID: &cid, Name: "R2", RoomType: "2D", Capacity: 10},
		seatCountRoom:   8,
	}
	svc := NewService(db, repo, &fakeCatalogReader{}, &fakeCatalogLookup{}, cm)

	// CreateRoom locks cinema row BEFORE insert
	mock.ExpectBegin()
	mock.ExpectCommit()
	created, err := svc.CreateRoom(context.Background(), RoomRequest{
		CinemaID: &cid, Name: "R3", RoomType: "2D", Capacity: &validCap, IsActive: &inactive,
	})
	if err != nil || created.ID != 21 {
		t.Fatalf("CreateRoom = (%+v, %v)", created, err)
	}
	if len(repo.roomLockCalls) != 2 || repo.roomLockCalls[0] != "lock_cinema" || repo.roomLockCalls[1] != "create_room" {
		t.Fatalf("CreateRoom lock order = %v, want [lock_cinema create_room]", repo.roomLockCalls)
	}

	// CreateRoom with missing/soft-deleted cinema returns 404 and leaves cache intact
	seedCaches(cm)
	repo.cinemaForUpdate = nil
	repo.roomLockCalls = nil
	mock.ExpectBegin()
	mock.ExpectRollback()
	_, err = svc.CreateRoom(context.Background(), RoomRequest{
		CinemaID: &cid, Name: "R4", RoomType: "2D", Capacity: &validCap, IsActive: &inactive,
	})
	var notFound *domain.ResourceNotFoundException
	if !errors.As(err, &notFound) || notFound.Message != "Cinema not found: 1" {
		t.Fatalf("CreateRoom missing cinema = %v", err)
	}
	assertCacheState(t, cm, true, true, true)

	// UpdateRoom checks room existence first (404 precedence when both room and cinema are missing)
	repo.roomByID = nil
	repo.roomLockCalls = nil
	_, err = svc.UpdateRoom(context.Background(), 99, RoomRequest{
		CinemaID: &cid, Name: "R99", RoomType: "2D", Capacity: &validCap, IsActive: &inactive,
	})
	if !errors.As(err, &notFound) || notFound.Message != "Room not found: 99" {
		t.Fatalf("UpdateRoom missing room = %v", err)
	}

	// UpdateRoom locks cinema strictly BEFORE room (cinemas -> rooms hierarchy)
	repo.roomByID = &RoomRecord{ID: 2, CinemaID: &cid, Name: "R2", RoomType: "2D", Capacity: 10}
	repo.cinemaForUpdate = &CinemaRecord{ID: 1, Name: &cname}
	repo.roomLockCalls = nil
	mock.ExpectBegin()
	mock.ExpectRollback()
	_, err = svc.UpdateRoom(context.Background(), 2, RoomRequest{
		CinemaID: &cid, Name: "R2", RoomType: "2D", Capacity: &smallCap, IsActive: &inactive,
	})
	var biz *domain.BusinessException
	if !errors.As(err, &biz) || biz.Message != "Room capacity (5) cannot be less than existing seat count (8)" {
		t.Fatalf("expected capacity shrink error, got %v", err)
	}
	if len(repo.roomLockCalls) != 3 || repo.roomLockCalls[0] != "get_room" || repo.roomLockCalls[1] != "lock_cinema" || repo.roomLockCalls[2] != "lock_room" {
		t.Fatalf("UpdateRoom lock order = %v, want [get_room lock_cinema lock_room]", repo.roomLockCalls)
	}
	assertCacheState(t, cm, true, true, true)

	// UpdateRoom with soft-deleted target cinema returns 404 without mutating room or clearing cache
	repo.cinemaForUpdate = nil
	repo.roomLockCalls = nil
	mock.ExpectBegin()
	mock.ExpectRollback()
	_, err = svc.UpdateRoom(context.Background(), 2, RoomRequest{
		CinemaID: &cid, Name: "R2", RoomType: "2D", Capacity: &validCap, IsActive: &inactive,
	})
	if !errors.As(err, &notFound) || notFound.Message != "Cinema not found: 1" {
		t.Fatalf("UpdateRoom soft-deleted cinema = %v", err)
	}
	assertCacheState(t, cm, true, true, true)

	// Delete blocked -> 409 SOFT_DELETE_BLOCKED with room_count=1
	repo.blockingTickets = []domain.TicketDeleteConstraint{{TicketCode: "TK-1", Status: "VALID"}}
	mock.ExpectBegin()
	mock.ExpectRollback()
	err = svc.DeleteRoom(context.Background(), 2)
	var blocked *domain.SoftDeleteBlockedException
	if !errors.As(err, &blocked) || blocked.Message != msgRoomDeleteBlocked || blocked.Preview.TargetType != "ROOM" || blocked.Preview.RoomCount != 1 {
		t.Fatalf("expected room SoftDeleteBlockedException, got %v", err)
	}
	assertCacheState(t, cm, true, true, true)
}

func TestSeatNormalizationUniquenessCapacityDeleteAndRetry(t *testing.T) {
	db, mock, cleanup := newTxDB(t)
	defer cleanup()
	cm := cache.NewManager()
	seedCaches(cm)
	r1, r2 := int64(1), int64(2)
	rowRaw := "  a "
	num := 1
	normal := "normal"
	repo := &stubRepo{
		lockedRooms: map[int64]RoomRecord{
			1: {ID: 1, Name: "R1", RoomType: "2D", Capacity: 10},
			2: {ID: 2, Name: "R2", RoomType: "2D", Capacity: 1},
		},
		seatType:      &SeatTypeRecord{ID: 1, Name: "STANDARD", ExtraPrice: 0},
		seatCountRoom: 0,
	}
	svc := NewService(db, repo, &fakeCatalogReader{}, &fakeCatalogLookup{}, cm)

	// NORMAL -> STANDARD, row trimmed+uppercased, is_active defaults true, only seatMap cleared
	mock.ExpectBegin()
	mock.ExpectCommit()
	created, err := svc.CreateSeat(context.Background(), SeatRequest{
		RoomID: &r1, Row: &rowRaw, SeatNumber: &num, SeatType: &normal,
	})
	if err != nil || created.Row != "A" || *created.SeatType != "STANDARD" || !*created.IsActive {
		t.Fatalf("CreateSeat = (%+v, %v)", created, err)
	}
	assertCacheState(t, cm, true, true, false)

	// Missing seat type preserves raw input in 404 message
	missing := "ReClInEr"
	mock.ExpectBegin()
	mock.ExpectRollback()
	_, err = svc.CreateSeat(context.Background(), SeatRequest{RoomID: &r1, SeatType: &missing})
	var notFound *domain.ResourceNotFoundException
	if !errors.As(err, &notFound) || notFound.Message != "Seat type not found: ReClInEr" {
		t.Fatalf("expected raw seat type 404, got %v", err)
	}

	// Duplicate -> 409
	repo.seatDup = true
	mock.ExpectBegin()
	mock.ExpectRollback()
	_, err = svc.CreateSeat(context.Background(), SeatRequest{RoomID: &r1, Row: &rowRaw, SeatNumber: &num})
	var conflict *domain.ConflictException
	if !errors.As(err, &conflict) || conflict.Message != "Seat A1 already exists in this room" {
		t.Fatalf("expected duplicate conflict, got %v", err)
	}
	repo.seatDup = false

	// UpdateSeat moving room locks sorted IDs [1, 2] and enforces capacity message verbatim
	repo.peekSeatFound = true
	repo.peekSeatRoomID = &r1
	repo.seatForUpdate = &SeatRecord{ID: 7, RoomID: &r1, Row: &rowRaw, SeatNumber: &num}
	repo.seatCountRoom = 1
	mock.ExpectBegin()
	mock.ExpectRollback()
	_, err = svc.UpdateSeat(context.Background(), 7, SeatRequest{RoomID: &r2})
	var biz *domain.BusinessException
	if !errors.As(err, &biz) || biz.Message != "Cannot create seat because room capacity is 1 and the room already has 1 seats" {
		t.Fatalf("expected exact capacity message on update, got %v", err)
	}
	lastLocks := repo.lockRoomsCalls[len(repo.lockRoomsCalls)-1]
	if len(lastLocks) != 2 || lastLocks[0] != 1 || lastLocks[1] != 2 {
		t.Fatalf("expected sorted room lock [1,2], got %v", lastLocks)
	}

	// DeleteSeat blocked by HELD/BOOKED -> 400 BusinessException (NOT 409)
	repo.seatHeldBooked = true
	mock.ExpectBegin()
	mock.ExpectRollback()
	err = svc.DeleteSeat(context.Background(), 7)
	if !errors.As(err, &biz) || biz.Message != msgSeatDeleteBlocked {
		t.Fatalf("expected 400 BusinessException on delete seat, got %T %v", err, err)
	}

	// Concurrent room-move retry exhaustion -> 409
	repo.seatHeldBooked = false
	repo.seatMoveSeq = []*int64{&r2, &r2, &r2}
	for i := 0; i <= maxLockRetries; i++ {
		mock.ExpectBegin()
		mock.ExpectRollback()
	}
	err = svc.DeleteSeat(context.Background(), 7)
	if !errors.As(err, &conflict) || conflict.Message != msgConcurrentRoomMoveRetry {
		t.Fatalf("expected retry exhaustion 409, got %v", err)
	}
}

func TestShowtimeCreateUpdateDeleteAndMemoizedPricing(t *testing.T) {
	db, mock, cleanup := newTxDB(t)
	defer cleanup()
	cm := cache.NewManager()
	seedCaches(cm)

	now := time.Date(2026, 6, 20, 10, 0, 0, 0, time.UTC) // Saturday UTC
	dur := 120
	rel, endDate := "2026-06-01", "2026-06-30"
	movieID, roomID := int64(1), int64(2)
	vipTypeID := int64(2)
	start := LocalDateTime{Time: time.Date(2026, 6, 20, 19, 0, 0, 0, time.Local)} // Sat 19:00 wall-clock
	base := WholeVND(80000)

	repo := &stubRepo{
		movieInfo:   &MovieScheduleInfo{ID: 1, Title: "Dune", DurationMinutes: &dur, ReleaseDate: &rel, EndDate: &endDate},
		lockedRooms: map[int64]RoomRecord{2: {ID: 2, Name: "IMAX 1", RoomType: "IMAX", Capacity: 50}},
		initSeats: []SeatInitRow{
			{SeatID: 1, SeatTypeID: &vipTypeID, ExtraPrice: 15000},
			{SeatID: 2, SeatTypeID: &vipTypeID, ExtraPrice: 15000},
		},
		surcharge: 25000,
	}
	lookup := &fakeCatalogLookup{
		showtime: &catalog.ShowtimeRecord{
			ID: 41, MovieID: 1, RoomID: 2, RoomName: "IMAX 1", CinemaID: 1, CinemaName: "CGV",
			CinemaAddress: "Addr", StartTime: start.Time, EndTime: start.Time.Add(2 * time.Hour), BasePrice: 80000,
		},
	}
	svc := NewService(db, repo, &fakeCatalogReader{}, lookup, cm, WithClock(func() time.Time { return now }))

	// Create succeeds, memoizes surcharge lookup (1 call for 2 VIP seats), price = 120000
	mock.ExpectBegin()
	mock.ExpectCommit()
	resp, err := svc.CreateShowtime(context.Background(), ShowtimeCreateRequest{
		MovieID: &movieID, RoomID: &roomID, StartTime: &start, BasePrice: &base,
	})
	if err != nil || resp.ScreenID != 2 || resp.BasePrice != 80000 {
		t.Fatalf("CreateShowtime = (%+v, %v)", resp, err)
	}
	if repo.surchargeCalls != 1 {
		t.Fatalf("expected 1 memoized surcharge lookup, got %d", repo.surchargeCalls)
	}
	if len(repo.insertedShowSeats) != 2 || repo.insertedShowSeats[0].Price != 120000 {
		t.Fatalf("unexpected inserted seats: %+v", repo.insertedShowSeats)
	}
	assertCacheState(t, cm, true, false, false)

	// Overlap -> 409 and caches untouched
	seedCaches(cm)
	repo.overlapExists = true
	mock.ExpectBegin()
	mock.ExpectRollback()
	_, err = svc.CreateShowtime(context.Background(), ShowtimeCreateRequest{
		MovieID: &movieID, RoomID: &roomID, StartTime: &start, BasePrice: &base,
	})
	var conflict *domain.ConflictException
	if !errors.As(err, &conflict) || conflict.Message != msgShowtimeConflict {
		t.Fatalf("expected overlap conflict, got %v", err)
	}
	assertCacheState(t, cm, true, true, true)
	repo.overlapExists = false

	// Past start_time -> 400
	past := LocalDateTime{Time: time.Date(2026, 6, 20, 9, 59, 0, 0, time.Local)}
	mock.ExpectBegin()
	mock.ExpectRollback()
	_, err = svc.CreateShowtime(context.Background(), ShowtimeCreateRequest{
		MovieID: &movieID, RoomID: &roomID, StartTime: &past, BasePrice: &base,
	})
	var biz *domain.BusinessException
	if !errors.As(err, &biz) || biz.Message != msgShowtimeInPast {
		t.Fatalf("expected past error, got %v", err)
	}

	// Non-NOW_SHOWING movie -> 400
	futureRel := "2026-06-25"
	repo.movieInfo.ReleaseDate = &futureRel
	mock.ExpectBegin()
	mock.ExpectRollback()
	_, err = svc.CreateShowtime(context.Background(), ShowtimeCreateRequest{
		MovieID: &movieID, RoomID: &roomID, StartTime: &start, BasePrice: &base,
	})
	if !errors.As(err, &biz) || biz.Message != msgShowtimeOnlyNowShowing {
		t.Fatalf("expected NOW_SHOWING error, got %v", err)
	}
	repo.movieInfo.ReleaseDate = &rel

	// UpdateShowtime: booked showtime blocks room/movie change; unbooked refreshes AVAILABLE seats only and ignores end_time
	repo.peekShowtimeFound = true
	repo.peekShowtimeRoomID = 2
	scheduled := domain.ShowtimeStatusScheduled
	repo.showtimeForUpdate = &ShowtimeWriteRecord{
		ID: 41, MovieID: 1, RoomID: 2, StartTime: now.Add(9 * time.Hour), EndTime: now.Add(11 * time.Hour),
		BasePrice: 80000, Status: &scheduled,
	}
	repo.hasBookings = true
	newMovie := int64(99)
	mock.ExpectBegin()
	mock.ExpectRollback()
	_, err = svc.UpdateShowtime(context.Background(), 41, ShowtimeRequest{MovieID: &newMovie})
	if !errors.As(err, &biz) || biz.Message != "Cannot change movie for a showtime that already has bookings" {
		t.Fatalf("expected booked movie lock error, got %v", err)
	}

	repo.hasBookings = false
	fakeEnd := LocalDateTime{Time: time.Date(2099, 1, 1, 0, 0, 0, 0, time.Local)}
	newBase := WholeVND(90000)
	repo.priceRows = []ShowtimeSeatPriceRow{
		{ShowtimeSeatID: 101, Status: domain.ShowtimeSeatStatusAvailable, SeatTypeID: &vipTypeID, ExtraPrice: 15000},
		{ShowtimeSeatID: 102, Status: domain.ShowtimeSeatStatusBooked, SeatTypeID: &vipTypeID, ExtraPrice: 15000},
		{ShowtimeSeatID: 103, Status: domain.ShowtimeSeatStatusHeld, SeatTypeID: &vipTypeID, ExtraPrice: 15000},
	}
	mock.ExpectBegin()
	mock.ExpectCommit()
	_, err = svc.UpdateShowtime(context.Background(), 41, ShowtimeRequest{EndTime: &fakeEnd, BasePrice: &newBase})
	if err != nil {
		t.Fatalf("UpdateShowtime: %v", err)
	}
	if repo.updatedShowtime.EndTime.Year() == 2099 {
		t.Fatal("end_time from request must be ignored")
	}
	if len(repo.updatedSeatPrices) != 1 || repo.updatedSeatPrices[101] != 130000 {
		t.Fatalf("expected only AVAILABLE seat 101 updated to 130000, got %+v", repo.updatedSeatPrices)
	}

	// DeleteShowtime with bookings -> 400 exact trailing period
	repo.hasBookings = true
	mock.ExpectBegin()
	mock.ExpectRollback()
	err = svc.DeleteShowtime(context.Background(), 41)
	if !errors.As(err, &biz) || biz.Message != "Cannot delete showtime with existing bookings." {
		t.Fatalf("expected delete booking guard with period, got %v", err)
	}

	// DeleteShowtime without bookings -> deletes showtime_seats then showtime
	repo.hasBookings = false
	mock.ExpectBegin()
	mock.ExpectCommit()
	if err := svc.DeleteShowtime(context.Background(), 41); err != nil {
		t.Fatalf("DeleteShowtime: %v", err)
	}
	if len(repo.deletedShowtimeStep) != 2 || repo.deletedShowtimeStep[0] != "showtime_seats" || repo.deletedShowtimeStep[1] != "showtime" {
		t.Fatalf("unexpected delete order: %v", repo.deletedShowtimeStep)
	}

	// CreateShowtime movie duration <= 0, before releaseDate, after endDate
	zeroDur := 0
	repo.movieInfo.DurationMinutes = &zeroDur
	mock.ExpectBegin()
	mock.ExpectRollback()
	if _, err := svc.CreateShowtime(context.Background(), ShowtimeCreateRequest{
		MovieID: &movieID, RoomID: &roomID, StartTime: &start, BasePrice: &base,
	}); !errors.As(err, &biz) || biz.Message != "Movie duration must be configured and greater than 0" {
		t.Fatalf("expected invalid duration error, got %v", err)
	}
	repo.movieInfo.DurationMinutes = &dur
	laterEnd := "2026-06-19"
	repo.movieInfo.EndDate = &laterEnd
	futureRel2 := "2026-06-01"
	repo.movieInfo.ReleaseDate = &futureRel2
	mock.ExpectBegin()
	mock.ExpectRollback()
	if _, err := svc.CreateShowtime(context.Background(), ShowtimeCreateRequest{
		MovieID: &movieID, RoomID: &roomID, StartTime: &start, BasePrice: &base,
	}); !errors.As(err, &biz) || biz.Message != msgShowtimeOnlyNowShowing {
		t.Fatalf("expected ended movie NOW_SHOWING error, got %v", err)
	}
	repo.movieInfo.EndDate = &endDate

	beforeRel := LocalDateTime{Time: time.Date(2026, 6, 20, 12, 0, 0, 0, time.Local)}
	lateStart := LocalDateTime{Time: time.Date(2026, 7, 1, 12, 0, 0, 0, time.Local)}
	mock.ExpectBegin()
	mock.ExpectRollback()
	if _, err := svc.CreateShowtime(context.Background(), ShowtimeCreateRequest{
		MovieID: &movieID, RoomID: &roomID, StartTime: &lateStart, BasePrice: &base,
	}); !errors.As(err, &biz) || biz.Message != "Showtime must not be after movie endDate" {
		t.Fatalf("expected after endDate error, got %v", err)
	}
	// UpdateShowtime booked room change -> 400; concurrent room move retries & exhausts -> 409
	repo.hasBookings = true
	repo.lockedRooms[5] = RoomRecord{ID: 5, Name: "R5", RoomType: "2D", Capacity: 40}
	room5 := int64(5)
	mock.ExpectBegin()
	mock.ExpectRollback()
	if _, err := svc.UpdateShowtime(context.Background(), 41, ShowtimeRequest{RoomID: &room5, StartTime: &beforeRel}); !errors.As(err, &biz) || biz.Message != "Cannot change room for a showtime that already has bookings" {
		t.Fatalf("expected booked room change error, got %v", err)
	}
	lastLocks := repo.lockRoomsCalls[len(repo.lockRoomsCalls)-1]
	if len(lastLocks) != 2 || lastLocks[0] != 2 || lastLocks[1] != 5 {
		t.Fatalf("expected sorted room lock [2,5] on UpdateShowtime, got %v", lastLocks)
	}
	repo.hasBookings = false
	repo.showtimeMoveSeq = []int64{9, 9, 9}
	for i := 0; i <= maxLockRetries; i++ {
		mock.ExpectBegin()
		mock.ExpectRollback()
	}
	if _, err := svc.UpdateShowtime(context.Background(), 41, ShowtimeRequest{RoomID: &room5}); !errors.As(err, &conflict) || conflict.Message != msgConcurrentRoomMoveRetry {
		t.Fatalf("expected UpdateShowtime retry exhaustion 409, got %v", err)
	}

	// UpdateShowtime before releaseDate -> 400 (create cannot hit this directly when movie is NOW_SHOWING)
	repo.showtimeMoveSeq = nil
	repo.movieInfo.ReleaseDate = &rel
	earlyStart := LocalDateTime{Time: time.Date(2026, 5, 31, 12, 0, 0, 0, time.Local)}
	mock.ExpectBegin()
	mock.ExpectRollback()
	if _, err := svc.UpdateShowtime(context.Background(), 41, ShowtimeRequest{StartTime: &earlyStart}); !errors.As(err, &biz) || biz.Message != "Showtime must not be before movie releaseDate" {
		t.Fatalf("expected before releaseDate error, got %v", err)
	}

	// UpdateShowtime preserves NULL DB status when request omits status, and copies non-nil req.Status
	repo.showtimeForUpdate.Status = nil
	mock.ExpectBegin()
	mock.ExpectCommit()
	if _, err := svc.UpdateShowtime(context.Background(), 41, ShowtimeRequest{BasePrice: &newBase}); err != nil {
		t.Fatalf("UpdateShowtime null status: %v", err)
	}
	if repo.updatedShowtime.Status != nil {
		t.Fatalf("expected nil Status preserved on UpdateShowtime, got %v", *repo.updatedShowtime.Status)
	}
	cancelled := domain.ShowtimeStatusCancelled
	mock.ExpectBegin()
	mock.ExpectCommit()
	if _, err := svc.UpdateShowtime(context.Background(), 41, ShowtimeRequest{Status: &cancelled}); err != nil {
		t.Fatalf("UpdateShowtime set CANCELLED: %v", err)
	}
	if repo.updatedShowtime.Status == nil || *repo.updatedShowtime.Status != domain.ShowtimeStatusCancelled || repo.updatedShowtime.Status == &cancelled {
		t.Fatalf("expected copied CANCELLED Status, got %v", repo.updatedShowtime.Status)
	}
}

func TestCacheInvalidationRaceFree(t *testing.T) {
	cm := cache.NewManager()
	svc := &Service{cache: cm}
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				cm.Set(cache.CacheMovies, "m", i)
				cm.Set(cache.CacheShowtimes, "s", j)
				cm.Set(cache.CacheSeatMap, "sm", j)
				svc.clearShowtimesAndSeatMap()
				svc.clearSeatMap()
			}
		}(i)
	}
	wg.Wait()
	if _, ok := cm.Get(cache.CacheMovies, "m"); !ok {
		t.Fatal("movies cache must never be cleared by Wave 3B1")
	}
}
