package adminvenue

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"cinema-hub-backend-go/internal/cache"
	"cinema-hub-backend-go/internal/catalog"
	"cinema-hub-backend-go/internal/database"
	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/httpx"
)

const (
	maxLockRetries             = 2
	msgCinemaDeleteBlocked     = "Cannot delete cinema because it still has active showtimes or sold tickets."
	msgRoomDeleteBlocked       = "Cannot delete room because it still has active showtimes or sold tickets."
	msgSeatDeleteBlocked       = "Cannot delete seat because it is currently held or booked in a showtime"
	msgShowtimeConflict        = "Xung đột lịch chiếu trong cùng phòng"
	msgShowtimeOnlyNowShowing  = "Chỉ có thể tạo suất chiếu cho phim đang chiếu"
	msgShowtimeInPast          = "Không thể tạo suất chiếu trong quá khứ"
	msgShowtimeDeleteHasBook   = "Cannot delete showtime with existing bookings."
	msgConcurrentRoomMoveRetry = "Resource was concurrently modified; please retry"
)

var errConcurrentRoomMove = errors.New("concurrent room move detected")

// ServiceOption customizes optional Service behavior (e.g., deterministic clock for tests).
type ServiceOption func(*Service)

// WithClock overrides the clock used for showtime status, past checks, and soft-delete timestamps.
func WithClock(now func() time.Time) ServiceOption {
	return func(s *Service) {
		if now != nil {
			s.now = now
		}
	}
}

// Service implements all 25 Wave 3B1 Admin Venue & Scheduling use cases.
type Service struct {
	db            *sql.DB
	repo          Repository
	catalogReader CatalogReader
	catalogLookup CatalogLookup
	cache         *cache.Manager
	now           func() time.Time
}

// NewService creates a Wave 3B1 Service with transactional locking and AfterCommit cache invalidation.
func NewService(
	db *sql.DB,
	repo Repository,
	catalogReader CatalogReader,
	catalogLookup CatalogLookup,
	cacheMgr *cache.Manager,
	opts ...ServiceOption,
) *Service {
	s := &Service{
		db:            db,
		repo:          repo,
		catalogReader: catalogReader,
		catalogLookup: catalogLookup,
		cache:         cacheMgr,
		now:           time.Now,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

func (s *Service) clearShowtimesAndSeatMap() {
	if s.cache != nil {
		s.cache.Clear(cache.CacheShowtimes)
		s.cache.Clear(cache.CacheSeatMap)
	}
}

func (s *Service) clearSeatMap() {
	if s.cache != nil {
		s.cache.Clear(cache.CacheSeatMap)
	}
}

// --- Cinemas (7 endpoints) ---

func (s *Service) ListCinemas(ctx context.Context) ([]catalog.CinemaResponse, error) {
	return s.catalogReader.GetAllCinemas(ctx)
}

func (s *Service) GetCinemaByID(ctx context.Context, id int64) (catalog.CinemaResponse, error) {
	return s.catalogReader.GetCinemaByID(ctx, id)
}

func (s *Service) ListCinemasByCity(ctx context.Context, city string) ([]catalog.CinemaResponse, error) {
	return s.catalogReader.GetCinemasByCity(ctx, city)
}

func (s *Service) CreateCinema(ctx context.Context, req CinemaRequest) (catalog.CinemaResponse, error) {
	var resp catalog.CinemaResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, tx *database.Tx) error {
		var rec CinemaRecord
		applyCinemaRequest(&rec, req)
		id, err := s.repo.CreateCinema(txCtx, rec)
		if err != nil {
			return err
		}
		rec.ID = id
		resp = mapCinemaResponse(rec, 0)
		tx.AfterCommit(s.clearShowtimesAndSeatMap)
		return nil
	})
	if err != nil {
		return catalog.CinemaResponse{}, err
	}
	return resp, nil
}

func (s *Service) UpdateCinema(ctx context.Context, id int64, req CinemaRequest) (catalog.CinemaResponse, error) {
	var resp catalog.CinemaResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, tx *database.Tx) error {
		cinema, err := s.repo.GetCinemaByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if cinema == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Cinema not found: %d", id))
		}
		applyCinemaRequest(cinema, req)
		if err := s.repo.UpdateCinema(txCtx, *cinema); err != nil {
			return err
		}
		roomCount, err := s.catalogLookup.CountRoomsForCinema(txCtx, id)
		if err != nil {
			return err
		}
		resp = mapCinemaResponse(*cinema, roomCount)
		tx.AfterCommit(s.clearShowtimesAndSeatMap)
		return nil
	})
	if err != nil {
		return catalog.CinemaResponse{}, err
	}
	return resp, nil
}

func (s *Service) PreviewDeleteCinema(ctx context.Context, id int64) (domain.SoftDeletePreviewResponse, error) {
	cinema, err := s.catalogReader.GetCinemaByID(ctx, id)
	if err != nil {
		return domain.SoftDeletePreviewResponse{}, err
	}
	return s.buildCinemaDeletePreview(ctx, cinema.ID, cinema.Name)
}

