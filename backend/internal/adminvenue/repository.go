package adminvenue

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"

	"cinema-hub-backend-go/internal/catalog"
	"cinema-hub-backend-go/internal/database"
	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/httpx"
)

const (
	localDateDBLayout         = "2006-01-02"
	showtimeSeatInsertBatchSz = 200
)

type queryExecer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// CatalogReader is satisfied by *catalog.Service for reused cinema and showtime reads.
type CatalogReader interface {
	GetAllCinemas(ctx context.Context) ([]catalog.CinemaResponse, error)
	GetCinemaByID(ctx context.Context, id int64) (catalog.CinemaResponse, error)
	GetCinemasByCity(ctx context.Context, city string) ([]catalog.CinemaResponse, error)
	GetShowtimeByID(ctx context.Context, id int64) (catalog.ShowtimeResponse, error)
}

// CatalogLookup is satisfied by *catalog.SQLRepository (joining any active database.Tx in ctx).
type CatalogLookup interface {
	CountRoomsForCinema(ctx context.Context, cinemaID int64) (int, error)
	GetShowtimeByID(ctx context.Context, id int64) (*catalog.ShowtimeRecord, error)
}

// CinemaRecord represents a row in the cinemas table.
type CinemaRecord struct {
	ID          int64
	Name        *string
	Address     *string
	City        *string
	Phone       *string
	ParkingInfo *string
	Latitude    *float64
	Longitude   *float64
	IsActive    *bool
}

// RoomRecord represents a row in the rooms table.
type RoomRecord struct {
	ID       int64
	CinemaID *int64
	Name     string
	RoomType string
	Capacity int
	IsActive *bool
}

// SeatRecord represents a row in the seats table joined with seat_types.name.
type SeatRecord struct {
	ID           int64
	RoomID       *int64
	Row          *string
	SeatNumber   *int
	SeatTypeID   *int64
	SeatTypeName *string
	IsActive     *bool
}

// SeatTypeRecord represents a row in the seat_types table.
type SeatTypeRecord struct {
	ID         int64
	Name       string
	ExtraPrice int64
}

// MovieScheduleInfo holds movie fields required for showtime scheduling validation.
type MovieScheduleInfo struct {
	ID              int64
	Title           string
	DurationMinutes *int
	ReleaseDate     *string
	EndDate         *string
}

// ShowtimeWriteRecord represents a mutable row in the showtimes table.
type ShowtimeWriteRecord struct {
	ID        int64
	MovieID   int64
	RoomID    int64
	StartTime time.Time
	EndTime   time.Time
	BasePrice int64
	Status    *domain.ShowtimeStatus
	CreatedAt time.Time
}

// SeatInitRow holds seat info needed to initialize showtime_seats.
type SeatInitRow struct {
	SeatID     int64
	SeatTypeID *int64
	ExtraPrice int64
}

// ShowtimeSeatInsert holds one row to insert into showtime_seats.
type ShowtimeSeatInsert struct {
	ShowtimeID int64
	SeatID     int64
	Price      int64
}

// ShowtimeSeatPriceRow holds showtime_seats joined with seat type info for price refreshes.
type ShowtimeSeatPriceRow struct {
	ShowtimeSeatID int64
	Status         domain.ShowtimeSeatStatus
	SeatTypeID     *int64
	ExtraPrice     int64
}

// Repository defines all Wave 3B1 parameterized SQL operations.
type Repository interface {
	// Cinemas
	GetCinemaByIDForUpdate(ctx context.Context, id int64) (*CinemaRecord, error)
	CreateCinema(ctx context.Context, rec CinemaRecord) (int64, error)
	UpdateCinema(ctx context.Context, rec CinemaRecord) error
	LockRoomIDsByCinema(ctx context.Context, cinemaID int64) ([]int64, error)
	SoftDeleteSeatsByCinema(ctx context.Context, cinemaID int64, deletedAt time.Time) error
	SoftDeleteRoomsByCinema(ctx context.Context, cinemaID int64, deletedAt time.Time) error
	SoftDeleteCinema(ctx context.Context, id int64, deletedAt time.Time) error

	// Rooms / Screens
	ListRooms(ctx context.Context) ([]RoomRecord, error)
	GetRoomByID(ctx context.Context, id int64) (*RoomRecord, error)
	GetRoomByIDForUpdate(ctx context.Context, id int64) (*RoomRecord, error)
	LockRoomsByIDs(ctx context.Context, ids []int64) (map[int64]RoomRecord, error)
	CountSeatsByRoom(ctx context.Context, roomID int64) (int64, error)
	CountSeatsByCinema(ctx context.Context, cinemaID int64) (int64, error)
	CreateRoom(ctx context.Context, rec RoomRecord) (int64, error)
	UpdateRoom(ctx context.Context, rec RoomRecord) error
	SoftDeleteSeatsByRoom(ctx context.Context, roomID int64, deletedAt time.Time) error
	SoftDeleteRoom(ctx context.Context, id int64, deletedAt time.Time) error

	// Soft-delete blocking preview queries
	ListBlockingShowtimesByRoom(ctx context.Context, roomID int64, now time.Time) ([]domain.ShowtimeDeleteConstraint, error)
	ListBlockingShowtimesByCinema(ctx context.Context, cinemaID int64, now time.Time) ([]domain.ShowtimeDeleteConstraint, error)
	ListBlockingTicketsByRoom(ctx context.Context, roomID int64) ([]domain.TicketDeleteConstraint, error)
	ListBlockingTicketsByCinema(ctx context.Context, cinemaID int64) ([]domain.TicketDeleteConstraint, error)

	// Seats
	ListSeats(ctx context.Context) ([]SeatRecord, error)
	GetSeatByID(ctx context.Context, id int64) (*SeatRecord, error)
	PeekSeatRoomID(ctx context.Context, id int64) (found bool, roomID *int64, err error)
	GetSeatByIDForUpdate(ctx context.Context, id int64) (*SeatRecord, error)
	ListSeatsByRoom(ctx context.Context, roomID int64) ([]SeatRecord, error)
	ExistsSeatDuplicate(ctx context.Context, roomID int64, row string, seatNumber int) (bool, error)
	ExistsSeatDuplicateExclID(ctx context.Context, roomID int64, row string, seatNumber int, excludeID int64) (bool, error)
	HasHeldOrBookedShowtimeSeat(ctx context.Context, seatID int64) (bool, error)
	CreateSeat(ctx context.Context, rec SeatRecord) (int64, error)
	UpdateSeat(ctx context.Context, rec SeatRecord) error
	SoftDeleteSeat(ctx context.Context, id int64, deletedAt time.Time) error

	// Seat types
	ListSeatTypes(ctx context.Context) ([]SeatTypeRecord, error)
	GetSeatTypeByName(ctx context.Context, name string) (*SeatTypeRecord, error)

	// Showtimes & pricing
	ListAllShowtimes(ctx context.Context) ([]catalog.ShowtimeRecord, error)
	GetMovieScheduleInfo(ctx context.Context, id int64) (*MovieScheduleInfo, error)
	PeekShowtimeRoomID(ctx context.Context, id int64) (found bool, roomID int64, err error)
	GetShowtimeForUpdate(ctx context.Context, id int64) (*ShowtimeWriteRecord, error)
	ExistsShowtimeOverlap(ctx context.Context, roomID int64, endTime, startTime time.Time) (bool, error)
	ExistsShowtimeOverlapExclID(ctx context.Context, roomID, excludeID int64, endTime, startTime time.Time) (bool, error)
	HasBookingsForShowtime(ctx context.Context, showtimeID int64) (bool, error)
	CreateShowtime(ctx context.Context, rec ShowtimeWriteRecord) (int64, error)
	ListSeatsForShowtimeInit(ctx context.Context, roomID int64) ([]SeatInitRow, error)
	InsertShowtimeSeats(ctx context.Context, rows []ShowtimeSeatInsert) error
	UpdateShowtime(ctx context.Context, rec ShowtimeWriteRecord) error
	ListShowtimeSeatPrices(ctx context.Context, showtimeID int64) ([]ShowtimeSeatPriceRow, error)
	UpdateShowtimeSeatPrice(ctx context.Context, showtimeSeatID, price int64) error
	DeleteShowtimeSeatsByShowtime(ctx context.Context, showtimeID int64) error
	DeleteShowtime(ctx context.Context, showtimeID int64) error
	FindPriceSurcharge(ctx context.Context, dayType domain.PriceDayType, timeSlot domain.TimeSlot, seatTypeID int64, hallTypeDB string) (int64, error)
}

