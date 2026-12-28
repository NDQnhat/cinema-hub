package adminvenue

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/domain"

	"github.com/DATA-DOG/go-sqlmock"
)

func newMockRepo(t *testing.T) (*SQLRepository, sqlmock.Sqlmock, func()) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	return NewSQLRepository(db), mock, func() { _ = db.Close() }
}

func TestRepositoryCinemaQueriesAndCascade(t *testing.T) {
	repo, mock, cleanup := newMockRepo(t)
	defer cleanup()
	ctx := context.Background()
	now := time.Date(2026, 6, 20, 10, 0, 0, 0, time.Local)
	name, addr, city := "CGV", "123 St", "Ha Noi"
	inactive := false

	mock.ExpectQuery("SELECT id, name, address, city, phone, parking_info, latitude, longitude, CASE WHEN is_active IS NULL THEN NULL WHEN is_active = b'1' THEN 1 ELSE 0 END AS is_active FROM cinemas WHERE id = ? AND is_deleted = b'0' FOR UPDATE").
		WithArgs(int64(7)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "address", "city", "phone", "parking_info", "latitude", "longitude", "is_active"}).
			AddRow(7, name, addr, city, nil, nil, 21.0, 105.8, []byte{0}))

	rec, err := repo.GetCinemaByIDForUpdate(ctx, 7)
	if err != nil || rec == nil || rec.IsActive == nil || *rec.IsActive {
		t.Fatalf("GetCinemaByIDForUpdate = (%+v, %v)", rec, err)
	}

	mock.ExpectExec("INSERT INTO cinemas (name, address, city, phone, parking_info, latitude, longitude, is_active, is_deleted) VALUES (?, ?, ?, ?, ?, ?, ?, CASE ? WHEN 1 THEN b'1' WHEN 0 THEN b'0' ELSE NULL END, b'0')").
		WithArgs(name, addr, city, nil, nil, nil, nil, int64(0)).
		WillReturnResult(sqlmock.NewResult(9, 1))

	id, err := repo.CreateCinema(ctx, CinemaRecord{Name: &name, Address: &addr, City: &city, IsActive: &inactive})
	if err != nil || id != 9 {
		t.Fatalf("CreateCinema = (%d, %v)", id, err)
	}

	mock.ExpectExec("UPDATE cinemas SET name = ?, address = ?, city = ?, phone = ?, parking_info = ?, latitude = ?, longitude = ?, is_active = CASE ? WHEN 1 THEN b'1' WHEN 0 THEN b'0' ELSE NULL END WHERE id = ?").
		WithArgs(name, addr, city, nil, nil, nil, nil, int64(0), int64(9)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.UpdateCinema(ctx, CinemaRecord{ID: 9, Name: &name, Address: &addr, City: &city, IsActive: &inactive}); err != nil {
		t.Fatalf("UpdateCinema: %v", err)
	}

	mock.ExpectQuery("SELECT id FROM rooms WHERE cinema_id = ? AND is_deleted = b'0' ORDER BY id ASC FOR UPDATE").
		WithArgs(int64(9)).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1).AddRow(2))
	roomIDs, err := repo.LockRoomIDsByCinema(ctx, 9)
	if err != nil || len(roomIDs) != 2 || roomIDs[0] != 1 || roomIDs[1] != 2 {
		t.Fatalf("LockRoomIDsByCinema = (%v, %v)", roomIDs, err)
	}

	mock.ExpectExec("UPDATE seats s JOIN rooms r ON r.id = s.room_id SET s.is_deleted = b'1', s.deleted_at = ?, s.is_active = b'0' WHERE r.cinema_id = ?").
		WithArgs(now, int64(9)).
		WillReturnResult(sqlmock.NewResult(0, 4))
	mock.ExpectExec("UPDATE rooms SET is_deleted = b'1', deleted_at = ?, is_active = b'0' WHERE cinema_id = ?").
		WithArgs(now, int64(9)).
		WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectExec("UPDATE cinemas SET is_deleted = b'1', deleted_at = ?, is_active = b'0' WHERE id = ?").
		WithArgs(now, int64(9)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.SoftDeleteSeatsByCinema(ctx, 9, now); err != nil {
		t.Fatalf("SoftDeleteSeatsByCinema: %v", err)
	}
	if err := repo.SoftDeleteRoomsByCinema(ctx, 9, now); err != nil {
		t.Fatalf("SoftDeleteRoomsByCinema: %v", err)
	}
	if err := repo.SoftDeleteCinema(ctx, 9, now); err != nil {
		t.Fatalf("SoftDeleteCinema: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestRepositoryRoomsLocksAndPreviewQueries(t *testing.T) {
	repo, mock, cleanup := newMockRepo(t)
	defer cleanup()
	ctx := context.Background()
	now := time.Date(2026, 6, 20, 10, 0, 0, 0, time.Local)

	mock.ExpectQuery("SELECT id, cinema_id, name, room_type, capacity, CASE WHEN is_active IS NULL THEN NULL WHEN is_active = b'1' THEN 1 ELSE 0 END AS is_active FROM rooms WHERE id IN (?,?) AND is_deleted = b'0' ORDER BY id ASC FOR UPDATE").
		WithArgs(int64(2), int64(5)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "cinema_id", "name", "room_type", "capacity", "is_active"}).
			AddRow(2, 1, "R2", "2D", 50, int64(1)).
			AddRow(5, 1, "R5", "IMAX", 80, int64(0)))

	locked, err := repo.LockRoomsByIDs(ctx, []int64{2, 5})
	if err != nil || len(locked) != 2 || locked[5].IsActive == nil || *locked[5].IsActive {
		t.Fatalf("LockRoomsByIDs = (%+v, %v)", locked, err)
	}

	mock.ExpectQuery("SELECT COUNT(*) FROM seats s JOIN rooms r ON r.id = s.room_id WHERE r.cinema_id = ? AND s.is_deleted = b'0'").
		WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"cnt"}).AddRow(12))
	cnt, err := repo.CountSeatsByCinema(ctx, 1)
	if err != nil || cnt != 12 {
		t.Fatalf("CountSeatsByCinema = (%d, %v)", cnt, err)
	}

	mock.ExpectQuery("SELECT s.id, r.id, r.name, m.title, s.start_time, s.status FROM showtimes s JOIN rooms r ON r.id = s.room_id JOIN movies m ON m.id = s.movie_id WHERE r.cinema_id = ? AND s.status <> 'CANCELLED' AND s.end_time >= ? ORDER BY s.start_time ASC").
		WithArgs(int64(1), now).
		WillReturnRows(sqlmock.NewRows([]string{"id", "room_id", "room_name", "title", "start_time", "status"}).
			AddRow(10, 2, "R2", "Movie A", now, "SCHEDULED"))
	st, err := repo.ListBlockingShowtimesByCinema(ctx, 1, now)
	if err != nil || len(st) != 1 || st[0].Status != "SCHEDULED" {
		t.Fatalf("ListBlockingShowtimesByCinema = (%+v, %v)", st, err)
	}

	mock.ExpectQuery("SELECT t.id, t.ticket_code, st.id, r.id, r.name, m.title, st.start_time, t.status FROM tickets t JOIN booking_details bd ON bd.id = t.booking_detail_id JOIN showtime_seats ss ON ss.id = bd.showtime_seat_id JOIN showtimes st ON st.id = ss.showtime_id JOIN rooms r ON r.id = st.room_id JOIN movies m ON m.id = st.movie_id WHERE r.id = ? AND t.status IN ('VALID', 'USED', 'EXPIRED') ORDER BY st.start_time ASC, t.id ASC").
		WithArgs(int64(2)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "ticket_code", "st_id", "r_id", "r_name", "title", "start_time", "status"}).
			AddRow(99, "TK-1", 10, 2, "R2", "Movie A", now, "EXPIRED"))
	tk, err := repo.ListBlockingTicketsByRoom(ctx, 2)
	if err != nil || len(tk) != 1 || tk[0].Status != "EXPIRED" {
		t.Fatalf("ListBlockingTicketsByRoom = (%+v, %v)", tk, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestRepositorySeatsAndSeatTypesQueries(t *testing.T) {
	repo, mock, cleanup := newMockRepo(t)
	defer cleanup()
	ctx := context.Background()

	mock.ExpectQuery("SELECT s.id, s.room_id, s.seat_row, s.seat_number, s.seat_type_id, st.name, CASE WHEN s.is_active IS NULL THEN NULL WHEN s.is_active = b'1' THEN 1 ELSE 0 END AS is_active FROM seats s LEFT JOIN seat_types st ON st.id = s.seat_type_id WHERE s.room_id = ? AND s.is_deleted = b'0' ORDER BY s.seat_row ASC, s.seat_number ASC").
		WithArgs(int64(3)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "room_id", "seat_row", "seat_number", "seat_type_id", "name", "is_active"}).
			AddRow(1, 3, "A", 1, 1, "STANDARD", int64(1)))
	seats, err := repo.ListSeatsByRoom(ctx, 3)
	if err != nil || len(seats) != 1 || *seats[0].SeatTypeName != "STANDARD" {
		t.Fatalf("ListSeatsByRoom = (%+v, %v)", seats, err)
	}

	mock.ExpectQuery("SELECT EXISTS(SELECT 1 FROM seats WHERE room_id = ? AND LOWER(seat_row) = LOWER(?) AND seat_number = ? AND is_deleted = b'0')").
		WithArgs(int64(3), "A", 1).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	dup, err := repo.ExistsSeatDuplicate(ctx, 3, "A", 1)
	if err != nil || !dup {
		t.Fatalf("ExistsSeatDuplicate = (%v, %v)", dup, err)
	}

	mock.ExpectQuery("SELECT EXISTS(SELECT 1 FROM showtime_seats WHERE seat_id = ? AND status IN ('HELD', 'BOOKED'))").
		WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	held, err := repo.HasHeldOrBookedShowtimeSeat(ctx, 1)
	if err != nil || !held {
		t.Fatalf("HasHeldOrBookedShowtimeSeat = (%v, %v)", held, err)
	}

	mock.ExpectQuery("SELECT id, name, extra_price FROM seat_types ORDER BY id ASC").
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "extra_price"}).
			AddRow(1, "STANDARD", "0").
			AddRow(2, "VIP", "15000.00"))
	types, err := repo.ListSeatTypes(ctx)
	if err != nil || len(types) != 2 || types[0].ExtraPrice != 0 || types[1].ExtraPrice != 15000 {
		t.Fatalf("ListSeatTypes = (%+v, %v)", types, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestRepositoryShowtimeOverlapSeatInitAndPricing(t *testing.T) {
	repo, mock, cleanup := newMockRepo(t)
	defer cleanup()
	ctx := context.Background()
	start := time.Date(2026, 6, 20, 19, 0, 0, 0, time.Local)
	end := start.Add(120 * time.Minute)

	mock.ExpectQuery("SELECT EXISTS(SELECT 1 FROM showtimes WHERE room_id = ? AND status <> 'CANCELLED' AND start_time < ? AND end_time > ?)").
		WithArgs(int64(2), end, start).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	if conflict, err := repo.ExistsShowtimeOverlap(ctx, 2, end, start); err != nil || conflict {
		t.Fatalf("ExistsShowtimeOverlap = (%v, %v)", conflict, err)
	}

	mock.ExpectQuery("SELECT EXISTS(SELECT 1 FROM showtimes WHERE room_id = ? AND id <> ? AND status <> 'CANCELLED' AND start_time < ? AND end_time > ?)").
		WithArgs(int64(2), int64(55), end, start).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	if conflict, err := repo.ExistsShowtimeOverlapExclID(ctx, 2, 55, end, start); err != nil || !conflict {
		t.Fatalf("ExistsShowtimeOverlapExclID = (%v, %v)", conflict, err)
	}

	// Only active non-deleted seats are initialized for showtime booking.
	mock.ExpectQuery("SELECT s.id, s.seat_type_id, st.extra_price FROM seats s LEFT JOIN seat_types st ON st.id = s.seat_type_id WHERE s.room_id = ? AND s.is_deleted = b'0' AND (s.is_active IS NULL OR s.is_active != b'0') ORDER BY s.id ASC").
		WithArgs(int64(2)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "seat_type_id", "extra_price"}).
			AddRow(10, 1, "0").
			AddRow(11, 2, "15000"))
	initRows, err := repo.ListSeatsForShowtimeInit(ctx, 2)
	if err != nil || len(initRows) != 2 || initRows[1].ExtraPrice != 15000 {
		t.Fatalf("ListSeatsForShowtimeInit = (%+v, %v)", initRows, err)
	}

	mock.ExpectExec("INSERT INTO showtime_seats (showtime_id, seat_id, status, price) VALUES (?, ?, 'AVAILABLE', ?),(?, ?, 'AVAILABLE', ?)").
		WithArgs(int64(55), int64(10), int64(80000), int64(55), int64(11), int64(120000)).
		WillReturnResult(sqlmock.NewResult(1, 2))
	if err := repo.InsertShowtimeSeats(ctx, []ShowtimeSeatInsert{
		{ShowtimeID: 55, SeatID: 10, Price: 80000},
		{ShowtimeID: 55, SeatID: 11, Price: 120000},
	}); err != nil {
		t.Fatalf("InsertShowtimeSeats: %v", err)
	}

	// ErrNoRows and NULL both map to 0 surcharge.
	mock.ExpectQuery("SELECT surcharge_amount FROM price_configs WHERE day_type = ? AND time_slot = ? AND seat_type_id = ? AND hall_type = ?").
		WithArgs("WEEKDAY", "MORNING", int64(1), "2D").
		WillReturnError(sql.ErrNoRows)
	s1, err := repo.FindPriceSurcharge(ctx, domain.PriceDayTypeWeekday, domain.TimeSlotMorning, 1, "2D")
	if err != nil || s1 != 0 {
		t.Fatalf("FindPriceSurcharge ErrNoRows = (%d, %v)", s1, err)
	}
	mock.ExpectQuery("SELECT surcharge_amount FROM price_configs WHERE day_type = ? AND time_slot = ? AND seat_type_id = ? AND hall_type = ?").
		WithArgs("WEEKEND", "EVENING", int64(2), "IMAX").
		WillReturnRows(sqlmock.NewRows([]string{"surcharge_amount"}).AddRow(nil))
	s2, err := repo.FindPriceSurcharge(ctx, domain.PriceDayTypeWeekend, domain.TimeSlotEvening, 2, "IMAX")
	if err != nil || s2 != 0 {
		t.Fatalf("FindPriceSurcharge NULL = (%d, %v)", s2, err)
	}

	mock.ExpectExec("DELETE FROM showtime_seats WHERE showtime_id = ?").WithArgs(int64(55)).WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectExec("DELETE FROM showtimes WHERE id = ?").WithArgs(int64(55)).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.DeleteShowtimeSeatsByShowtime(ctx, 55); err != nil {
		t.Fatalf("DeleteShowtimeSeatsByShowtime: %v", err)
	}
	if err := repo.DeleteShowtime(ctx, 55); err != nil {
		t.Fatalf("DeleteShowtime: %v", err)
	}

	mock.ExpectQuery("SELECT s.id, s.movie_id, s.room_id, r.name, c.id, c.name, c.address, s.start_time, s.end_time, s.base_price, s.status, s.created_at, m.title FROM showtimes s JOIN movies m ON m.id = s.movie_id JOIN rooms r ON r.id = s.room_id JOIN cinemas c ON c.id = r.cinema_id WHERE r.is_deleted = b'0' AND c.is_deleted = b'0' ORDER BY s.start_time DESC").
		WillReturnRows(sqlmock.NewRows([]string{"id", "movie_id", "room_id", "room_name", "cinema_id", "cinema_name", "cinema_address", "start_time", "end_time", "base_price", "status", "created_at", "title"}).
			AddRow(55, 1, 2, "R2", 1, "CGV", "Addr", start, end, "80000", "SCHEDULED", start, "Dune"))
	all, err := repo.ListAllShowtimes(ctx)
	if err != nil || len(all) != 1 || all[0].BasePrice != 80000 || *all[0].MovieTitle != "Dune" {
		t.Fatalf("ListAllShowtimes = (%+v, %v)", all, err)
	}

	mock.ExpectQuery("SELECT ss.id, ss.status, s.seat_type_id, st.extra_price FROM showtime_seats ss JOIN seats s ON s.id = ss.seat_id LEFT JOIN seat_types st ON st.id = s.seat_type_id WHERE ss.showtime_id = ? ORDER BY ss.id ASC").
		WithArgs(int64(55)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "status", "seat_type_id", "extra_price"}).
			AddRow(1, "AVAILABLE", 2, "15000"))
	priceRows, err := repo.ListShowtimeSeatPrices(ctx, 55)
	if err != nil || len(priceRows) != 1 || priceRows[0].Status != domain.ShowtimeSeatStatusAvailable {
		t.Fatalf("ListShowtimeSeatPrices = (%+v, %v)", priceRows, err)
	}

	mock.ExpectExec("UPDATE showtime_seats SET price = ? WHERE id = ?").
		WithArgs(int64(120000), int64(1)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.UpdateShowtimeSeatPrice(ctx, 1, 120000); err != nil {
		t.Fatalf("UpdateShowtimeSeatPrice: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestRepositoryRoomsRemainingQueries(t *testing.T) {
	repo, mock, cleanup := newMockRepo(t)
	defer cleanup()
	ctx := context.Background()
	now := time.Date(2026, 6, 20, 10, 0, 0, 0, time.Local)
	cid := int64(1)
	active := true
	inactive := false

	const roomColsQuery = "SELECT id, cinema_id, name, room_type, capacity, CASE WHEN is_active IS NULL THEN NULL WHEN is_active = b'1' THEN 1 ELSE 0 END AS is_active FROM rooms "
	roomCols := []string{"id", "cinema_id", "name", "room_type", "capacity", "is_active"}

	mock.ExpectQuery(roomColsQuery + "WHERE is_deleted = b'0' ORDER BY id ASC").
		WillReturnRows(sqlmock.NewRows(roomCols).AddRow(1, 1, "R1", "2D", 50, int64(1)))
	rooms, err := repo.ListRooms(ctx)
	if err != nil || len(rooms) != 1 || rooms[0].Name != "R1" || rooms[0].IsActive == nil || !*rooms[0].IsActive {
		t.Fatalf("ListRooms = (%+v, %v)", rooms, err)
	}

	mock.ExpectQuery(roomColsQuery + "WHERE id = ? AND is_deleted = b'0'").
		WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows(roomCols).AddRow(1, 1, "R1", "2D", 50, int64(0)))
	room, err := repo.GetRoomByID(ctx, 1)
	if err != nil || room == nil || room.IsActive == nil || *room.IsActive {
		t.Fatalf("GetRoomByID = (%+v, %v)", room, err)
	}

	mock.ExpectQuery(roomColsQuery + "WHERE id = ? AND is_deleted = b'0' FOR UPDATE").
		WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows(roomCols).AddRow(1, 1, "R1", "IMAX", 80, int64(1)))
	locked, err := repo.GetRoomByIDForUpdate(ctx, 1)
	if err != nil || locked == nil || locked.RoomType != "IMAX" || locked.Capacity != 80 {
		t.Fatalf("GetRoomByIDForUpdate = (%+v, %v)", locked, err)
	}

	mock.ExpectQuery("SELECT COUNT(*) FROM seats WHERE room_id = ? AND is_deleted = b'0'").
		WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"cnt"}).AddRow(42))
	seatCnt, err := repo.CountSeatsByRoom(ctx, 1)
	if err != nil || seatCnt != 42 {
		t.Fatalf("CountSeatsByRoom = (%d, %v)", seatCnt, err)
	}

	mock.ExpectExec("INSERT INTO rooms (cinema_id, name, room_type, capacity, is_active, is_deleted) VALUES (?, ?, ?, ?, CASE ? WHEN 1 THEN b'1' WHEN 0 THEN b'0' ELSE NULL END, b'0')").
		WithArgs(int64(1), "R2", "3D", 60, int64(1)).
		WillReturnResult(sqlmock.NewResult(2, 1))
	id, err := repo.CreateRoom(ctx, RoomRecord{CinemaID: &cid, Name: "R2", RoomType: "3D", Capacity: 60, IsActive: &active})
	if err != nil || id != 2 {
		t.Fatalf("CreateRoom = (%d, %v)", id, err)
	}

	mock.ExpectExec("UPDATE rooms SET cinema_id = ?, name = ?, room_type = ?, capacity = ?, is_active = CASE ? WHEN 1 THEN b'1' WHEN 0 THEN b'0' ELSE NULL END WHERE id = ?").
		WithArgs(int64(1), "R2-U", "IMAX", 70, int64(0), int64(2)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.UpdateRoom(ctx, RoomRecord{ID: 2, CinemaID: &cid, Name: "R2-U", RoomType: "IMAX", Capacity: 70, IsActive: &inactive}); err != nil {
		t.Fatalf("UpdateRoom: %v", err)
	}

	mock.ExpectExec("UPDATE seats SET is_deleted = b'1', deleted_at = ?, is_active = b'0' WHERE room_id = ?").
		WithArgs(now, int64(2)).
		WillReturnResult(sqlmock.NewResult(0, 10))
	mock.ExpectExec("UPDATE rooms SET is_deleted = b'1', deleted_at = ?, is_active = b'0' WHERE id = ?").
		WithArgs(now, int64(2)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.SoftDeleteSeatsByRoom(ctx, 2, now); err != nil {
		t.Fatalf("SoftDeleteSeatsByRoom: %v", err)
	}
	if err := repo.SoftDeleteRoom(ctx, 2, now); err != nil {
		t.Fatalf("SoftDeleteRoom: %v", err)
	}

	mock.ExpectQuery("SELECT s.id, r.id, r.name, m.title, s.start_time, s.status FROM showtimes s JOIN rooms r ON r.id = s.room_id JOIN movies m ON m.id = s.movie_id WHERE r.id = ? AND s.status <> 'CANCELLED' AND s.end_time >= ? ORDER BY s.start_time ASC").
		WithArgs(int64(2), now).
		WillReturnRows(sqlmock.NewRows([]string{"id", "room_id", "room_name", "title", "start_time", "status"}).
			AddRow(10, 2, "R2", "Movie B", now, "ONGOING"))
	bSt, err := repo.ListBlockingShowtimesByRoom(ctx, 2, now)
	if err != nil || len(bSt) != 1 || bSt[0].Status != "ONGOING" || *bSt[0].RoomID != 2 {
		t.Fatalf("ListBlockingShowtimesByRoom = (%+v, %v)", bSt, err)
	}

	mock.ExpectQuery("SELECT t.id, t.ticket_code, st.id, r.id, r.name, m.title, st.start_time, t.status FROM tickets t JOIN booking_details bd ON bd.id = t.booking_detail_id JOIN showtime_seats ss ON ss.id = bd.showtime_seat_id JOIN showtimes st ON st.id = ss.showtime_id JOIN rooms r ON r.id = st.room_id JOIN movies m ON m.id = st.movie_id WHERE r.cinema_id = ? AND t.status IN ('VALID', 'USED', 'EXPIRED') ORDER BY st.start_time ASC, t.id ASC").
		WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "ticket_code", "st_id", "r_id", "r_name", "title", "start_time", "status"}).
			AddRow(77, "TK-C1", 10, 2, "R2", "Movie B", now, "USED"))
	bTk, err := repo.ListBlockingTicketsByCinema(ctx, 1)
	if err != nil || len(bTk) != 1 || bTk[0].TicketCode != "TK-C1" || bTk[0].Status != "USED" {
		t.Fatalf("ListBlockingTicketsByCinema = (%+v, %v)", bTk, err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestRepositorySeatsAndSeatTypeRemainingQueries(t *testing.T) {
	repo, mock, cleanup := newMockRepo(t)
	defer cleanup()
	ctx := context.Background()
	now := time.Date(2026, 6, 20, 10, 0, 0, 0, time.Local)
	rid := int64(3)
	row := "B"
	num := 4
	stID := int64(2)
	active := true
	inactive := false

	const seatQuery = "SELECT s.id, s.room_id, s.seat_row, s.seat_number, s.seat_type_id, st.name, CASE WHEN s.is_active IS NULL THEN NULL WHEN s.is_active = b'1' THEN 1 ELSE 0 END AS is_active FROM seats s LEFT JOIN seat_types st ON st.id = s.seat_type_id "
	seatCols := []string{"id", "room_id", "seat_row", "seat_number", "seat_type_id", "name", "is_active"}

	mock.ExpectQuery(seatQuery + "WHERE s.is_deleted = b'0' ORDER BY s.id ASC").
		WillReturnRows(sqlmock.NewRows(seatCols).AddRow(5, 3, "B", 4, 2, "VIP", int64(1)))
	seats, err := repo.ListSeats(ctx)
	if err != nil || len(seats) != 1 || *seats[0].Row != "B" || *seats[0].SeatTypeName != "VIP" {
		t.Fatalf("ListSeats = (%+v, %v)", seats, err)
	}

	mock.ExpectQuery(seatQuery + "WHERE s.id = ? AND s.is_deleted = b'0'").
		WithArgs(int64(5)).
		WillReturnRows(sqlmock.NewRows(seatCols).AddRow(5, 3, "B", 4, 2, "VIP", int64(0)))
	seat, err := repo.GetSeatByID(ctx, 5)
	if err != nil || seat == nil || seat.IsActive == nil || *seat.IsActive {
		t.Fatalf("GetSeatByID = (%+v, %v)", seat, err)
	}

	mock.ExpectQuery("SELECT room_id FROM seats WHERE id = ? AND is_deleted = b'0'").
		WithArgs(int64(5)).
		WillReturnRows(sqlmock.NewRows([]string{"room_id"}).AddRow(3))
	found, peekedRoom, err := repo.PeekSeatRoomID(ctx, 5)
	if err != nil || !found || peekedRoom == nil || *peekedRoom != 3 {
		t.Fatalf("PeekSeatRoomID = (%v, %v, %v)", found, peekedRoom, err)
	}

	mock.ExpectQuery(seatQuery + "WHERE s.id = ? AND s.is_deleted = b'0' FOR UPDATE").
		WithArgs(int64(5)).
		WillReturnRows(sqlmock.NewRows(seatCols).AddRow(5, 3, "B", 4, 2, "VIP", int64(1)))
	seatLocked, err := repo.GetSeatByIDForUpdate(ctx, 5)
	if err != nil || seatLocked == nil || *seatLocked.SeatNumber != 4 {
		t.Fatalf("GetSeatByIDForUpdate = (%+v, %v)", seatLocked, err)
	}

	mock.ExpectQuery("SELECT EXISTS(SELECT 1 FROM seats WHERE room_id = ? AND LOWER(seat_row) = LOWER(?) AND seat_number = ? AND is_deleted = b'0' AND id <> ?)").
		WithArgs(int64(3), "B", 4, int64(5)).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	dup, err := repo.ExistsSeatDuplicateExclID(ctx, 3, "B", 4, 5)
	if err != nil || dup {
		t.Fatalf("ExistsSeatDuplicateExclID = (%v, %v)", dup, err)
	}

	mock.ExpectExec("INSERT INTO seats (room_id, seat_row, seat_number, seat_type_id, is_active, is_deleted) VALUES (?, ?, ?, ?, CASE ? WHEN 1 THEN b'1' WHEN 0 THEN b'0' ELSE NULL END, b'0')").
		WithArgs(int64(3), "B", 4, int64(2), int64(1)).
		WillReturnResult(sqlmock.NewResult(6, 1))
	id, err := repo.CreateSeat(ctx, SeatRecord{RoomID: &rid, Row: &row, SeatNumber: &num, SeatTypeID: &stID, IsActive: &active})
	if err != nil || id != 6 {
		t.Fatalf("CreateSeat = (%d, %v)", id, err)
	}

	mock.ExpectExec("UPDATE seats SET room_id = ?, seat_row = ?, seat_number = ?, seat_type_id = ?, is_active = CASE ? WHEN 1 THEN b'1' WHEN 0 THEN b'0' ELSE NULL END WHERE id = ?").
		WithArgs(int64(3), "B", 4, int64(2), int64(0), int64(6)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.UpdateSeat(ctx, SeatRecord{ID: 6, RoomID: &rid, Row: &row, SeatNumber: &num, SeatTypeID: &stID, IsActive: &inactive}); err != nil {
		t.Fatalf("UpdateSeat: %v", err)
	}

	mock.ExpectExec("UPDATE seats SET is_deleted = b'1', deleted_at = ?, is_active = b'0' WHERE id = ?").
		WithArgs(now, int64(6)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.SoftDeleteSeat(ctx, 6, now); err != nil {
		t.Fatalf("SoftDeleteSeat: %v", err)
	}

	mock.ExpectQuery("SELECT id, name, extra_price FROM seat_types WHERE name = ?").
		WithArgs("VIP").
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "extra_price"}).AddRow(2, "VIP", "15000"))
	st, err := repo.GetSeatTypeByName(ctx, "VIP")
	if err != nil || st == nil || st.ID != 2 || st.ExtraPrice != 15000 {
		t.Fatalf("GetSeatTypeByName = (%+v, %v)", st, err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestRepositoryShowtimeRemainingQueriesAndNullStatus(t *testing.T) {
	repo, mock, cleanup := newMockRepo(t)
	defer cleanup()
	ctx := context.Background()
	start := time.Date(2026, 6, 20, 19, 0, 0, 0, time.Local)
	end := start.Add(120 * time.Minute)
	rel := time.Date(2026, 6, 1, 0, 0, 0, 0, time.Local)
	endDate := time.Date(2026, 6, 30, 0, 0, 0, 0, time.Local)

	mock.ExpectQuery("SELECT id, title, duration_minutes, release_date, end_date FROM movies WHERE id = ?").
		WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "title", "duration_minutes", "release_date", "end_date"}).
			AddRow(1, "Dune", 120, rel, endDate))
	movie, err := repo.GetMovieScheduleInfo(ctx, 1)
	if err != nil || movie == nil || *movie.DurationMinutes != 120 || *movie.ReleaseDate != "2026-06-01" || *movie.EndDate != "2026-06-30" {
		t.Fatalf("GetMovieScheduleInfo = (%+v, %v)", movie, err)
	}

	mock.ExpectQuery("SELECT room_id FROM showtimes WHERE id = ?").
		WithArgs(int64(55)).
		WillReturnRows(sqlmock.NewRows([]string{"room_id"}).AddRow(2))
	found, roomID, err := repo.PeekShowtimeRoomID(ctx, 55)
	if err != nil || !found || roomID != 2 {
		t.Fatalf("PeekShowtimeRoomID = (%v, %d, %v)", found, roomID, err)
	}

	// NULL DB status must scan as nil (never "").
	showCols := []string{"id", "movie_id", "room_id", "start_time", "end_time", "base_price", "status", "created_at"}
	mock.ExpectQuery("SELECT id, movie_id, room_id, start_time, end_time, base_price, status, created_at FROM showtimes WHERE id = ? FOR UPDATE").
		WithArgs(int64(55)).
		WillReturnRows(sqlmock.NewRows(showCols).AddRow(55, 1, 2, start, end, "80000", nil, start))
	stNull, err := repo.GetShowtimeForUpdate(ctx, 55)
	if err != nil || stNull == nil || stNull.Status != nil {
		t.Fatalf("GetShowtimeForUpdate NULL status = (%+v, %v), want nil Status", stNull, err)
	}

	// Non-NULL DB status parses into pointer.
	mock.ExpectQuery("SELECT id, movie_id, room_id, start_time, end_time, base_price, status, created_at FROM showtimes WHERE id = ? FOR UPDATE").
		WithArgs(int64(56)).
		WillReturnRows(sqlmock.NewRows(showCols).AddRow(56, 1, 2, start, end, "80000", "SCHEDULED", start))
	stSched, err := repo.GetShowtimeForUpdate(ctx, 56)
	if err != nil || stSched == nil || stSched.Status == nil || *stSched.Status != domain.ShowtimeStatusScheduled {
		t.Fatalf("GetShowtimeForUpdate SCHEDULED = (%+v, %v)", stSched, err)
	}

	mock.ExpectQuery("SELECT EXISTS(SELECT 1 FROM bookings WHERE showtime_id = ?)").
		WithArgs(int64(55)).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	hasBook, err := repo.HasBookingsForShowtime(ctx, 55)
	if err != nil || !hasBook {
		t.Fatalf("HasBookingsForShowtime = (%v, %v)", hasBook, err)
	}

	mock.ExpectExec("INSERT INTO showtimes (movie_id, room_id, start_time, end_time, base_price, status, created_at) VALUES (?, ?, ?, ?, ?, 'SCHEDULED', ?)").
		WithArgs(int64(1), int64(2), start, end, int64(80000), start).
		WillReturnResult(sqlmock.NewResult(57, 1))
	newID, err := repo.CreateShowtime(ctx, ShowtimeWriteRecord{
		MovieID: 1, RoomID: 2, StartTime: start, EndTime: end, BasePrice: 80000, CreatedAt: start,
	})
	if err != nil || newID != 57 {
		t.Fatalf("CreateShowtime = (%d, %v)", newID, err)
	}

	// UpdateShowtime with nil Status MUST bind SQL NULL (nil), never "".
	mock.ExpectExec("UPDATE showtimes SET movie_id = ?, room_id = ?, start_time = ?, end_time = ?, base_price = ?, status = ? WHERE id = ?").
		WithArgs(int64(1), int64(2), start, end, int64(85000), nil, int64(55)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.UpdateShowtime(ctx, ShowtimeWriteRecord{
		ID: 55, MovieID: 1, RoomID: 2, StartTime: start, EndTime: end, BasePrice: 85000, Status: nil,
	}); err != nil {
		t.Fatalf("UpdateShowtime nil status: %v", err)
	}

	// UpdateShowtime with non-nil Status binds enum string.
	cancelled := domain.ShowtimeStatusCancelled
	mock.ExpectExec("UPDATE showtimes SET movie_id = ?, room_id = ?, start_time = ?, end_time = ?, base_price = ?, status = ? WHERE id = ?").
		WithArgs(int64(1), int64(2), start, end, int64(85000), "CANCELLED", int64(56)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.UpdateShowtime(ctx, ShowtimeWriteRecord{
		ID: 56, MovieID: 1, RoomID: 2, StartTime: start, EndTime: end, BasePrice: 85000, Status: &cancelled,
	}); err != nil {
		t.Fatalf("UpdateShowtime CANCELLED: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}