func (s *Service) DeleteCinema(ctx context.Context, id int64) error {
	return database.WithTx(ctx, s.db, func(txCtx context.Context, tx *database.Tx) error {
		cinema, err := s.repo.GetCinemaByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if cinema == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Cinema not found: %d", id))
		}
		if _, err := s.repo.LockRoomIDsByCinema(txCtx, id); err != nil {
			return err
		}
		preview, err := s.buildCinemaDeletePreview(txCtx, cinema.ID, derefString(cinema.Name))
		if err != nil {
			return err
		}
		if preview.Blocked() {
			return domain.NewSoftDeleteBlockedException(msgCinemaDeleteBlocked, preview)
		}
		deletedAt := s.now()
		if err := s.repo.SoftDeleteSeatsByCinema(txCtx, id, deletedAt); err != nil {
			return err
		}
		if err := s.repo.SoftDeleteRoomsByCinema(txCtx, id, deletedAt); err != nil {
			return err
		}
		if err := s.repo.SoftDeleteCinema(txCtx, id, deletedAt); err != nil {
			return err
		}
		tx.AfterCommit(s.clearShowtimesAndSeatMap)
		return nil
	})
}

func (s *Service) buildCinemaDeletePreview(ctx context.Context, cinemaID int64, cinemaName string) (domain.SoftDeletePreviewResponse, error) {
	showtimes, err := s.repo.ListBlockingShowtimesByCinema(ctx, cinemaID, s.now())
	if err != nil {
		return domain.SoftDeletePreviewResponse{}, err
	}
	tickets, err := s.repo.ListBlockingTicketsByCinema(ctx, cinemaID)
	if err != nil {
		return domain.SoftDeletePreviewResponse{}, err
	}
	roomCount, err := s.catalogLookup.CountRoomsForCinema(ctx, cinemaID)
	if err != nil {
		return domain.SoftDeletePreviewResponse{}, err
	}
	seatCount, err := s.repo.CountSeatsByCinema(ctx, cinemaID)
	if err != nil {
		return domain.SoftDeletePreviewResponse{}, err
	}
	tid := cinemaID
	return domain.NewSoftDeletePreviewResponse(
		"CINEMA",
		&tid,
		cinemaName,
		int64(roomCount),
		seatCount,
		showtimes,
		tickets,
	), nil
}

func applyCinemaRequest(rec *CinemaRecord, req CinemaRequest) {
	if req.Name != nil {
		rec.Name = cloneStringPtr(req.Name)
	}
	if req.Address != nil {
		rec.Address = cloneStringPtr(req.Address)
	}
	if req.City != nil {
		rec.City = cloneStringPtr(req.City)
	}
	if req.Phone != nil {
		rec.Phone = cloneStringPtr(req.Phone)
	}
	if req.ParkingInfo != nil {
		rec.ParkingInfo = cloneStringPtr(req.ParkingInfo)
	}
	if req.Latitude != nil {
		rec.Latitude = cloneFloat64Ptr(req.Latitude)
	}
	if req.Longitude != nil {
		rec.Longitude = cloneFloat64Ptr(req.Longitude)
	}
	if req.IsActive != nil {
		rec.IsActive = cloneBoolPtr(req.IsActive)
	} else if rec.IsActive == nil {
		active := true
		rec.IsActive = &active
	}
}

func mapCinemaResponse(rec CinemaRecord, roomCount int) catalog.CinemaResponse {
	return catalog.CinemaResponse{
		ID:          rec.ID,
		Name:        derefString(rec.Name),
		Address:     derefString(rec.Address),
		City:        derefString(rec.City),
		Phone:       cloneStringPtr(rec.Phone),
		ParkingInfo: cloneStringPtr(rec.ParkingInfo),
		Latitude:    cloneFloat64Ptr(rec.Latitude),
		Longitude:   cloneFloat64Ptr(rec.Longitude),
		IsActive:    cloneBoolPtr(rec.IsActive),
		RoomCount:   roomCount,
	}
}

// --- Screens / Rooms (6 endpoints) ---

func (s *Service) ListRooms(ctx context.Context) ([]RoomResponse, error) {
	rooms, err := s.repo.ListRooms(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]RoomResponse, 0, len(rooms))
	for _, r := range rooms {
		out = append(out, mapRoomResponse(r))
	}
	return out, nil
}

func (s *Service) GetRoomByID(ctx context.Context, id int64) (RoomResponse, error) {
	room, err := s.repo.GetRoomByID(ctx, id)
	if err != nil {
		return RoomResponse{}, err
	}
	if room == nil {
		return RoomResponse{}, domain.NewResourceNotFoundException(fmt.Sprintf("Room not found: %d", id))
	}
	return mapRoomResponse(*room), nil
}

func (s *Service) CreateRoom(ctx context.Context, req RoomRequest) (RoomResponse, error) {
	var resp RoomResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, tx *database.Tx) error {
		var rec RoomRecord
		if req.CinemaID != nil {
			cinema, err := s.repo.GetCinemaByIDForUpdate(txCtx, *req.CinemaID)
			if err != nil {
				return err
			}
			if cinema == nil {
				return domain.NewResourceNotFoundException(fmt.Sprintf("Cinema not found: %d", *req.CinemaID))
			}
			cid := cinema.ID
			rec.CinemaID = &cid
		}
		if err := s.applyRoomFields(txCtx, &rec, req); err != nil {
			return err
		}
		id, err := s.repo.CreateRoom(txCtx, rec)
		if err != nil {
			return err
		}
		rec.ID = id
		resp = mapRoomResponse(rec)
		tx.AfterCommit(s.clearShowtimesAndSeatMap)
		return nil
	})
	if err != nil {
		return RoomResponse{}, err
	}
	return resp, nil
}