// SQLRepository implements Repository using parameterized database/sql queries.
type SQLRepository struct {
	db *sql.DB
}

// NewSQLRepository creates a SQLRepository backed by db.
func NewSQLRepository(db *sql.DB) *SQLRepository {
	return &SQLRepository{db: db}
}

func (r *SQLRepository) q(ctx context.Context) queryExecer {
	if tx, ok := database.TxFromContext(ctx); ok {
		return tx
	}
	return r.db
}

// --- Cinemas ---

const cinemaSelectCols = "id, name, address, city, phone, parking_info, latitude, longitude, " +
	"CASE WHEN is_active IS NULL THEN NULL WHEN is_active = b'1' THEN 1 ELSE 0 END AS is_active"

func (r *SQLRepository) GetCinemaByIDForUpdate(ctx context.Context, id int64) (*CinemaRecord, error) {
	query := "SELECT " + cinemaSelectCols + " FROM cinemas WHERE id = ? AND is_deleted = b'0' FOR UPDATE"
	var (
		rec         CinemaRecord
		name        sql.NullString
		address     sql.NullString
		city        sql.NullString
		phone       sql.NullString
		parkingInfo sql.NullString
		latitude    sql.NullFloat64
		longitude   sql.NullFloat64
		isActive    nullBitBool
	)
	err := r.q(ctx).QueryRowContext(ctx, query, id).Scan(
		&rec.ID, &name, &address, &city, &phone, &parkingInfo, &latitude, &longitude, &isActive,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get cinema for update: %w", err)
	}
	rec.Name = nullStringPtr(name)
	rec.Address = nullStringPtr(address)
	rec.City = nullStringPtr(city)
	rec.Phone = nullStringPtr(phone)
	rec.ParkingInfo = nullStringPtr(parkingInfo)
	rec.Latitude = nullFloat64Ptr(latitude)
	rec.Longitude = nullFloat64Ptr(longitude)
	rec.IsActive = isActive.Ptr()
	return &rec, nil
}

func (r *SQLRepository) CreateCinema(ctx context.Context, rec CinemaRecord) (int64, error) {
	const query = "INSERT INTO cinemas (name, address, city, phone, parking_info, latitude, longitude, is_active, is_deleted) " +
		"VALUES (?, ?, ?, ?, ?, ?, ?, CASE ? WHEN 1 THEN b'1' WHEN 0 THEN b'0' ELSE NULL END, b'0')"
	res, err := r.q(ctx).ExecContext(
		ctx,
		query,
		nullStringArg(rec.Name),
		nullStringArg(rec.Address),
		nullStringArg(rec.City),
		nullStringArg(rec.Phone),
		nullStringArg(rec.ParkingInfo),
		nullFloat64Arg(rec.Latitude),
		nullFloat64Arg(rec.Longitude),
		nullBitArg(rec.IsActive),
	)
	if err != nil {
		return 0, fmt.Errorf("create cinema: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("cinema last insert id: %w", err)
	}
	return id, nil
}

func (r *SQLRepository) UpdateCinema(ctx context.Context, rec CinemaRecord) error {
	const query = "UPDATE cinemas SET name = ?, address = ?, city = ?, phone = ?, parking_info = ?, " +
		"latitude = ?, longitude = ?, is_active = CASE ? WHEN 1 THEN b'1' WHEN 0 THEN b'0' ELSE NULL END " +
		"WHERE id = ?"
	_, err := r.q(ctx).ExecContext(
		ctx,
		query,
		nullStringArg(rec.Name),
		nullStringArg(rec.Address),
		nullStringArg(rec.City),
		nullStringArg(rec.Phone),
		nullStringArg(rec.ParkingInfo),
		nullFloat64Arg(rec.Latitude),
		nullFloat64Arg(rec.Longitude),
		nullBitArg(rec.IsActive),
		rec.ID,
	)
	if err != nil {
		return fmt.Errorf("update cinema: %w", err)
	}
	return nil
}

func (r *SQLRepository) LockRoomIDsByCinema(ctx context.Context, cinemaID int64) ([]int64, error) {
	const query = "SELECT id FROM rooms WHERE cinema_id = ? AND is_deleted = b'0' ORDER BY id ASC FOR UPDATE"
	rows, err := r.q(ctx).QueryContext(ctx, query, cinemaID)
	if err != nil {
		return nil, fmt.Errorf("lock room ids by cinema: %w", err)
	}
	defer rows.Close()

	ids := make([]int64, 0)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan locked room id: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate locked room ids: %w", err)
	}
	return ids, nil
}

func (r *SQLRepository) SoftDeleteSeatsByCinema(ctx context.Context, cinemaID int64, deletedAt time.Time) error {
	const query = "UPDATE seats s JOIN rooms r ON r.id = s.room_id " +
		"SET s.is_deleted = b'1', s.deleted_at = ?, s.is_active = b'0' " +
		"WHERE r.cinema_id = ?"
	if _, err := r.q(ctx).ExecContext(ctx, query, deletedAt, cinemaID); err != nil {
		return fmt.Errorf("soft delete seats by cinema: %w", err)
	}
	return nil
}