func (s *Service) UpdateRoom(ctx context.Context, id int64, req RoomRequest) (RoomResponse, error) {
	// Check room existence first to preserve Java's 404 precedence when both room and cinema are missing,
	// while keeping the transactional lock order strictly cinemas -> rooms to prevent deadlock with DeleteCinema.
	existing, err := s.repo.GetRoomByID(ctx, id)
	if err != nil {
		return RoomResponse{}, err
	}
	if existing == nil {
		return RoomResponse{}, domain.NewResourceNotFoundException(fmt.Sprintf("Room not found: %d", id))
	}

	var resp RoomResponse
	err = database.WithTx(ctx, s.db, func(txCtx context.Context, tx *database.Tx) error {
		var targetCinemaID *int64
		if req.CinemaID != nil {
			cinema, err := s.repo.GetCinemaByIDForUpdate(txCtx, *req.CinemaID)
			if err != nil {
				return err
			}
			if cinema == nil {
				return domain.NewResourceNotFoundException(fmt.Sprintf("Cinema not found: %d", *req.CinemaID))
			}
			cid := cinema.ID
			targetCinemaID = &cid
		}
		room, err := s.repo.GetRoomByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if room == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Room not found: %d", id))
		}
		if targetCinemaID != nil {
			room.CinemaID = targetCinemaID
		}
		if err := s.applyRoomFields(txCtx, room, req); err != nil {
			return err
		}
		if err := s.repo.UpdateRoom(txCtx, *room); err != nil {
			return err
		}
		resp = mapRoomResponse(*room)
		tx.AfterCommit(s.clearShowtimesAndSeatMap)
		return nil
	})
	if err != nil {
		return RoomResponse{}, err
	}
	return resp, nil
}

func (s *Service) applyRoomFields(ctx context.Context, rec *RoomRecord, req RoomRequest) error {
	rec.Name = req.Name
	rec.RoomType = req.RoomType
	if req.Capacity != nil {
		if *req.Capacity <= 0 {
			return domain.NewBusinessException("Room capacity must be greater than 0")
		}
		if rec.ID != 0 {
			existingSeatCount, err := s.repo.CountSeatsByRoom(ctx, rec.ID)
			if err != nil {
				return err
			}
			if int64(*req.Capacity) < existingSeatCount {
				return domain.NewBusinessException(fmt.Sprintf(
					"Room capacity (%d) cannot be less than existing seat count (%d)",
					*req.Capacity, existingSeatCount,
				))
			}
		}
		rec.Capacity = *req.Capacity
	}
	if req.IsActive != nil {
		rec.IsActive = cloneBoolPtr(req.IsActive)
	}
	return nil
}

func (s *Service) PreviewDeleteRoom(ctx context.Context, id int64) (domain.SoftDeletePreviewResponse, error) {
	room, err := s.repo.GetRoomByID(ctx, id)
	if err != nil {
		return domain.SoftDeletePreviewResponse{}, err
	}
	if room == nil {
		return domain.SoftDeletePreviewResponse{}, domain.NewResourceNotFoundException(fmt.Sprintf("Room not found: %d", id))
	}
	return s.buildRoomDeletePreview(ctx, *room)
}

func (s *Service) DeleteRoom(ctx context.Context, id int64) error {
	return database.WithTx(ctx, s.db, func(txCtx context.Context, tx *database.Tx) error {
		room, err := s.repo.GetRoomByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if room == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Room not found: %d", id))
		}
		preview, err := s.buildRoomDeletePreview(txCtx, *room)
		if err != nil {
			return err
		}
		if preview.Blocked() {
			return domain.NewSoftDeleteBlockedException(msgRoomDeleteBlocked, preview)
		}
		deletedAt := s.now()
		if err := s.repo.SoftDeleteSeatsByRoom(txCtx, id, deletedAt); err != nil {
			return err
		}
		if err := s.repo.SoftDeleteRoom(txCtx, id, deletedAt); err != nil {
			return err
		}
		tx.AfterCommit(s.clearShowtimesAndSeatMap)
		return nil
	})
}

func (s *Service) buildRoomDeletePreview(ctx context.Context, room RoomRecord) (domain.SoftDeletePreviewResponse, error) {
	showtimes, err := s.repo.ListBlockingShowtimesByRoom(ctx, room.ID, s.now())
	if err != nil {
		return domain.SoftDeletePreviewResponse{}, err
	}
	tickets, err := s.repo.ListBlockingTicketsByRoom(ctx, room.ID)
	if err != nil {
		return domain.SoftDeletePreviewResponse{}, err
	}
	seatCount, err := s.repo.CountSeatsByRoom(ctx, room.ID)
	if err != nil {
		return domain.SoftDeletePreviewResponse{}, err
	}
	tid := room.ID
	return domain.NewSoftDeletePreviewResponse(
		"ROOM",
		&tid,
		room.Name,
		1,
		seatCount,
		showtimes,
		tickets,
	), nil
}

func mapRoomResponse(rec RoomRecord) RoomResponse {
	return RoomResponse{
		ID:       rec.ID,
		CinemaID: cloneInt64Ptr(rec.CinemaID),
		Name:     rec.Name,
		RoomType: rec.RoomType,
		Capacity: rec.Capacity,
		IsActive: cloneBoolPtr(rec.IsActive),
	}
}

// --- Screen Seats (6 endpoints) ---

func (s *Service) ListSeats(ctx context.Context) ([]SeatResponse, error) {
	seats, err := s.repo.ListSeats(ctx)
	if err != nil {
		return nil, err
	}
	return mapSeatList(seats), nil
}

func (s *Service) GetSeatByID(ctx context.Context, id int64) (SeatResponse, error) {
	seat, err := s.repo.GetSeatByID(ctx, id)
	if err != nil {
		return SeatResponse{}, err
	}
	if seat == nil {
		return SeatResponse{}, domain.NewResourceNotFoundException(fmt.Sprintf("Seat not found: %d", id))
	}
	return mapSeatResponse(*seat), nil
}

func (s *Service) ListSeatsByRoom(ctx context.Context, roomID int64) ([]SeatResponse, error) {
	seats, err := s.repo.ListSeatsByRoom(ctx, roomID)
	if err != nil {
		return nil, err
	}
	return mapSeatList(seats), nil
}

func (s *Service) CreateSeat(ctx context.Context, req SeatRequest) (SeatResponse, error) {
	var resp SeatResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, tx *database.Tx) error {
		var (
			seat       SeatRecord
			lockedRoom *RoomRecord
		)
		if req.RoomID != nil {
			room, err := s.repo.GetRoomByIDForUpdate(txCtx, *req.RoomID)
			if err != nil {
				return err
			}
			if room == nil {
				return domain.NewResourceNotFoundException(fmt.Sprintf("Room not found: %d", *req.RoomID))
			}
			lockedRoom = room
			rid := room.ID
			seat.RoomID = &rid
		}
		if err := s.applySeatFields(txCtx, &seat, req); err != nil {
			return err
		}
		if err := s.validateSeatUniqueness(txCtx, seat, nil); err != nil {
			return err
		}
		if err := s.validateRoomCapacity(txCtx, seat, lockedRoom, nil); err != nil {
			return err
		}
		id, err := s.repo.CreateSeat(txCtx, seat)
		if err != nil {
			return err
		}
		seat.ID = id
		resp = mapSeatResponse(seat)
		tx.AfterCommit(s.clearSeatMap)
		return nil
	})
	if err != nil {
		return SeatResponse{}, err
	}
	return resp, nil
}

func (s *Service) UpdateSeat(ctx context.Context, id int64, req SeatRequest) (SeatResponse, error) {
	var resp SeatResponse
	for attempt := 0; attempt <= maxLockRetries; attempt++ {
		found, peekedRoomID, err := s.repo.PeekSeatRoomID(ctx, id)
		if err != nil {
			return SeatResponse{}, err
		}
		if !found {
			return SeatResponse{}, domain.NewResourceNotFoundException(fmt.Sprintf("Seat not found: %d", id))
		}

		err = database.WithTx(ctx, s.db, func(txCtx context.Context, tx *database.Tx) error {
			lockIDs := sortedUniqueIDsPtr(peekedRoomID, req.RoomID)
			lockedRooms, err := s.repo.LockRoomsByIDs(txCtx, lockIDs)
			if err != nil {
				return err
			}
			seat, err := s.repo.GetSeatByIDForUpdate(txCtx, id)
			if err != nil {
				return err
			}
			if seat == nil {
				return domain.NewResourceNotFoundException(fmt.Sprintf("Seat not found: %d", id))
			}
			if !equalInt64Ptr(seat.RoomID, peekedRoomID) {
				return errConcurrentRoomMove
			}

			originalRoomID := cloneInt64Ptr(seat.RoomID)
			if req.RoomID != nil {
				room, ok := lockedRooms[*req.RoomID]
				if !ok {
					return domain.NewResourceNotFoundException(fmt.Sprintf("Room not found: %d", *req.RoomID))
				}
				rid := room.ID
				seat.RoomID = &rid
			}
			if req.RoomID != nil && !equalInt64Ptr(req.RoomID, originalRoomID) {
				blocked, err := s.repo.HasHeldOrBookedShowtimeSeat(txCtx, id)
				if err != nil {
					return err
				}
				if blocked {
					return domain.NewBusinessException("Cannot move a seat to another room while it has active holds or bookings")
				}
			}
			if req.IsActive != nil && !*req.IsActive {
				blocked, err := s.repo.HasHeldOrBookedShowtimeSeat(txCtx, id)
				if err != nil {
					return err
				}
				if blocked {
					return domain.NewBusinessException("Cannot deactivate a seat while it has active holds or bookings")
				}
			}
			if err := s.applySeatFields(txCtx, seat, req); err != nil {
				return err
			}
			if err := s.validateSeatUniqueness(txCtx, *seat, &id); err != nil {
				return err
			}
			var targetRoom *RoomRecord
			if seat.RoomID != nil {
				if r, ok := lockedRooms[*seat.RoomID]; ok {
					rc := r
					targetRoom = &rc
				}
			}
			if err := s.validateRoomCapacity(txCtx, *seat, targetRoom, originalRoomID); err != nil {
				return err
			}
			if err := s.repo.UpdateSeat(txCtx, *seat); err != nil {
				return err
			}
			resp = mapSeatResponse(*seat)
			tx.AfterCommit(s.clearSeatMap)
			return nil
		})
		if errors.Is(err, errConcurrentRoomMove) {
			continue
		}
		if err != nil {
			return SeatResponse{}, err
		}
		return resp, nil
	}
	return SeatResponse{}, domain.NewConflictException(msgConcurrentRoomMoveRetry)
}