func (r *SQLRepository) SoftDeleteRoomsByCinema(ctx context.Context, cinemaID int64, deletedAt time.Time) error {
	const query = "UPDATE rooms SET is_deleted = b'1', deleted_at = ?, is_active = b'0' WHERE cinema_id = ?"
	if _, err := r.q(ctx).ExecContext(ctx, query, deletedAt, cinemaID); err != nil {
		return fmt.Errorf("soft delete rooms by cinema: %w", err)
	}
	return nil
}

func (r *SQLRepository) SoftDeleteCinema(ctx context.Context, id int64, deletedAt time.Time) error {
	const query = "UPDATE cinemas SET is_deleted = b'1', deleted_at = ?, is_active = b'0' WHERE id = ?"
	if _, err := r.q(ctx).ExecContext(ctx, query, deletedAt, id); err != nil {
		return fmt.Errorf("soft delete cinema: %w", err)
	}
	return nil
}

// --- Rooms / Screens ---

const roomSelectCols = "id, cinema_id, name, room_type, capacity, " +
	"CASE WHEN is_active IS NULL THEN NULL WHEN is_active = b'1' THEN 1 ELSE 0 END AS is_active"

func scanRoom(scanner interface{ Scan(dest ...any) error }) (RoomRecord, error) {
	var (
		rec      RoomRecord
		cinemaID sql.NullInt64
		isActive nullBitBool
	)
	if err := scanner.Scan(&rec.ID, &cinemaID, &rec.Name, &rec.RoomType, &rec.Capacity, &isActive); err != nil {
		return RoomRecord{}, err
	}
	rec.CinemaID = nullInt64Ptr(cinemaID)
	rec.IsActive = isActive.Ptr()
	return rec, nil
}

func (r *SQLRepository) ListRooms(ctx context.Context) ([]RoomRecord, error) {
	query := "SELECT " + roomSelectCols + " FROM rooms WHERE is_deleted = b'0' ORDER BY id ASC"
	rows, err := r.q(ctx).QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list rooms: %w", err)
	}
	defer rows.Close()

	out := make([]RoomRecord, 0)
	for rows.Next() {
		rec, err := scanRoom(rows)
		if err != nil {
			return nil, fmt.Errorf("scan room: %w", err)
		}
		out = append(out, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate rooms: %w", err)
	}
	return out, nil
}

func (r *SQLRepository) GetRoomByID(ctx context.Context, id int64) (*RoomRecord, error) {
	return r.getRoom(ctx, "SELECT "+roomSelectCols+" FROM rooms WHERE id = ? AND is_deleted = b'0'", id)
}

func (r *SQLRepository) GetRoomByIDForUpdate(ctx context.Context, id int64) (*RoomRecord, error) {
	return r.getRoom(ctx, "SELECT "+roomSelectCols+" FROM rooms WHERE id = ? AND is_deleted = b'0' FOR UPDATE", id)
}