func (s *Service) DeleteSeat(ctx context.Context, id int64) error {
	for attempt := 0; attempt <= maxLockRetries; attempt++ {
		found, peekedRoomID, err := s.repo.PeekSeatRoomID(ctx, id)
		if err != nil {
			return err
		}
		if !found {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Seat not found: %d", id))
		}

		err = database.WithTx(ctx, s.db, func(txCtx context.Context, tx *database.Tx) error {
			if peekedRoomID != nil {
				if _, err := s.repo.LockRoomsByIDs(txCtx, []int64{*peekedRoomID}); err != nil {
					return err
				}
			}
			seat, err := s.repo.GetSeatByIDForUpdate(txCtx, id)
			if err != nil {
				return err
			}
			if seat == nil {
				return domain.NewResourceNotFoundException(fmt.Sprintf("Seat not found: %d", id))
			}
			if !equalInt64Ptr(seat.RoomID, peekedRoomID) {
				return errConcurrentRoomMove
			}
			blocked, err := s.repo.HasHeldOrBookedShowtimeSeat(txCtx, id)
			if err != nil {
				return err
			}
			if blocked {
				return domain.NewBusinessException(msgSeatDeleteBlocked)
			}
			if err := s.repo.SoftDeleteSeat(txCtx, id, s.now()); err != nil {
				return err
			}
			tx.AfterCommit(s.clearSeatMap)
			return nil
		})
		if errors.Is(err, errConcurrentRoomMove) {
			continue
		}
		return err
	}
	return domain.NewConflictException(msgConcurrentRoomMoveRetry)
}

func (s *Service) applySeatFields(ctx context.Context, seat *SeatRecord, req SeatRequest) error {
	if req.Row != nil {
		normalized := strings.ToUpper(strings.TrimSpace(*req.Row))
		seat.Row = &normalized
	}
	if req.SeatNumber != nil {
		if *req.SeatNumber <= 0 {
			return domain.NewBusinessException("seatNumber must be greater than 0")
		}
		num := *req.SeatNumber
		seat.SeatNumber = &num
	}
	if req.SeatType != nil {
		normalized := normalizeSeatTypeName(*req.SeatType)
		st, err := s.repo.GetSeatTypeByName(ctx, normalized)
		if err != nil {
			return err
		}
		if st == nil {
			return domain.NewResourceNotFoundException("Seat type not found: " + *req.SeatType)
		}
		stID := st.ID
		stName := st.Name
		seat.SeatTypeID = &stID
		seat.SeatTypeName = &stName
	}
	if req.IsActive != nil {
		seat.IsActive = cloneBoolPtr(req.IsActive)
	} else if seat.IsActive == nil {
		active := true
		seat.IsActive = &active
	}
	return nil
}

func (s *Service) validateSeatUniqueness(ctx context.Context, seat SeatRecord, currentSeatID *int64) error {
	if seat.RoomID == nil || seat.Row == nil || seat.SeatNumber == nil {
		return nil
	}
	var (
		exists bool
		err    error
	)
	if currentSeatID == nil {
		exists, err = s.repo.ExistsSeatDuplicate(ctx, *seat.RoomID, *seat.Row, *seat.SeatNumber)
	} else {
		exists, err = s.repo.ExistsSeatDuplicateExclID(ctx, *seat.RoomID, *seat.Row, *seat.SeatNumber, *currentSeatID)
	}
	if err != nil {
		return err
	}
	if exists {
		return domain.NewConflictException(fmt.Sprintf("Seat %s%d already exists in this room", *seat.Row, *seat.SeatNumber))
	}
	return nil
}

func (s *Service) validateRoomCapacity(ctx context.Context, seat SeatRecord, room *RoomRecord, originalRoomID *int64) error {
	if room == nil {
		return nil
	}
	currentSeatCount, err := s.repo.CountSeatsByRoom(ctx, room.ID)
	if err != nil {
		return err
	}
	existingSeatInSameRoom := seat.ID != 0 && originalRoomID != nil && *originalRoomID == room.ID
	targetSeatCount := currentSeatCount + 1
	if existingSeatInSameRoom {
		targetSeatCount = currentSeatCount
	}
	if targetSeatCount > int64(room.Capacity) {
		return domain.NewBusinessException(fmt.Sprintf(
			"Cannot create seat because room capacity is %d and the room already has %d seats",
			room.Capacity, currentSeatCount,
		))
	}
	return nil
}

func normalizeSeatTypeName(seatType string) string {
	if strings.EqualFold(seatType, "NORMAL") {
		return "STANDARD"
	}
	return seatType
}

func mapSeatList(seats []SeatRecord) []SeatResponse {
	out := make([]SeatResponse, 0, len(seats))
	for _, s := range seats {
		out = append(out, mapSeatResponse(s))
	}
	return out
}

func mapSeatResponse(rec SeatRecord) SeatResponse {
	return SeatResponse{
		ID:         rec.ID,
		RoomID:     cloneInt64Ptr(rec.RoomID),
		Row:        derefString(rec.Row),
		SeatNumber: derefInt(rec.SeatNumber),
		SeatType:   cloneStringPtr(rec.SeatTypeName),
		IsActive:   cloneBoolPtr(rec.IsActive),
	}
}

// --- Seat Types (1 endpoint) ---

func (s *Service) ListSeatTypes(ctx context.Context) ([]SeatTypeResponse, error) {
	items, err := s.repo.ListSeatTypes(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]SeatTypeResponse, 0, len(items))
	for _, item := range items {
		out = append(out, SeatTypeResponse{
			ID:         item.ID,
			Name:       item.Name,
			ExtraPrice: item.ExtraPrice,
		})
	}
	return out, nil
}

// --- Showtimes (5 endpoints) ---

func (s *Service) ListShowtimes(ctx context.Context) ([]catalog.ShowtimeResponse, error) {
	recs, err := s.repo.ListAllShowtimes(ctx)
	if err != nil {
		return nil, err
	}
	now := s.now()
	out := make([]catalog.ShowtimeResponse, 0, len(recs))
	for _, rec := range recs {
		out = append(out, mapCatalogShowtime(rec, now))
	}
	return out, nil
}

func (s *Service) GetShowtimeByID(ctx context.Context, id int64) (catalog.ShowtimeResponse, error) {
	return s.catalogReader.GetShowtimeByID(ctx, id)
}

func (s *Service) CreateShowtime(ctx context.Context, req ShowtimeCreateRequest) (catalog.ShowtimeResponse, error) {
	var resp catalog.ShowtimeResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, tx *database.Tx) error {
		if req.MovieID == nil {
			return domain.NewBusinessException("movieId is required")
		}
		if req.RoomID == nil {
			return domain.NewBusinessException("roomId is required")
		}
		movie, err := s.repo.GetMovieScheduleInfo(txCtx, *req.MovieID)
		if err != nil {
			return err
		}
		if movie == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Movie not found: %d", *req.MovieID))
		}
		room, err := s.repo.GetRoomByIDForUpdate(txCtx, *req.RoomID)
		if err != nil {
			return err
		}
		if room == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Room not found: %d", *req.RoomID))
		}
		if room.IsActive != nil && !*room.IsActive {
			return domain.NewBusinessException("Cannot create showtime in an inactive room")
		}

		now := s.now()
		today := now.Format(localDateDBLayout)
		if catalog.ResolveMovieStatus(movie.ReleaseDate, movie.EndDate, today) != domain.MovieStatusNowShowing {
			return domain.NewBusinessException(msgShowtimeOnlyNowShowing)
		}
		if req.StartTime == nil {
			return domain.NewBusinessException(msgShowtimeInPast)
		}
		startTime := alignWallClock(req.StartTime.Time, now.Location())
		if startTime.Before(now) {
			return domain.NewBusinessException(msgShowtimeInPast)
		}
		endTime, err := calculateEndTime(startTime, movie)
		if err != nil {
			return err
		}
		if err := validateShowtimeWithinMovieDates(startTime, movie); err != nil {
			return err
		}
		if err := validateBasePrice(req.BasePrice); err != nil {
			return err
		}

		conflict, err := s.repo.ExistsShowtimeOverlap(txCtx, room.ID, endTime, startTime)
		if err != nil {
			return err
		}
		if conflict {
			return domain.NewConflictException(msgShowtimeConflict)
		}

		scheduled := domain.ShowtimeStatusScheduled
		writeRec := ShowtimeWriteRecord{
			MovieID:   movie.ID,
			RoomID:    room.ID,
			StartTime: startTime,
			EndTime:   endTime,
			BasePrice: int64(*req.BasePrice),
			Status:    &scheduled,
			CreatedAt: now,
		}
		showtimeID, err := s.repo.CreateShowtime(txCtx, writeRec)
		if err != nil {
			return err
		}
		writeRec.ID = showtimeID

		seats, err := s.repo.ListSeatsForShowtimeInit(txCtx, room.ID)
		if err != nil {
			return err
		}
		if len(seats) > 0 {
			pricer := s.newSurchargeMemo(room.RoomType, startTime)
			inserts := make([]ShowtimeSeatInsert, 0, len(seats))
			for _, seat := range seats {
				price, err := pricer.totalPrice(txCtx, writeRec.BasePrice, seat.SeatTypeID, seat.ExtraPrice)
				if err != nil {
					return err
				}
				inserts = append(inserts, ShowtimeSeatInsert{
					ShowtimeID: showtimeID,
					SeatID:     seat.SeatID,
					Price:      price,
				})
			}
			if err := s.repo.InsertShowtimeSeats(txCtx, inserts); err != nil {
				return err
			}
		}

		hydrated, err := s.catalogLookup.GetShowtimeByID(txCtx, showtimeID)
		if err != nil {
			return err
		}
		if hydrated == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Showtime not found: %d", showtimeID))
		}
		resp = mapCatalogShowtime(*hydrated, now)
		tx.AfterCommit(s.clearShowtimesAndSeatMap)
		return nil
	})
	if err != nil {
		return catalog.ShowtimeResponse{}, err
	}
	return resp, nil
}