func (r *SQLRepository) getRoom(ctx context.Context, query string, id int64) (*RoomRecord, error) {
	rec, err := scanRoom(r.q(ctx).QueryRowContext(ctx, query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get room: %w", err)
	}
	return &rec, nil
}

// LockRoomsByIDs locks the given room IDs in deterministic ascending order (caller passes sorted unique IDs).
func (r *SQLRepository) LockRoomsByIDs(ctx context.Context, ids []int64) (map[int64]RoomRecord, error) {
	out := make(map[int64]RoomRecord, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	query := "SELECT " + roomSelectCols + " FROM rooms WHERE id IN (" + makePlaceholders(len(ids)) + ") AND is_deleted = b'0' ORDER BY id ASC FOR UPDATE"
	rows, err := r.q(ctx).QueryContext(ctx, query, int64Args(ids)...)
	if err != nil {
		return nil, fmt.Errorf("lock rooms by ids: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		rec, err := scanRoom(rows)
		if err != nil {
			return nil, fmt.Errorf("scan locked room: %w", err)
		}
		out[rec.ID] = rec
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate locked rooms: %w", err)
	}
	return out, nil
}

func (r *SQLRepository) CountSeatsByRoom(ctx context.Context, roomID int64) (int64, error) {
	var count int64
	if err := r.q(ctx).QueryRowContext(ctx, "SELECT COUNT(*) FROM seats WHERE room_id = ? AND is_deleted = b'0'", roomID).Scan(&count); err != nil {
		return 0, fmt.Errorf("count seats by room: %w", err)
	}
	return count, nil
}

// CountSeatsByCinema preserves Java SeatRepository.countByRoomCinemaIdAndIsDeletedFalse (does not filter r.is_deleted).
func (r *SQLRepository) CountSeatsByCinema(ctx context.Context, cinemaID int64) (int64, error) {
	const query = "SELECT COUNT(*) FROM seats s JOIN rooms r ON r.id = s.room_id WHERE r.cinema_id = ? AND s.is_deleted = b'0'"
	var count int64
	if err := r.q(ctx).QueryRowContext(ctx, query, cinemaID).Scan(&count); err != nil {
		return 0, fmt.Errorf("count seats by cinema: %w", err)
	}
	return count, nil
}

func (r *SQLRepository) CreateRoom(ctx context.Context, rec RoomRecord) (int64, error) {
	const query = "INSERT INTO rooms (cinema_id, name, room_type, capacity, is_active, is_deleted) " +
		"VALUES (?, ?, ?, ?, CASE ? WHEN 1 THEN b'1' WHEN 0 THEN b'0' ELSE NULL END, b'0')"
	res, err := r.q(ctx).ExecContext(
		ctx,
		query,
		nullInt64Arg(rec.CinemaID),
		rec.Name,
		rec.RoomType,
		rec.Capacity,
		nullBitArg(rec.IsActive),
	)
	if err != nil {
		return 0, fmt.Errorf("create room: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("room last insert id: %w", err)
	}
	return id, nil
}

func (r *SQLRepository) UpdateRoom(ctx context.Context, rec RoomRecord) error {
	const query = "UPDATE rooms SET cinema_id = ?, name = ?, room_type = ?, capacity = ?, " +
		"is_active = CASE ? WHEN 1 THEN b'1' WHEN 0 THEN b'0' ELSE NULL END WHERE id = ?"
	_, err := r.q(ctx).ExecContext(
		ctx,
		query,
		nullInt64Arg(rec.CinemaID),
		rec.Name,
		rec.RoomType,
		rec.Capacity,
		nullBitArg(rec.IsActive),
		rec.ID,
	)
	if err != nil {
		return fmt.Errorf("update room: %w", err)
	}
	return nil
}

func (r *SQLRepository) SoftDeleteSeatsByRoom(ctx context.Context, roomID int64, deletedAt time.Time) error {
	const query = "UPDATE seats SET is_deleted = b'1', deleted_at = ?, is_active = b'0' WHERE room_id = ?"
	if _, err := r.q(ctx).ExecContext(ctx, query, deletedAt, roomID); err != nil {
		return fmt.Errorf("soft delete seats by room: %w", err)
	}
	return nil
}

func (r *SQLRepository) SoftDeleteRoom(ctx context.Context, id int64, deletedAt time.Time) error {
	const query = "UPDATE rooms SET is_deleted = b'1', deleted_at = ?, is_active = b'0' WHERE id = ?"
	if _, err := r.q(ctx).ExecContext(ctx, query, deletedAt, id); err != nil {
		return fmt.Errorf("soft delete room: %w", err)
	}
	return nil
}

// --- Soft-delete preview blocking queries ---

func (r *SQLRepository) ListBlockingShowtimesByRoom(ctx context.Context, roomID int64, now time.Time) ([]domain.ShowtimeDeleteConstraint, error) {
	const query = "SELECT s.id, r.id, r.name, m.title, s.start_time, s.status " +
		"FROM showtimes s " +
		"JOIN rooms r ON r.id = s.room_id " +
		"JOIN movies m ON m.id = s.movie_id " +
		"WHERE r.id = ? AND s.status <> 'CANCELLED' AND s.end_time >= ? " +
		"ORDER BY s.start_time ASC"
	return r.listBlockingShowtimes(ctx, query, roomID, now)
}

func (r *SQLRepository) ListBlockingShowtimesByCinema(ctx context.Context, cinemaID int64, now time.Time) ([]domain.ShowtimeDeleteConstraint, error) {
	const query = "SELECT s.id, r.id, r.name, m.title, s.start_time, s.status " +
		"FROM showtimes s " +
		"JOIN rooms r ON r.id = s.room_id " +
		"JOIN movies m ON m.id = s.movie_id " +
		"WHERE r.cinema_id = ? AND s.status <> 'CANCELLED' AND s.end_time >= ? " +
		"ORDER BY s.start_time ASC"
	return r.listBlockingShowtimes(ctx, query, cinemaID, now)
}

func (r *SQLRepository) listBlockingShowtimes(ctx context.Context, query string, id int64, now time.Time) ([]domain.ShowtimeDeleteConstraint, error) {
	rows, err := r.q(ctx).QueryContext(ctx, query, id, now)
	if err != nil {
		return nil, fmt.Errorf("list blocking showtimes: %w", err)
	}
	defer rows.Close()

	out := make([]domain.ShowtimeDeleteConstraint, 0)
	for rows.Next() {
		var (
			showtimeID int64
			roomID     int64
			roomName   string
			movieTitle string
			startTime  time.Time
			status     string
		)
		if err := rows.Scan(&showtimeID, &roomID, &roomName, &movieTitle, &startTime, &status); err != nil {
			return nil, fmt.Errorf("scan blocking showtime: %w", err)
		}
		sid := showtimeID
		rid := roomID
		out = append(out, domain.ShowtimeDeleteConstraint{
			ShowtimeID: &sid,
			RoomID:     &rid,
			RoomName:   roomName,
			MovieTitle: movieTitle,
			StartTime:  httpx.FormatTimestamp(startTime),
			Status:     status,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate blocking showtimes: %w", err)
	}
	return out, nil
}

func (r *SQLRepository) ListBlockingTicketsByRoom(ctx context.Context, roomID int64) ([]domain.TicketDeleteConstraint, error) {
	const query = "SELECT t.id, t.ticket_code, st.id, r.id, r.name, m.title, st.start_time, t.status " +
		"FROM tickets t " +
		"JOIN booking_details bd ON bd.id = t.booking_detail_id " +
		"JOIN showtime_seats ss ON ss.id = bd.showtime_seat_id " +
		"JOIN showtimes st ON st.id = ss.showtime_id " +
		"JOIN rooms r ON r.id = st.room_id " +
		"JOIN movies m ON m.id = st.movie_id " +
		"WHERE r.id = ? AND t.status IN ('VALID', 'USED', 'EXPIRED') " +
		"ORDER BY st.start_time ASC, t.id ASC"
	return r.listBlockingTickets(ctx, query, roomID)
}

func (r *SQLRepository) ListBlockingTicketsByCinema(ctx context.Context, cinemaID int64) ([]domain.TicketDeleteConstraint, error) {
	const query = "SELECT t.id, t.ticket_code, st.id, r.id, r.name, m.title, st.start_time, t.status " +
		"FROM tickets t " +
		"JOIN booking_details bd ON bd.id = t.booking_detail_id " +
		"JOIN showtime_seats ss ON ss.id = bd.showtime_seat_id " +
		"JOIN showtimes st ON st.id = ss.showtime_id " +
		"JOIN rooms r ON r.id = st.room_id " +
		"JOIN movies m ON m.id = st.movie_id " +
		"WHERE r.cinema_id = ? AND t.status IN ('VALID', 'USED', 'EXPIRED') " +
		"ORDER BY st.start_time ASC, t.id ASC"
	return r.listBlockingTickets(ctx, query, cinemaID)
}

func (r *SQLRepository) listBlockingTickets(ctx context.Context, query string, id int64) ([]domain.TicketDeleteConstraint, error) {
	rows, err := r.q(ctx).QueryContext(ctx, query, id)
	if err != nil {
		return nil, fmt.Errorf("list blocking tickets: %w", err)
	}
	defer rows.Close()

	out := make([]domain.TicketDeleteConstraint, 0)
	for rows.Next() {
		var (
			ticketID   int64
			ticketCode string
			showtimeID int64
			roomID     int64
			roomName   string
			movieTitle string
			startTime  time.Time
			status     string
		)
		if err := rows.Scan(&ticketID, &ticketCode, &showtimeID, &roomID, &roomName, &movieTitle, &startTime, &status); err != nil {
			return nil, fmt.Errorf("scan blocking ticket: %w", err)
		}
		tid := ticketID
		sid := showtimeID
		rid := roomID
		out = append(out, domain.TicketDeleteConstraint{
			TicketID:   &tid,
			TicketCode: ticketCode,
			ShowtimeID: &sid,
			RoomID:     &rid,
			RoomName:   roomName,
			MovieTitle: movieTitle,
			StartTime:  httpx.FormatTimestamp(startTime),
			Status:     status,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate blocking tickets: %w", err)
	}
	return out, nil
}

// --- Seats ---

const seatSelectBase = "SELECT s.id, s.room_id, s.seat_row, s.seat_number, s.seat_type_id, st.name, " +
	"CASE WHEN s.is_active IS NULL THEN NULL WHEN s.is_active = b'1' THEN 1 ELSE 0 END AS is_active " +
	"FROM seats s LEFT JOIN seat_types st ON st.id = s.seat_type_id "

func scanSeat(scanner interface{ Scan(dest ...any) error }) (SeatRecord, error) {
	var (
		rec          SeatRecord
		roomID       sql.NullInt64
		row          sql.NullString
		seatNumber   sql.NullInt64
		seatTypeID   sql.NullInt64
		seatTypeName sql.NullString
		isActive     nullBitBool
	)
	if err := scanner.Scan(&rec.ID, &roomID, &row, &seatNumber, &seatTypeID, &seatTypeName, &isActive); err != nil {
		return SeatRecord{}, err
	}
	rec.RoomID = nullInt64Ptr(roomID)
	rec.Row = nullStringPtr(row)
	rec.SeatNumber = nullIntPtr(seatNumber)
	rec.SeatTypeID = nullInt64Ptr(seatTypeID)
	rec.SeatTypeName = nullStringPtr(seatTypeName)
	rec.IsActive = isActive.Ptr()
	return rec, nil
}

func (r *SQLRepository) ListSeats(ctx context.Context) ([]SeatRecord, error) {
	return r.listSeats(ctx, seatSelectBase+"WHERE s.is_deleted = b'0' ORDER BY s.id ASC")
}

func (r *SQLRepository) ListSeatsByRoom(ctx context.Context, roomID int64) ([]SeatRecord, error) {
	return r.listSeats(ctx, seatSelectBase+"WHERE s.room_id = ? AND s.is_deleted = b'0' ORDER BY s.seat_row ASC, s.seat_number ASC", roomID)
}

func (r *SQLRepository) listSeats(ctx context.Context, query string, args ...any) ([]SeatRecord, error) {
	rows, err := r.q(ctx).QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list seats: %w", err)
	}
	defer rows.Close()

	out := make([]SeatRecord, 0)
	for rows.Next() {
		rec, err := scanSeat(rows)
		if err != nil {
			return nil, fmt.Errorf("scan seat: %w", err)
		}
		out = append(out, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate seats: %w", err)
	}
	return out, nil
}

func (r *SQLRepository) GetSeatByID(ctx context.Context, id int64) (*SeatRecord, error) {
	return r.getSeat(ctx, seatSelectBase+"WHERE s.id = ? AND s.is_deleted = b'0'", id)
}

func (r *SQLRepository) GetSeatByIDForUpdate(ctx context.Context, id int64) (*SeatRecord, error) {
	return r.getSeat(ctx, seatSelectBase+"WHERE s.id = ? AND s.is_deleted = b'0' FOR UPDATE", id)
}

func (r *SQLRepository) getSeat(ctx context.Context, query string, id int64) (*SeatRecord, error) {
	rec, err := scanSeat(r.q(ctx).QueryRowContext(ctx, query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get seat: %w", err)
	}
	return &rec, nil
}

func (r *SQLRepository) PeekSeatRoomID(ctx context.Context, id int64) (bool, *int64, error) {
	var roomID sql.NullInt64
	err := r.q(ctx).QueryRowContext(ctx, "SELECT room_id FROM seats WHERE id = ? AND is_deleted = b'0'", id).Scan(&roomID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil, nil
	}
	if err != nil {
		return false, nil, fmt.Errorf("peek seat room id: %w", err)
	}
	return true, nullInt64Ptr(roomID), nil
}

func (r *SQLRepository) ExistsSeatDuplicate(ctx context.Context, roomID int64, row string, seatNumber int) (bool, error) {
	const query = "SELECT EXISTS(SELECT 1 FROM seats WHERE room_id = ? AND LOWER(seat_row) = LOWER(?) AND seat_number = ? AND is_deleted = b'0')"
	var exists bool
	if err := r.q(ctx).QueryRowContext(ctx, query, roomID, row, seatNumber).Scan(&exists); err != nil {
		return false, fmt.Errorf("check seat duplicate: %w", err)
	}
	return exists, nil
}

func (r *SQLRepository) ExistsSeatDuplicateExclID(ctx context.Context, roomID int64, row string, seatNumber int, excludeID int64) (bool, error) {
	const query = "SELECT EXISTS(SELECT 1 FROM seats WHERE room_id = ? AND LOWER(seat_row) = LOWER(?) AND seat_number = ? AND is_deleted = b'0' AND id <> ?)"
	var exists bool
	if err := r.q(ctx).QueryRowContext(ctx, query, roomID, row, seatNumber, excludeID).Scan(&exists); err != nil {
		return false, fmt.Errorf("check seat duplicate excl id: %w", err)
	}
	return exists, nil
}

func (r *SQLRepository) HasHeldOrBookedShowtimeSeat(ctx context.Context, seatID int64) (bool, error) {
	const query = "SELECT EXISTS(SELECT 1 FROM showtime_seats WHERE seat_id = ? AND status IN ('HELD', 'BOOKED'))"
	var exists bool
	if err := r.q(ctx).QueryRowContext(ctx, query, seatID).Scan(&exists); err != nil {
		return false, fmt.Errorf("check held or booked showtime seat: %w", err)
	}
	return exists, nil
}

func (r *SQLRepository) CreateSeat(ctx context.Context, rec SeatRecord) (int64, error) {
	const query = "INSERT INTO seats (room_id, seat_row, seat_number, seat_type_id, is_active, is_deleted) " +
		"VALUES (?, ?, ?, ?, CASE ? WHEN 1 THEN b'1' WHEN 0 THEN b'0' ELSE NULL END, b'0')"
	res, err := r.q(ctx).ExecContext(
		ctx,
		query,
		nullInt64Arg(rec.RoomID),
		nullStringArg(rec.Row),
		nullIntArg(rec.SeatNumber),
		nullInt64Arg(rec.SeatTypeID),
		nullBitArg(rec.IsActive),
	)
	if err != nil {
		return 0, fmt.Errorf("create seat: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("seat last insert id: %w", err)
	}
	return id, nil
}

func (r *SQLRepository) UpdateSeat(ctx context.Context, rec SeatRecord) error {
	const query = "UPDATE seats SET room_id = ?, seat_row = ?, seat_number = ?, seat_type_id = ?, " +
		"is_active = CASE ? WHEN 1 THEN b'1' WHEN 0 THEN b'0' ELSE NULL END WHERE id = ?"
	_, err := r.q(ctx).ExecContext(
		ctx,
		query,
		nullInt64Arg(rec.RoomID),
		nullStringArg(rec.Row),
		nullIntArg(rec.SeatNumber),
		nullInt64Arg(rec.SeatTypeID),
		nullBitArg(rec.IsActive),
		rec.ID,
	)
	if err != nil {
		return fmt.Errorf("update seat: %w", err)
	}
	return nil
}

func (r *SQLRepository) SoftDeleteSeat(ctx context.Context, id int64, deletedAt time.Time) error {
	const query = "UPDATE seats SET is_deleted = b'1', deleted_at = ?, is_active = b'0' WHERE id = ?"
	if _, err := r.q(ctx).ExecContext(ctx, query, deletedAt, id); err != nil {
		return fmt.Errorf("soft delete seat: %w", err)
	}
	return nil
}

// --- Seat Types ---

func (r *SQLRepository) ListSeatTypes(ctx context.Context) ([]SeatTypeRecord, error) {
	rows, err := r.q(ctx).QueryContext(ctx, "SELECT id, name, extra_price FROM seat_types ORDER BY id ASC")
	if err != nil {
		return nil, fmt.Errorf("list seat types: %w", err)
	}
	defer rows.Close()

	out := make([]SeatTypeRecord, 0)
	for rows.Next() {
		var (
			rec        SeatTypeRecord
			extraPrice decimalInt64
		)
		if err := rows.Scan(&rec.ID, &rec.Name, &extraPrice); err != nil {
			return nil, fmt.Errorf("scan seat type: %w", err)
		}
		rec.ExtraPrice = int64(extraPrice)
		out = append(out, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate seat types: %w", err)
	}
	return out, nil
}

func (r *SQLRepository) GetSeatTypeByName(ctx context.Context, name string) (*SeatTypeRecord, error) {
	var (
		rec        SeatTypeRecord
		extraPrice decimalInt64
	)
	err := r.q(ctx).QueryRowContext(ctx, "SELECT id, name, extra_price FROM seat_types WHERE name = ?", name).
		Scan(&rec.ID, &rec.Name, &extraPrice)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get seat type by name: %w", err)
	}
	rec.ExtraPrice = int64(extraPrice)
	return &rec, nil
}

// --- Showtimes & Pricing ---

const showtimeSelectAllQuery = "SELECT s.id, s.movie_id, s.room_id, r.name, c.id, c.name, c.address, " +
	"s.start_time, s.end_time, s.base_price, s.status, s.created_at, m.title " +
	"FROM showtimes s " +
	"JOIN movies m ON m.id = s.movie_id " +
	"JOIN rooms r ON r.id = s.room_id " +
	"JOIN cinemas c ON c.id = r.cinema_id " +
	"WHERE r.is_deleted = b'0' AND c.is_deleted = b'0' " +
	"ORDER BY s.start_time DESC"

func (r *SQLRepository) ListAllShowtimes(ctx context.Context) ([]catalog.ShowtimeRecord, error) {
	rows, err := r.q(ctx).QueryContext(ctx, showtimeSelectAllQuery)
	if err != nil {
		return nil, fmt.Errorf("list all showtimes: %w", err)
	}
	defer rows.Close()

	out := make([]catalog.ShowtimeRecord, 0)
	for rows.Next() {
		var (
			rec        catalog.ShowtimeRecord
			basePrice  decimalInt64
			status     sql.NullString
			createdAt  sql.NullTime
			movieTitle sql.NullString
		)
		if err := rows.Scan(
			&rec.ID, &rec.MovieID, &rec.RoomID, &rec.RoomName,
			&rec.CinemaID, &rec.CinemaName, &rec.CinemaAddress,
			&rec.StartTime, &rec.EndTime, &basePrice, &status, &createdAt, &movieTitle,
		); err != nil {
			return nil, fmt.Errorf("scan showtime: %w", err)
		}
		rec.BasePrice = int64(basePrice)
		if status.Valid {
			if parsed, parseErr := domain.ParseShowtimeStatus(status.String); parseErr == nil {
				rec.StoredStatus = &parsed
			}
		}
		rec.CreatedAt = nullTimestampPtr(createdAt)
		rec.MovieTitle = nullStringPtr(movieTitle)
		out = append(out, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate showtimes: %w", err)
	}
	return out, nil
}

func (r *SQLRepository) GetMovieScheduleInfo(ctx context.Context, id int64) (*MovieScheduleInfo, error) {
	const query = "SELECT id, title, duration_minutes, release_date, end_date FROM movies WHERE id = ?"
	var (
		info        MovieScheduleInfo
		duration    sql.NullInt64
		releaseDate sql.NullTime
		endDate     sql.NullTime
	)
	err := r.q(ctx).QueryRowContext(ctx, query, id).Scan(&info.ID, &info.Title, &duration, &releaseDate, &endDate)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get movie schedule info: %w", err)
	}
	info.DurationMinutes = nullIntPtr(duration)
	info.ReleaseDate = nullDatePtr(releaseDate)
	info.EndDate = nullDatePtr(endDate)
	return &info, nil
}

func (r *SQLRepository) PeekShowtimeRoomID(ctx context.Context, id int64) (bool, int64, error) {
	var roomID int64
	err := r.q(ctx).QueryRowContext(ctx, "SELECT room_id FROM showtimes WHERE id = ?", id).Scan(&roomID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, 0, nil
	}
	if err != nil {
		return false, 0, fmt.Errorf("peek showtime room id: %w", err)
	}
	return true, roomID, nil
}

func (r *SQLRepository) GetShowtimeForUpdate(ctx context.Context, id int64) (*ShowtimeWriteRecord, error) {
	const query = "SELECT id, movie_id, room_id, start_time, end_time, base_price, status, created_at FROM showtimes WHERE id = ? FOR UPDATE"
	var (
		rec       ShowtimeWriteRecord
		basePrice decimalInt64
		status    sql.NullString
		createdAt sql.NullTime
	)
	err := r.q(ctx).QueryRowContext(ctx, query, id).Scan(
		&rec.ID, &rec.MovieID, &rec.RoomID, &rec.StartTime, &rec.EndTime, &basePrice, &status, &createdAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get showtime for update: %w", err)
	}
	rec.BasePrice = int64(basePrice)
	if status.Valid {
		parsed, parseErr := domain.ParseShowtimeStatus(status.String)
		if parseErr != nil {
			return nil, fmt.Errorf("parse showtime status: %w", parseErr)
		}
		rec.Status = &parsed
	}
	if createdAt.Valid {
		rec.CreatedAt = createdAt.Time
	}
	return &rec, nil
}

func (r *SQLRepository) ExistsShowtimeOverlap(ctx context.Context, roomID int64, endTime, startTime time.Time) (bool, error) {
	const query = "SELECT EXISTS(SELECT 1 FROM showtimes WHERE room_id = ? AND status <> 'CANCELLED' AND start_time < ? AND end_time > ?)"
	var exists bool
	if err := r.q(ctx).QueryRowContext(ctx, query, roomID, endTime, startTime).Scan(&exists); err != nil {
		return false, fmt.Errorf("check showtime overlap: %w", err)
	}
	return exists, nil
}

func (r *SQLRepository) ExistsShowtimeOverlapExclID(ctx context.Context, roomID, excludeID int64, endTime, startTime time.Time) (bool, error) {
	const query = "SELECT EXISTS(SELECT 1 FROM showtimes WHERE room_id = ? AND id <> ? AND status <> 'CANCELLED' AND start_time < ? AND end_time > ?)"
	var exists bool
	if err := r.q(ctx).QueryRowContext(ctx, query, roomID, excludeID, endTime, startTime).Scan(&exists); err != nil {
		return false, fmt.Errorf("check showtime overlap excl id: %w", err)
	}
	return exists, nil
}

func (r *SQLRepository) HasBookingsForShowtime(ctx context.Context, showtimeID int64) (bool, error) {
	var exists bool
	if err := r.q(ctx).QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM bookings WHERE showtime_id = ?)", showtimeID).Scan(&exists); err != nil {
		return false, fmt.Errorf("check showtime bookings: %w", err)
	}
	return exists, nil
}

func (r *SQLRepository) CreateShowtime(ctx context.Context, rec ShowtimeWriteRecord) (int64, error) {
	const query = "INSERT INTO showtimes (movie_id, room_id, start_time, end_time, base_price, status, created_at) " +
		"VALUES (?, ?, ?, ?, ?, 'SCHEDULED', ?)"
	res, err := r.q(ctx).ExecContext(ctx, query, rec.MovieID, rec.RoomID, rec.StartTime, rec.EndTime, rec.BasePrice, rec.CreatedAt)
	if err != nil {
		return 0, fmt.Errorf("create showtime: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("showtime last insert id: %w", err)
	}
	return id, nil
}

// ListSeatsForShowtimeInit returns active, non-deleted seats for showtime seat initialization.
func (r *SQLRepository) ListSeatsForShowtimeInit(ctx context.Context, roomID int64) ([]SeatInitRow, error) {
	const query = "SELECT s.id, s.seat_type_id, st.extra_price " +
		"FROM seats s LEFT JOIN seat_types st ON st.id = s.seat_type_id " +
		"WHERE s.room_id = ? AND s.is_deleted = b'0' AND (s.is_active IS NULL OR s.is_active != b'0') ORDER BY s.id ASC"
	rows, err := r.q(ctx).QueryContext(ctx, query, roomID)
	if err != nil {
		return nil, fmt.Errorf("list seats for showtime init: %w", err)
	}
	defer rows.Close()

	out := make([]SeatInitRow, 0)
	for rows.Next() {
		var (
			row        SeatInitRow
			seatTypeID sql.NullInt64
			extraPrice nullDecimalInt64
		)
		if err := rows.Scan(&row.SeatID, &seatTypeID, &extraPrice); err != nil {
			return nil, fmt.Errorf("scan seat for showtime init: %w", err)
		}
		row.SeatTypeID = nullInt64Ptr(seatTypeID)
		row.ExtraPrice = extraPrice.Int64
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate seats for showtime init: %w", err)
	}
	return out, nil
}

func (r *SQLRepository) InsertShowtimeSeats(ctx context.Context, rows []ShowtimeSeatInsert) error {
	if len(rows) == 0 {
		return nil
	}
	for start := 0; start < len(rows); start += showtimeSeatInsertBatchSz {
		end := start + showtimeSeatInsertBatchSz
		if end > len(rows) {
			end = len(rows)
		}
		chunk := rows[start:end]
		var sb strings.Builder
		sb.WriteString("INSERT INTO showtime_seats (showtime_id, seat_id, status, price) VALUES ")
		args := make([]any, 0, len(chunk)*3)
		for i, item := range chunk {
			if i > 0 {
				sb.WriteByte(',')
			}
			sb.WriteString("(?, ?, 'AVAILABLE', ?)")
			args = append(args, item.ShowtimeID, item.SeatID, item.Price)
		}
		if _, err := r.q(ctx).ExecContext(ctx, sb.String(), args...); err != nil {
			return fmt.Errorf("insert showtime seats: %w", err)
		}
	}
	return nil
}

func (r *SQLRepository) UpdateShowtime(ctx context.Context, rec ShowtimeWriteRecord) error {
	const query = "UPDATE showtimes SET movie_id = ?, room_id = ?, start_time = ?, end_time = ?, base_price = ?, status = ? WHERE id = ?"
	_, err := r.q(ctx).ExecContext(
		ctx,
		query,
		rec.MovieID,
		rec.RoomID,
		rec.StartTime,
		rec.EndTime,
		rec.BasePrice,
		nullShowtimeStatusArg(rec.Status),
		rec.ID,
	)
	if err != nil {
		return fmt.Errorf("update showtime: %w", err)
	}
	return nil
}

func (r *SQLRepository) ListShowtimeSeatPrices(ctx context.Context, showtimeID int64) ([]ShowtimeSeatPriceRow, error) {
	const query = "SELECT ss.id, ss.status, s.seat_type_id, st.extra_price " +
		"FROM showtime_seats ss " +
		"JOIN seats s ON s.id = ss.seat_id " +
		"LEFT JOIN seat_types st ON st.id = s.seat_type_id " +
		"WHERE ss.showtime_id = ? ORDER BY ss.id ASC"
	rows, err := r.q(ctx).QueryContext(ctx, query, showtimeID)
	if err != nil {
		return nil, fmt.Errorf("list showtime seat prices: %w", err)
	}
	defer rows.Close()

	out := make([]ShowtimeSeatPriceRow, 0)
	for rows.Next() {
		var (
			row        ShowtimeSeatPriceRow
			statusRaw  string
			seatTypeID sql.NullInt64
			extraPrice nullDecimalInt64
		)
		if err := rows.Scan(&row.ShowtimeSeatID, &statusRaw, &seatTypeID, &extraPrice); err != nil {
			return nil, fmt.Errorf("scan showtime seat price row: %w", err)
		}
		parsedStatus, err := domain.ParseShowtimeSeatStatus(statusRaw)
		if err != nil {
			return nil, fmt.Errorf("parse showtime seat status: %w", err)
		}
		row.Status = parsedStatus
		row.SeatTypeID = nullInt64Ptr(seatTypeID)
		row.ExtraPrice = extraPrice.Int64
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate showtime seat prices: %w", err)
	}
	return out, nil
}

func (r *SQLRepository) UpdateShowtimeSeatPrice(ctx context.Context, showtimeSeatID, price int64) error {
	if _, err := r.q(ctx).ExecContext(ctx, "UPDATE showtime_seats SET price = ? WHERE id = ?", price, showtimeSeatID); err != nil {
		return fmt.Errorf("update showtime seat price: %w", err)
	}
	return nil
}

func (r *SQLRepository) DeleteShowtimeSeatsByShowtime(ctx context.Context, showtimeID int64) error {
	if _, err := r.q(ctx).ExecContext(ctx, "DELETE FROM showtime_seats WHERE showtime_id = ?", showtimeID); err != nil {
		return fmt.Errorf("delete showtime seats: %w", err)
	}
	return nil
}

func (r *SQLRepository) DeleteShowtime(ctx context.Context, showtimeID int64) error {
	if _, err := r.q(ctx).ExecContext(ctx, "DELETE FROM showtimes WHERE id = ?", showtimeID); err != nil {
		return fmt.Errorf("delete showtime: %w", err)
	}
	return nil
}

func (r *SQLRepository) FindPriceSurcharge(
	ctx context.Context,
	dayType domain.PriceDayType,
	timeSlot domain.TimeSlot,
	seatTypeID int64,
	hallTypeDB string,
) (int64, error) {
	const query = "SELECT surcharge_amount FROM price_configs WHERE day_type = ? AND time_slot = ? AND seat_type_id = ? AND hall_type = ?"
	var surcharge nullDecimalInt64
	err := r.q(ctx).QueryRowContext(ctx, query, string(dayType), string(timeSlot), seatTypeID, hallTypeDB).Scan(&surcharge)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("find price surcharge: %w", err)
	}
	if !surcharge.Valid {
		return 0, nil
	}
	return surcharge.Int64, nil
}

// --- SQL helpers ---

type decimalInt64 int64

func (d *decimalInt64) Scan(src any) error {
	if src == nil {
		return errors.New("cannot scan NULL into decimalInt64")
	}
	switch v := src.(type) {
	case int64:
		*d = decimalInt64(v)
		return nil
	case uint64:
		val := int64(v)
		if val < 0 {
			return fmt.Errorf("decimalInt64 overflow for uint64 %d", v)
		}
		*d = decimalInt64(val)
		return nil
	case []byte:
		return d.parseString(string(v))
	case string:
		return d.parseString(v)
	default:
		return fmt.Errorf("cannot scan %T into decimalInt64", src)
	}
}

func (d *decimalInt64) parseString(raw string) error {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return errors.New("cannot scan empty string into decimalInt64")
	}
	if val, err := strconv.ParseInt(trimmed, 10, 64); err == nil {
		*d = decimalInt64(val)
		return nil
	}
	rat, ok := new(big.Rat).SetString(trimmed)
	if !ok {
		return fmt.Errorf("cannot parse %q as decimalInt64", raw)
	}
	if !rat.IsInt() {
		return fmt.Errorf("decimalInt64 requires whole integer, got %q", raw)
	}
	num := rat.Num()
	if !num.IsInt64() {
		return fmt.Errorf("decimalInt64 overflow for %q", raw)
	}
	*d = decimalInt64(num.Int64())
	return nil
}

type nullDecimalInt64 struct {
	Int64 int64
	Valid bool
}

func (n *nullDecimalInt64) Scan(src any) error {
	if src == nil {
		n.Int64 = 0
		n.Valid = false
		return nil
	}
	var d decimalInt64
	if err := d.Scan(src); err != nil {
		return err
	}
	n.Int64 = int64(d)
	n.Valid = true
	return nil
}

type nullBitBool struct {
	Bool  bool
	Valid bool
}

func (n *nullBitBool) Scan(src any) error {
	if src == nil {
		n.Bool = false
		n.Valid = false
		return nil
	}
	switch v := src.(type) {
	case bool:
		n.Bool = v
		n.Valid = true
		return nil
	case int64:
		n.Bool = v != 0
		n.Valid = true
		return nil
	case uint64:
		n.Bool = v != 0
		n.Valid = true
		return nil
	case []byte:
		if len(v) == 0 {
			n.Bool = false
			n.Valid = true
			return nil
		}
		if len(v) == 1 && (v[0] == 0 || v[0] == 1) {
			n.Bool = v[0] == 1
			n.Valid = true
			return nil
		}
		parsed, err := strconv.ParseBool(strings.TrimSpace(string(v)))
		if err != nil {
			var nonZero bool
			for _, b := range v {
				if b != 0 {
					nonZero = true
					break
				}
			}
			n.Bool = nonZero
			n.Valid = true
			return nil
		}
		n.Bool = parsed
		n.Valid = true
		return nil
	case string:
		trimmed := strings.TrimSpace(v)
		if trimmed == "0" || v == "\x00" {
			n.Bool = false
			n.Valid = true
			return nil
		}
		if trimmed == "1" || v == "\x01" {
			n.Bool = true
			n.Valid = true
			return nil
		}
		parsed, err := strconv.ParseBool(trimmed)
		if err != nil {
			return fmt.Errorf("cannot scan %q into nullBitBool: %w", v, err)
		}
		n.Bool = parsed
		n.Valid = true
		return nil
	default:
		return fmt.Errorf("cannot scan %T into nullBitBool", src)
	}
}

func (n nullBitBool) Ptr() *bool {
	if !n.Valid {
		return nil
	}
	v := n.Bool
	return &v
}

func nullStringPtr(ns sql.NullString) *string {
	if !ns.Valid {
		return nil
	}
	v := ns.String
	return &v
}

func nullInt64Ptr(ni sql.NullInt64) *int64 {
	if !ni.Valid {
		return nil
	}
	v := ni.Int64
	return &v
}

func nullIntPtr(ni sql.NullInt64) *int {
	if !ni.Valid {
		return nil
	}
	v := int(ni.Int64)
	return &v
}

func nullFloat64Ptr(nf sql.NullFloat64) *float64 {
	if !nf.Valid {
		return nil
	}
	v := nf.Float64
	return &v
}

func nullDatePtr(nt sql.NullTime) *string {
	if !nt.Valid {
		return nil
	}
	s := nt.Time.Format(localDateDBLayout)
	return &s
}

func nullTimestampPtr(nt sql.NullTime) *string {
	if !nt.Valid {
		return nil
	}
	s := httpx.FormatTimestamp(nt.Time)
	return &s
}

func nullStringArg(p *string) any {
	if p == nil {
		return nil
	}
	return *p
}

func nullInt64Arg(p *int64) any {
	if p == nil {
		return nil
	}
	return *p
}

func nullIntArg(p *int) any {
	if p == nil {
		return nil
	}
	return *p
}

func nullFloat64Arg(p *float64) any {
	if p == nil {
		return nil
	}
	return *p
}

func nullBitArg(p *bool) any {
	if p == nil {
		return nil
	}
	if *p {
		return int64(1)
	}
	return int64(0)
}

func nullShowtimeStatusArg(p *domain.ShowtimeStatus) any {
	if p == nil {
		return nil
	}
	return string(*p)
}

func makePlaceholders(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}

func int64Args(ids []int64) []any {
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	return args
}