func (s *Service) UpdateShowtime(ctx context.Context, id int64, req ShowtimeRequest) (catalog.ShowtimeResponse, error) {
	var resp catalog.ShowtimeResponse
	for attempt := 0; attempt <= maxLockRetries; attempt++ {
		found, peekedRoomID, err := s.repo.PeekShowtimeRoomID(ctx, id)
		if err != nil {
			return catalog.ShowtimeResponse{}, err
		}
		if !found {
			return catalog.ShowtimeResponse{}, domain.NewResourceNotFoundException(fmt.Sprintf("Showtime not found: %d", id))
		}

		err = database.WithTx(ctx, s.db, func(txCtx context.Context, tx *database.Tx) error {
			lockIDs := sortedUniqueIDs(peekedRoomID, req.RoomID)
			lockedRooms, err := s.repo.LockRoomsByIDs(txCtx, lockIDs)
			if err != nil {
				return err
			}
			showtime, err := s.repo.GetShowtimeForUpdate(txCtx, id)
			if err != nil {
				return err
			}
			if showtime == nil {
				return domain.NewResourceNotFoundException(fmt.Sprintf("Showtime not found: %d", id))
			}
			if showtime.RoomID != peekedRoomID {
				return errConcurrentRoomMove
			}

			hasBookings, err := s.repo.HasBookingsForShowtime(txCtx, id)
			if err != nil {
				return err
			}
			targetRoomID := showtime.RoomID
			if req.RoomID != nil {
				targetRoomID = *req.RoomID
			}
			targetRoom, ok := lockedRooms[targetRoomID]
			if !ok {
				return domain.NewResourceNotFoundException(fmt.Sprintf("Room not found: %d", targetRoomID))
			}

			if hasBookings {
				if req.RoomID != nil && *req.RoomID != showtime.RoomID {
					return domain.NewBusinessException("Cannot change room for a showtime that already has bookings")
				}
				if req.MovieID != nil && *req.MovieID != showtime.MovieID {
					return domain.NewBusinessException("Cannot change movie for a showtime that already has bookings")
				}
				if req.Status != nil && *req.Status == domain.ShowtimeStatusCancelled {
					return domain.NewBusinessException("Cannot cancel a showtime that already has bookings")
				}
				if req.StartTime != nil && !alignWallClock(req.StartTime.Time, s.now().Location()).Equal(alignWallClock(showtime.StartTime, s.now().Location())) {
					return domain.NewBusinessException("Cannot reschedule a showtime that already has bookings")
				}
			}

			movieID := showtime.MovieID
			if req.MovieID != nil {
				movieID = *req.MovieID
			}
			movie, err := s.repo.GetMovieScheduleInfo(txCtx, movieID)
			if err != nil {
				return err
			}
			if movie == nil {
				return domain.NewResourceNotFoundException(fmt.Sprintf("Movie not found: %d", movieID))
			}
			origRoomID := showtime.RoomID
			showtime.MovieID = movie.ID
			if req.RoomID != nil {
				showtime.RoomID = targetRoom.ID
			}
			roomChanged := showtime.RoomID != origRoomID

			now := s.now()
			origStart := alignWallClock(showtime.StartTime, now.Location())
			startTime := origStart
			if req.StartTime != nil {
				startTime = alignWallClock(req.StartTime.Time, now.Location())
			}
			endTime, err := calculateEndTime(startTime, movie)
			if err != nil {
				return err
			}
			if err := validateShowtimeWithinMovieDates(startTime, movie); err != nil {
				return err
			}
			if req.StartTime != nil && !startTime.Equal(origStart) && startTime.Before(now) {
				return domain.NewBusinessException(msgShowtimeInPast)
			}

			conflict, err := s.repo.ExistsShowtimeOverlapExclID(txCtx, showtime.RoomID, showtime.ID, endTime, startTime)
			if err != nil {
				return err
			}
			if conflict {
				return domain.NewConflictException(msgShowtimeConflict)
			}

			showtime.StartTime = startTime
			showtime.EndTime = endTime
			if req.BasePrice != nil {
				if err := validateBasePrice(req.BasePrice); err != nil {
					return err
				}
				showtime.BasePrice = int64(*req.BasePrice)
			}
			if req.Status != nil {
				st := *req.Status
				showtime.Status = &st
			}

			if err := s.repo.UpdateShowtime(txCtx, *showtime); err != nil {
				return err
			}
			if roomChanged {
				if err := s.repo.DeleteShowtimeSeatsByShowtime(txCtx, showtime.ID); err != nil {
					return err
				}
				seats, err := s.repo.ListSeatsForShowtimeInit(txCtx, targetRoom.ID)
				if err != nil {
					return err
				}
				if len(seats) > 0 {
					pricer := s.newSurchargeMemo(targetRoom.RoomType, showtime.StartTime)
					inserts := make([]ShowtimeSeatInsert, 0, len(seats))
					for _, seat := range seats {
						price, err := pricer.totalPrice(txCtx, showtime.BasePrice, seat.SeatTypeID, seat.ExtraPrice)
						if err != nil {
							return err
						}
						inserts = append(inserts, ShowtimeSeatInsert{
							ShowtimeID: showtime.ID,
							SeatID:     seat.SeatID,
							Price:      price,
						})
					}
					if err := s.repo.InsertShowtimeSeats(txCtx, inserts); err != nil {
						return err
					}
				}
			} else if err := s.refreshAvailableSeatPrices(txCtx, *showtime, targetRoom.RoomType); err != nil {
				return err
			}

			hydrated, err := s.catalogLookup.GetShowtimeByID(txCtx, showtime.ID)
			if err != nil {
				return err
			}
			if hydrated == nil {
				return domain.NewResourceNotFoundException(fmt.Sprintf("Showtime not found: %d", showtime.ID))
			}
			resp = mapCatalogShowtime(*hydrated, now)
			tx.AfterCommit(s.clearShowtimesAndSeatMap)
			return nil
		})
		if errors.Is(err, errConcurrentRoomMove) {
			continue
		}
		if err != nil {
			return catalog.ShowtimeResponse{}, err
		}
		return resp, nil
	}
	return catalog.ShowtimeResponse{}, domain.NewConflictException(msgConcurrentRoomMoveRetry)
}

func (s *Service) DeleteShowtime(ctx context.Context, id int64) error {
	return database.WithTx(ctx, s.db, func(txCtx context.Context, tx *database.Tx) error {
		showtime, err := s.repo.GetShowtimeForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if showtime == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Showtime not found: %d", id))
		}
		hasBookings, err := s.repo.HasBookingsForShowtime(txCtx, id)
		if err != nil {
			return err
		}
		if hasBookings {
			return domain.NewBusinessException(msgShowtimeDeleteHasBook)
		}
		if err := s.repo.DeleteShowtimeSeatsByShowtime(txCtx, id); err != nil {
			return err
		}
		if err := s.repo.DeleteShowtime(txCtx, id); err != nil {
			return err
		}
		tx.AfterCommit(s.clearShowtimesAndSeatMap)
		return nil
	})
}

func (s *Service) refreshAvailableSeatPrices(ctx context.Context, showtime ShowtimeWriteRecord, roomType string) error {
	rows, err := s.repo.ListShowtimeSeatPrices(ctx, showtime.ID)
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return nil
	}
	pricer := s.newSurchargeMemo(roomType, showtime.StartTime)
	for _, row := range rows {
		if row.Status != domain.ShowtimeSeatStatusAvailable {
			continue
		}
		price, err := pricer.totalPrice(ctx, showtime.BasePrice, row.SeatTypeID, row.ExtraPrice)
		if err != nil {
			return err
		}
		if err := s.repo.UpdateShowtimeSeatPrice(ctx, row.ShowtimeSeatID, price); err != nil {
			return err
		}
	}
	return nil
}

type surchargeMemo struct {
	repo       Repository
	dayType    domain.PriceDayType
	timeSlot   domain.TimeSlot
	hallTypeDB string
	cache      map[int64]int64
}

func (s *Service) newSurchargeMemo(roomType string, startTime time.Time) *surchargeMemo {
	hallType := ResolveHallType(&roomType)
	hallDB, err := hallType.DBValue()
	if err != nil {
		hallDB = "2D"
	}
	return &surchargeMemo{
		repo:       s.repo,
		dayType:    ResolveDayType(startTime),
		timeSlot:   ResolveTimeSlot(startTime),
		hallTypeDB: hallDB,
		cache:      make(map[int64]int64),
	}
}

func (m *surchargeMemo) totalPrice(ctx context.Context, basePrice int64, seatTypeID *int64, seatExtra int64) (int64, error) {
	var surcharge int64
	if seatTypeID != nil {
		if cached, ok := m.cache[*seatTypeID]; ok {
			surcharge = cached
		} else {
			found, err := m.repo.FindPriceSurcharge(ctx, m.dayType, m.timeSlot, *seatTypeID, m.hallTypeDB)
			if err != nil {
				return 0, err
			}
			m.cache[*seatTypeID] = found
			surcharge = found
		}
	}
	return ComputeSeatTotalVND(basePrice, surcharge, seatExtra)
}

func calculateEndTime(startTime time.Time, movie *MovieScheduleInfo) (time.Time, error) {
	if startTime.IsZero() {
		return time.Time{}, domain.NewBusinessException("startTime is required")
	}
	if movie == nil || movie.DurationMinutes == nil || *movie.DurationMinutes <= 0 {
		return time.Time{}, domain.NewBusinessException("Movie duration must be configured and greater than 0")
	}
	return startTime.Add(time.Duration(*movie.DurationMinutes) * time.Minute), nil
}

func validateBasePrice(basePrice *WholeVND) error {
	if basePrice == nil {
		return domain.NewBusinessException("basePrice is required")
	}
	if *basePrice < 0 {
		return domain.NewBusinessException("basePrice must be greater than or equal to 0")
	}
	return nil
}

func validateShowtimeWithinMovieDates(startTime time.Time, movie *MovieScheduleInfo) error {
	if movie == nil {
		return nil
	}
	showDate := startTime.Format(localDateDBLayout)
	if movie.ReleaseDate != nil && *movie.ReleaseDate != "" && showDate < *movie.ReleaseDate {
		return domain.NewBusinessException("Showtime must not be before movie releaseDate")
	}
	if movie.EndDate != nil && *movie.EndDate != "" && showDate > *movie.EndDate {
		return domain.NewBusinessException("Showtime must not be after movie endDate")
	}
	return nil
}

func mapCatalogShowtime(rec catalog.ShowtimeRecord, now time.Time) catalog.ShowtimeResponse {
	return catalog.ShowtimeResponse{
		ID:            rec.ID,
		MovieID:       rec.MovieID,
		RoomID:        rec.RoomID,
		ScreenID:      rec.RoomID,
		RoomName:      rec.RoomName,
		CinemaID:      rec.CinemaID,
		CinemaName:    rec.CinemaName,
		CinemaAddress: rec.CinemaAddress,
		StartTime:     httpx.FormatTimestamp(rec.StartTime),
		EndTime:       httpx.FormatTimestamp(rec.EndTime),
		BasePrice:     rec.BasePrice,
		Status:        string(catalog.ResolveShowtimeStatus(rec.StoredStatus, rec.StartTime, rec.EndTime, now)),
		CreatedAt:     cloneStringPtr(rec.CreatedAt),
		MovieTitle:    cloneStringPtr(rec.MovieTitle),
	}
}

// alignWallClock projects naive wall-clock date/time components into loc so local ISO strings
// compare consistently against injected clocks regardless of host timezone.
func alignWallClock(t time.Time, loc *time.Location) time.Time {
	if loc == nil {
		return t
	}
	return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), loc)
}

func sortedUniqueIDs(first int64, second *int64) []int64 {
	if second == nil || *second == first {
		return []int64{first}
	}
	ids := []int64{first, *second}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

func sortedUniqueIDsPtr(first, second *int64) []int64 {
	var ids []int64
	if first != nil {
		ids = append(ids, *first)
	}
	if second != nil && (first == nil || *second != *first) {
		ids = append(ids, *second)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

func equalInt64Ptr(a, b *int64) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

func cloneStringPtr(src *string) *string {
	if src == nil {
		return nil
	}
	v := *src
	return &v
}

func cloneInt64Ptr(src *int64) *int64 {
	if src == nil {
		return nil
	}
	v := *src
	return &v
}

func cloneFloat64Ptr(src *float64) *float64 {
	if src == nil {
		return nil
	}
	v := *src
	return &v
}

func cloneBoolPtr(src *bool) *bool {
	if src == nil {
		return nil
	}
	v := *src
	return &v
}

func derefString(src *string) string {
	if src == nil {
		return ""
	}
	return *src
}

func derefInt(src *int) int {
	if src == nil {
		return 0
	}
	return *src
}
