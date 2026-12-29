package booking

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"cinema-hub-backend-go/internal/adminvenue"
	"cinema-hub-backend-go/internal/database"
	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/httpx"
	"cinema-hub-backend-go/internal/mail"

	"github.com/go-sql-driver/mysql"
)

const (
	MaxSeatsPerBooking = 20
	SeatHoldDuration   = 10 * time.Minute
	RefundWindow       = 12 * time.Hour
	WalkInEmail        = "walkin@cinemahub.local"
	reminderWindow     = 2 * time.Hour
	reminderTimeLayout = "15:04 02/01/2006"
)

func isWalkInEmail(email string) bool {
	return strings.EqualFold(strings.TrimSpace(email), WalkInEmail)
}

// ServiceOption customizes optional Service dependencies (primarily for deterministic testing).
type ServiceOption func(*Service)

// WithNow overrides the wall clock used by Service.
func WithNow(nowFn func() time.Time) ServiceOption {
	return func(s *Service) {
		if nowFn != nil {
			s.now = nowFn
		}
	}
}

// WithTicketQRCheckinURL configures the base URL embedded in generated ticket qr_url values.
func WithTicketQRCheckinURL(rawURL string) ServiceOption {
	return func(s *Service) {
		s.ticketQRCheckinURL = strings.TrimSpace(rawURL)
	}
}

// WithMailTemplates configures branded HTML email rendering for booking success & refund emails.
func WithMailTemplates(renderer *mail.TemplateRenderer) ServiceOption {
	return func(s *Service) {
		s.mailTemplates = renderer
	}
}

// WithMailService configures outbound email delivery (strictly invoked via AfterCommit).
func WithMailService(svc *mail.Service) ServiceOption {
	return func(s *Service) {
		s.mailSvc = svc
	}
}

// Service implements Wave 4 business logic (seats, bookings, notifications, refund requests)
// plus reusable transactional hooks for Wave 5A/5B (payments, refunds, loyalty).
type Service struct {
	db                 *sql.DB
	repo               Repository
	hub                *SeatEventHub
	mailSvc            *mail.Service
	mailTemplates      *mail.TemplateRenderer
	ticketQRCheckinURL string
	log                *slog.Logger
	now                func() time.Time
}

// NewService constructs a Wave 4 Service.
func NewService(db *sql.DB, repo Repository, hub *SeatEventHub, log *slog.Logger, opts ...ServiceOption) *Service {
	if log == nil {
		log = slog.Default()
	}
	s := &Service{
		db:   db,
		repo: repo,
		hub:  hub,
		log:  log,
		now:  time.Now,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

func (s *Service) currentTime() time.Time {
	return s.now()
}

// afterCommit registers fn on the active transaction in ctx.
// Fails closed if called outside database.WithTx so SSE/email never fire before commit.
func (s *Service) afterCommit(ctx context.Context, fn func()) error {
	if fn == nil {
		return nil
	}
	if !database.AfterCommit(ctx, fn) {
		return errors.New("side-effect callback must be registered inside an active database transaction")
	}
	return nil
}

// MaxActiveBookingsPerUser caps concurrent unexpired PENDING/CONFIRMED bookings per account (anti seat-hoarding).
const MaxActiveBookingsPerUser = 5

type showtimeLocker interface {
	LockShowtimeForBooking(ctx context.Context, showtimeID int64) (bool, error)
}

type showtimeVenueChecker interface {
	IsShowtimeVenueActive(ctx context.Context, showtimeID int64) (bool, error)
}

type activeBookingCounter interface {
	CountActiveBookingsByUser(ctx context.Context, userID int64, now time.Time) (int64, error)
}

type bookingHistoryChecker interface {
	HasBookingHistoryRows(ctx context.Context, bookingID int64) (bool, error)
}

type refundRequestLocker interface {
	LockRefundRequestForResubmit(ctx context.Context, bookingID int64) (int64, bool, error)
}

type pendingRefundCloser interface {
	ClosePendingRefundRequestsForBooking(ctx context.Context, bookingID int64, note string, now time.Time) error
}

type showtimeExistenceChecker interface {
	ShowtimeExists(ctx context.Context, showtimeID int64) (bool, error)
}

// ShowtimeExists reports whether a showtime exists for SSE admission control (BK-13).
// Non-SQL test fakes that do not implement showtimeExistenceChecker return true.
func (s *Service) ShowtimeExists(ctx context.Context, showtimeID int64) (bool, error) {
	if checker, ok := s.repo.(showtimeExistenceChecker); ok {
		return checker.ShowtimeExists(ctx, showtimeID)
	}
	return true, nil
}

// GetSeatsByShowtime returns the seat map for showtimeID, lazily initializing showtime_seats
// under a room FOR UPDATE lock if empty (skipping cancelled/ended showtimes and deleted rooms),
// and recomputing authoritative prices for AVAILABLE/expired-HELD seats (BK-5).
func (s *Service) GetSeatsByShowtime(ctx context.Context, showtimeID int64) ([]ShowtimeSeatResponse, error) {
	var (
		seats    []ShowtimeSeatRecord
		showtime *ShowtimeRecord
	)
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		var err error
		seats, err = s.repo.FindShowtimeSeatsWithDetails(txCtx, showtimeID)
		if err != nil {
			return err
		}
		showtime, err = s.repo.FindShowtimeWithDetails(txCtx, showtimeID)
		if err != nil {
			return err
		}
		if len(seats) == 0 {
			if showtime == nil {
				return domain.NewResourceNotFoundException(fmt.Sprintf("Showtime not found: %d", showtimeID))
			}
			if showtime.Status == domain.ShowtimeStatusCancelled || showtime.Status == domain.ShowtimeStatusEnded {
				return nil
			}
			if showtime.RoomID != nil {
				lockedRoom, err := s.repo.LockActiveRoom(txCtx, *showtime.RoomID)
				if err != nil {
					return err
				}
				if lockedRoom == nil {
					return nil
				}
				targetRoomID := lockedRoom.ID
				targetRoomType := lockedRoom.RoomType

				seats, err = s.repo.FindShowtimeSeatsWithDetails(txCtx, showtimeID)
				if err != nil {
					return err
				}
				if len(seats) == 0 {
					roomSeats, err := s.repo.ListActiveRoomSeats(txCtx, targetRoomID)
					if err != nil {
						return err
					}
					if len(roomSeats) > 0 {
						surchargeCache := make(map[priceKey]int64)
						toCreate := make([]NewShowtimeSeat, 0, len(roomSeats))
						for _, seat := range roomSeats {
							price, err := s.calculateSeatPrice(txCtx, showtime, targetRoomType, seat.SeatTypeID, seat.ExtraPrice, surchargeCache)
							if err != nil {
								return err
							}
							toCreate = append(toCreate, NewShowtimeSeat{
								ShowtimeID: showtime.ID,
								SeatID:     seat.ID,
								Status:     domain.ShowtimeSeatStatusAvailable,
								Price:      price,
							})
						}
						if err := s.repo.InsertShowtimeSeats(txCtx, toCreate); err != nil && !isMySQLDuplicateKey(err) {
							return err
						}
					}
					seats, err = s.repo.FindShowtimeSeatsWithDetails(txCtx, showtimeID)
					if err != nil {
						return err
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	now := s.currentTime()
	surchargeCache := make(map[priceKey]int64)
	resp := make([]ShowtimeSeatResponse, 0, len(seats))
	for _, ss := range seats {
		if !ss.HasSeat || ss.SeatIsDeleted {
			continue
		}
		isInactive := ss.SeatIsActive != nil && !*ss.SeatIsActive
		if isInactive && ss.Status == domain.ShowtimeSeatStatusAvailable {
			continue
		}
		displayStatus := ss.Status
		if ss.Status == domain.ShowtimeSeatStatusHeld && ss.HeldUntil != nil && !ss.HeldUntil.After(now) {
			if isInactive {
				continue
			}
			displayStatus = domain.ShowtimeSeatStatusAvailable
		}
		displayPrice := ss.Price
		if displayStatus == domain.ShowtimeSeatStatusAvailable && showtime != nil && ss.SeatTypeID != nil {
			if computed, pErr := s.calculateSeatPrice(ctx, showtime, showtime.RoomType, ss.SeatTypeID, ss.SeatExtra, surchargeCache); pErr == nil {
				displayPrice = computed
			}
		}
		resp = append(resp, ShowtimeSeatResponse{
			ID:           ss.ID,
			ShowtimeID:   ss.ShowtimeID,
			SeatID:       ss.SeatID,
			SeatRow:      ss.SeatRow,
			SeatNumber:   ss.SeatNumber,
			SeatCode:     ss.SeatRow + strconv.Itoa(ss.SeatNumber),
			SeatTypeID:   ss.SeatTypeID,
			SeatTypeName: ss.SeatTypeName,
			Status:       displayStatus,
			Price:        displayPrice,
			BookedAt:     nil,
		})
	}
	return resp, nil
}

type priceKey struct {
	dayType    domain.PriceDayType
	timeSlot   domain.TimeSlot
	seatTypeID int64
	hallTypeDB string
}

func (s *Service) calculateSeatPrice(
	ctx context.Context,
	showtime *ShowtimeRecord,
	roomType *string,
	seatTypeID *int64,
	seatExtra int64,
	cache map[priceKey]int64,
) (int64, error) {
	var surcharge int64
	if showtime.StartTime != nil && seatTypeID != nil {
		dayType := adminvenue.ResolveDayType(*showtime.StartTime)
		timeSlot := adminvenue.ResolveTimeSlot(*showtime.StartTime)
		hallType := adminvenue.ResolveHallType(roomType)
		hallDB, err := hallType.DBValue()
		if err != nil {
			hallDB = "2D"
		}
		key := priceKey{
			dayType:    dayType,
			timeSlot:   timeSlot,
			seatTypeID: *seatTypeID,
			hallTypeDB: hallDB,
		}
		if cached, ok := cache[key]; ok {
			surcharge = cached
		} else {
			found, err := s.repo.FindPriceSurcharge(ctx, dayType, timeSlot, *seatTypeID, hallDB)
			if err != nil {
				return 0, err
			}
			cache[key] = found
			surcharge = found
		}
	}
	return adminvenue.ComputeSeatTotalVND(showtime.BasePrice, surcharge, seatExtra)
}

// CreateBooking validates inputs, locks seats ORDER BY id ASC, enforces anti-single-seat-gap,
// recomputes authoritative ticket prices from DB, holds seats for 10m, creates PENDING booking + details,
// and schedules SSE HELD + booking-created email strictly AfterCommit.
func (s *Service) CreateBooking(ctx context.Context, userID, showtimeID int64, seatIDs []int64) (*BookingResponse, error) {
	if len(seatIDs) == 0 {
		return nil, domain.NewBusinessException("seatIds must not be empty")
	}
	if len(seatIDs) > MaxSeatsPerBooking {
		return nil, domain.NewBusinessException(fmt.Sprintf("Cannot book more than %d seats per booking", MaxSeatsPerBooking))
	}
	seen := make(map[int64]struct{}, len(seatIDs))
	for _, id := range seatIDs {
		if id <= 0 {
			return nil, domain.NewBusinessException("Invalid seat id")
		}
		if _, dup := seen[id]; dup {
			return nil, domain.NewBusinessException("Duplicate seats are not allowed")
		}
		seen[id] = struct{}{}
	}

	var response *BookingResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		now := s.currentTime()
		expiresAt := now.Add(SeatHoldDuration)

		// Lock showtime FIRST (before any plain MVCC read) to serialize concurrent bookings
		// and prevent InnoDB REPEATABLE READ anti-single-seat-gap write skew (BK-2) & cancel races (BK-8).
		if locker, ok := s.repo.(showtimeLocker); ok {
			found, err := locker.LockShowtimeForBooking(txCtx, showtimeID)
			if err != nil {
				return err
			}
			if !found {
				return domain.NewResourceNotFoundException(fmt.Sprintf("Showtime not found: %d", showtimeID))
			}
		}

		user, err := s.repo.FindUserByID(txCtx, userID)
		if err != nil {
			return err
		}
		if user == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("User not found: %d", userID))
		}
		if user.IsActive != nil && !*user.IsActive {
			return domain.NewAccountDisabledError("Tài khoản đã bị vô hiệu hóa")
		}
		if !isWalkInEmail(user.Email) {
			if counter, ok := s.repo.(activeBookingCounter); ok {
				activeCount, err := counter.CountActiveBookingsByUser(txCtx, userID, now)
				if err != nil {
					return err
				}
				if activeCount >= MaxActiveBookingsPerUser {
					return domain.NewTooManyRequestsException("Bạn đang có quá nhiều đơn giữ ghế chưa thanh toán. Vui lòng hoàn tất hoặc hủy đơn cũ trước.")
				}
			}
		}

		showtime, err := s.repo.FindShowtimeWithDetails(txCtx, showtimeID)
		if err != nil {
			return err
		}
		if showtime == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Showtime not found: %d", showtimeID))
		}
		if checker, ok := s.repo.(showtimeVenueChecker); ok {
			active, err := checker.IsShowtimeVenueActive(txCtx, showtimeID)
			if err != nil {
				return err
			}
			if !active {
				return domain.NewBusinessException("Phòng chiếu hoặc rạp hiện không hoạt động")
			}
		}
		if showtime.Status != domain.ShowtimeStatusScheduled {
			return domain.NewBusinessException("Cannot book seats for this showtime status: " + string(showtime.Status))
		}
		if showtime.StartTime == nil || showtime.StartTime.Before(now) {
			return domain.NewBusinessException("Cannot book seats for a past or ongoing showtime")
		}

		// Single-table lock ordered strictly by id ASC (deadlock prevention).
		lockedSeats, err := s.repo.LockShowtimeSeatsBySeatIDs(txCtx, showtimeID, seatIDs)
		if err != nil {
			return err
		}
		if len(lockedSeats) != len(seatIDs) {
			return domain.NewBusinessException("Some seats not found for this showtime")
		}

		for _, ss := range lockedSeats {
			isExpiredHold := ss.Status == domain.ShowtimeSeatStatusHeld &&
				ss.HeldUntil != nil &&
				!ss.HeldUntil.After(now)
			if ss.Status != domain.ShowtimeSeatStatusAvailable && !isExpiredHold {
				return domain.NewBusinessException(fmt.Sprintf("Seat %d is not available.", ss.SeatID))
			}
		}

		allSeats, err := s.repo.FindShowtimeSeatsWithDetails(txCtx, showtimeID)
		if err != nil {
			return err
		}

		// Verify every locked seat belongs to the showtime's room BEFORE mutating seats.
		seatMetaBySeatID := make(map[int64]ShowtimeSeatRecord, len(allSeats))
		for _, meta := range allSeats {
			seatMetaBySeatID[meta.SeatID] = meta
		}
		for _, ss := range lockedSeats {
			meta, ok := seatMetaBySeatID[ss.SeatID]
			if !ok || !meta.HasSeat || showtime.RoomID == nil || meta.SeatRoomID != *showtime.RoomID {
				return domain.NewBusinessException("Seat does not belong to showtime screen")
			}
			if meta.SeatIsDeleted || (meta.SeatIsActive != nil && !*meta.SeatIsActive) {
				return domain.NewBusinessException(fmt.Sprintf("Seat %d is not available.", ss.SeatID))
			}
		}

		if err := ValidateNoSingleSeatGap(allSeats, seatIDs, now); err != nil {
			return err
		}

		// Authoritative DB pricing recomputation (never trust client-supplied totals).
		surchargeCache := make(map[priceKey]int64)
		var totalAmount int64
		for i := range lockedSeats {
			meta := seatMetaBySeatID[lockedSeats[i].SeatID]
			price, err := s.calculateSeatPrice(txCtx, showtime, showtime.RoomType, meta.SeatTypeID, meta.SeatExtra, surchargeCache)
			if err != nil {
				return err
			}
			lockedSeats[i].Status = domain.ShowtimeSeatStatusHeld
			lockedSeats[i].HeldBy = &userID
			lockedSeats[i].HeldUntil = &expiresAt
			lockedSeats[i].Price = price
			totalAmount += price
		}
		if err := s.repo.UpdateShowtimeSeats(txCtx, lockedSeats); err != nil {
			return err
		}

		bookingCode, err := generateBookingCode()
		if err != nil {
			return err
		}
		zeroFood := int64(0)
		zeroDisc := int64(0)
		bookingRec := &BookingRecord{
			BookingCode:       bookingCode,
			UserID:            &user.ID,
			ShowtimeID:        &showtime.ID,
			SubtotalTicket:    totalAmount,
			SubtotalFood:      &zeroFood,
			DiscountAmount:    &zeroDisc,
			FinalAmount:       totalAmount,
			Status:            domain.BookingStatusPending,
			ExpiresAt:         expiresAt,
			CreatedAt:         &now,
			PointsUsed:        0,
			PointsDiscount:    0,
			UserFullName:      strPtr(user.FullName),
			UserEmail:         strPtr(user.Email),
			MovieID:           showtime.MovieID,
			MovieTitle:        showtime.MovieTitle,
			MoviePoster:       showtime.MoviePoster,
			CinemaID:          showtime.CinemaID,
			CinemaName:        showtime.CinemaName,
			RoomID:            showtime.RoomID,
			RoomName:          showtime.RoomName,
			ShowtimeStartTime: showtime.StartTime,
		}
		bookingID, err := s.repo.InsertBooking(txCtx, bookingRec)
		if err != nil {
			return err
		}
		bookingRec.ID = bookingID

		details := make([]BookingDetailRecord, 0, len(lockedSeats))
		for _, ss := range lockedSeats {
			detail := BookingDetailRecord{
				BookingID:      bookingID,
				ShowtimeSeatID: ss.ID,
				TicketPrice:    ss.Price,
				CreatedAt:      &now,
			}
			detailID, err := s.repo.InsertBookingDetail(txCtx, &detail)
			if err != nil {
				return err
			}
			meta := seatMetaBySeatID[ss.SeatID]
			detail.ID = detailID
			detail.SeatRow = meta.SeatRow
			detail.SeatNumber = meta.SeatNumber
			details = append(details, detail)
		}

		// Queue SSE HELD broadcasts strictly AfterCommit (with seats.id!).
		heldSeatIDs := make([]int64, len(lockedSeats))
		for i, ss := range lockedSeats {
			heldSeatIDs[i] = ss.SeatID
		}
		if s.hub != nil {
			if err := s.afterCommit(txCtx, func() {
				for _, seatEntityID := range heldSeatIDs {
					s.hub.Publish(showtimeID, seatEntityID, domain.ShowtimeSeatStatusHeld)
				}
			}); err != nil {
				return err
			}
		}

		// Queue booking-created email strictly AfterCommit (skip shared walk-in account).
		if s.mailSvc != nil && strings.TrimSpace(user.Email) != "" && !isWalkInEmail(user.Email) {
			info := mail.BookingEmailInfo{
				ToEmail:     user.Email,
				FullName:    user.FullName,
				BookingCode: bookingCode,
				ExpiresAt:   httpx.FormatTimestamp(expiresAt),
				FinalAmount: strconv.FormatInt(totalAmount, 10),
			}
			if err := s.afterCommit(txCtx, func() {
				if err := s.mailSvc.SendBookingCreatedEmail(info); err != nil {
					s.log.Warn("Failed to enqueue booking created email", "booking_code", bookingCode, "error", err)
				}
			}); err != nil {
				return err
			}
		}

		s.CreateNotificationSafe(
			txCtx,
			user.ID,
			"Giữ ghế thành công #"+bookingCode,
			"Đơn đặt vé #"+bookingCode+" đã được tạo. Vui lòng hoàn tất thanh toán trước khi hết hạn.",
			domain.NotificationTypeBooking,
			map[string]any{"bookingId": bookingID, "bookingCode": bookingCode},
		)

		mapped := s.mapBookingResponse(*bookingRec, details, nil, nil, now)
		response = &mapped
		return nil
	})
	if err != nil {
		return nil, err
	}
	return response, nil
}

// GetAllBookings returns all bookings ordered by created_at DESC using batched IN(...) queries.
func (s *Service) GetAllBookings(ctx context.Context) ([]BookingResponse, error) {
	bookings, err := s.repo.FindAllBookingsWithDetails(ctx)
	if err != nil {
		return nil, err
	}
	return s.mapBookingsBatch(ctx, bookings)
}

// GetBookingByID returns one booking by ID (404 if missing).
func (s *Service) GetBookingByID(ctx context.Context, bookingID int64) (*BookingResponse, error) {
	b, err := s.repo.FindBookingByIDWithDetails(ctx, bookingID)
	if err != nil {
		return nil, err
	}
	if b == nil {
		return nil, domain.NewResourceNotFoundException(fmt.Sprintf("Booking not found: %d", bookingID))
	}
	batch, err := s.mapBookingsBatch(ctx, []BookingRecord{*b})
	if err != nil {
		return nil, err
	}
	return &batch[0], nil
}

// GetBookingsByUserID returns bookings for userID ordered by created_at DESC (optionally filtered by status).
func (s *Service) GetBookingsByUserID(ctx context.Context, userID int64, statusFilter *domain.BookingStatus) ([]BookingResponse, error) {
	bookings, err := s.repo.FindBookingsByUserIDWithDetails(ctx, userID)
	if err != nil {
		return nil, err
	}
	if statusFilter != nil {
		filtered := make([]BookingRecord, 0, len(bookings))
		for _, b := range bookings {
			if b.Status == *statusFilter {
				filtered = append(filtered, b)
			}
		}
		bookings = filtered
	}
	return s.mapBookingsBatch(ctx, bookings)
}

// ConfirmBooking transitions a PENDING unexpired booking to CONFIRMED.
// When ownerUserID is non-nil, enforces ownership returning ForbiddenException (HTTP 403).
func (s *Service) ConfirmBooking(ctx context.Context, bookingID int64, ownerUserID *int64) error {
	return database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		b, err := s.lockBookingOrNotFound(txCtx, bookingID)
		if err != nil {
			return err
		}
		if ownerUserID != nil && (b.UserID == nil || *b.UserID != *ownerUserID) {
			return domain.NewForbiddenException("You do not own this booking")
		}
		if b.Status != domain.BookingStatusPending {
			return domain.NewBusinessException("Booking cannot be confirmed")
		}
		if !b.ExpiresAt.IsZero() && !b.ExpiresAt.After(s.currentTime()) {
			return domain.NewBusinessException("Booking has expired")
		}
		return s.repo.UpdateBookingStatus(txCtx, b.ID, domain.BookingStatusConfirmed)
	})
}

// CancelBooking cancels a PENDING/CONFIRMED booking owned by userID and executes full rollback hooks.
func (s *Service) CancelBooking(ctx context.Context, bookingID, userID int64) error {
	return database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		b, err := s.lockBookingOrNotFound(txCtx, bookingID)
		if err != nil {
			return err
		}
		if b.UserID == nil || *b.UserID != userID {
			return domain.NewForbiddenException("You do not own this booking")
		}
		if b.Status == domain.BookingStatusPaid {
			// 0 VND PAID bookings have no bank payout (V7 CHECK amount > 0); allow direct cancel/reversal.
			if b.FinalAmount == 0 {
				if _, err := s.validateRefundEligibilityTx(txCtx, b, s.currentTime()); err != nil {
					return err
				}
				payments, err := s.repo.FindPaymentsByBookingID(txCtx, bookingID)
				if err != nil {
					return err
				}
				var successPaymentID int64
				for _, p := range payments {
					if p.Status == domain.PaymentStatusSuccess {
						successPaymentID = p.ID
						break
					}
				}
				if successPaymentID > 0 {
					return s.RefundPaymentTx(txCtx, successPaymentID, true, "User cancelled 0 VND paid booking")
				}
				if err := s.repo.UpdateBookingStatus(txCtx, b.ID, domain.BookingStatusRefunded); err != nil {
					return err
				}
				b.Status = domain.BookingStatusRefunded
				if err := s.ReleaseSeatsForBookingTx(txCtx, b.ID); err != nil {
					return err
				}
				if err := s.cancelNonUsedTicketsTx(txCtx, b.ID); err != nil {
					return err
				}
				if err := s.RollbackPromotionTx(txCtx, b.ID); err != nil {
					return err
				}
				if err := s.RestoreConcessionStockTx(txCtx, b.ID); err != nil {
					return err
				}
				if err := s.ReversePointsForBookingTx(txCtx, b); err != nil {
					return err
				}
				s.notifyBookingLifecycle(
					txCtx,
					b,
					"Hủy đơn đặt vé 0đ #"+b.BookingCode,
					"Đơn đặt vé 0đ #"+b.BookingCode+" đã được hủy và hoàn lại ghế, combo và điểm thưởng (nếu có).",
				)
				return nil
			}
			return domain.NewBusinessException(fmt.Sprintf(
				"Đơn đặt vé đã thanh toán cần gửi yêu cầu hoàn tiền qua /bookings/%d/refund-request để Quản trị viên xét duyệt",
				bookingID,
			))
		}
		if b.Status != domain.BookingStatusPending && b.Status != domain.BookingStatusConfirmed {
			return domain.NewBusinessException("Booking cannot be cancelled")
		}

		if err := s.cancelOrExpireUnpaidBookingTx(txCtx, b, domain.BookingStatusCancelled); err != nil {
			return err
		}
		s.notifyBookingLifecycle(
			txCtx,
			b,
			"Hủy đơn đặt vé #"+b.BookingCode,
			"Đơn đặt vé #"+b.BookingCode+" đã được hủy và ghế đã được giải phóng.",
		)
		return nil
	})
}

// ExpireBooking idempotently expires an overdue PENDING/CONFIRMED booking owned by userID.
func (s *Service) ExpireBooking(ctx context.Context, bookingID, userID int64) error {
	return database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		b, err := s.lockBookingOrNotFound(txCtx, bookingID)
		if err != nil {
			return err
		}
		if b.UserID == nil || *b.UserID != userID {
			return domain.NewForbiddenException("You do not own this booking")
		}
		if b.Status == domain.BookingStatusExpired || b.Status == domain.BookingStatusCancelled {
			return nil
		}
		if b.Status == domain.BookingStatusPaid ||
			b.Status == domain.BookingStatusCheckedIn ||
			b.Status == domain.BookingStatusCompleted ||
			b.Status == domain.BookingStatusRefunded {
			return domain.NewBusinessException("Paid booking cannot be expired")
		}
		if b.ExpiresAt.IsZero() || b.ExpiresAt.After(s.currentTime()) {
			return domain.NewBusinessException("Booking has not expired yet")
		}
		return s.expireUnpaidBookingTx(txCtx, b)
	})
}

func isAllowedAdminBookingTransition(from, to domain.BookingStatus) bool {
	if from == to {
		return true
	}
	switch from {
	case domain.BookingStatusPending:
		return to == domain.BookingStatusConfirmed ||
			to == domain.BookingStatusPaid ||
			to == domain.BookingStatusCancelled ||
			to == domain.BookingStatusExpired
	case domain.BookingStatusConfirmed:
		return to == domain.BookingStatusPending ||
			to == domain.BookingStatusPaid ||
			to == domain.BookingStatusCancelled ||
			to == domain.BookingStatusExpired
	case domain.BookingStatusPaid:
		return to == domain.BookingStatusCheckedIn ||
			to == domain.BookingStatusCompleted ||
			to == domain.BookingStatusRefunded
	case domain.BookingStatusCheckedIn:
		return to == domain.BookingStatusCompleted
	default:
		// Terminal states: CANCELLED, EXPIRED, REFUNDED, COMPLETED.
		return false
	}
}

// UpdateBookingStatusByStaff restricts STAFF status changes to safe counter transitions:
// PENDING/CONFIRMED -> CANCELLED or PAID (only when a SUCCESS payment exists).
func (s *Service) UpdateBookingStatusByStaff(ctx context.Context, bookingID int64, status *domain.BookingStatus) error {
	if status == nil {
		return domain.NewBusinessException("Status is required")
	}
	target := *status
	if !target.IsValid() {
		return domain.NewBusinessException("Invalid booking status: " + string(target))
	}
	if target == domain.BookingStatusRefunded {
		return domain.NewForbiddenException("Chỉ ADMIN mới có quyền hoàn tiền đơn đặt vé")
	}
	if target != domain.BookingStatusCancelled && target != domain.BookingStatusPaid && target != domain.BookingStatusConfirmed {
		return domain.NewForbiddenException("Nhân viên chỉ được phép xác nhận, hủy đơn chưa thanh toán hoặc hoàn tất thanh toán hợp lệ")
	}
	return database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		b, err := s.lockBookingOrNotFound(txCtx, bookingID)
		if err != nil {
			return err
		}
		if b.Status == target {
			return nil
		}
		if b.Status != domain.BookingStatusPending && b.Status != domain.BookingStatusConfirmed {
			return domain.NewBusinessException(fmt.Sprintf("Cannot transition booking from %s to %s", b.Status, target))
		}
		if target == domain.BookingStatusPaid {
			return s.FinalizeSuccessfulBookingTx(txCtx, bookingID)
		}
		if target == domain.BookingStatusCancelled {
			return s.cancelOrExpireUnpaidBookingTx(txCtx, b, domain.BookingStatusCancelled)
		}
		if !b.ExpiresAt.IsZero() && !b.ExpiresAt.After(s.currentTime()) {
			return domain.NewBusinessException("Booking has expired")
		}
		return s.repo.UpdateBookingStatus(txCtx, b.ID, target)
	})
}

// UpdateBookingStatus implements AdminBookingController PUT /admin/bookings/{id}
// with an explicit state-machine allowlist.
func (s *Service) UpdateBookingStatus(ctx context.Context, bookingID int64, status *domain.BookingStatus) error {
	if status == nil {
		return domain.NewBusinessException("Status is required")
	}
	target := *status
	if !target.IsValid() {
		return domain.NewBusinessException("Invalid booking status: " + string(target))
	}

	return database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		b, err := s.lockBookingOrNotFound(txCtx, bookingID)
		if err != nil {
			return err
		}
		if b.Status == target {
			return nil
		}
		if !isAllowedAdminBookingTransition(b.Status, target) {
			return domain.NewBusinessException(fmt.Sprintf("Invalid booking status transition: %s -> %s", b.Status, target))
		}

		if target == domain.BookingStatusPaid {
			return s.FinalizeSuccessfulBookingTx(txCtx, bookingID)
		}

		if target == domain.BookingStatusCompleted && b.ShowtimeID != nil {
			showtime, err := s.repo.FindShowtimeWithDetails(txCtx, *b.ShowtimeID)
			if err != nil {
				return err
			}
			if showtime != nil && showtime.StartTime != nil && s.currentTime().Before(*showtime.StartTime) {
				return domain.NewBusinessException("Cannot mark booking COMPLETED before showtime starts")
			}
		}

		if target == domain.BookingStatusRefunded {
			payments, err := s.repo.FindPaymentsByBookingID(txCtx, bookingID)
			if err != nil {
				return err
			}
			var successPaymentIDs []int64
			for _, p := range payments {
				if p.Status == domain.PaymentStatusSuccess {
					successPaymentIDs = append(successPaymentIDs, p.ID)
				}
			}
			if len(successPaymentIDs) == 0 {
				return domain.NewBusinessException("Successful payment is required before refunding booking")
			}
			if len(successPaymentIDs) > 1 {
				return domain.NewConflictException("Booking has multiple SUCCESS payments; please reconcile payments individually before refunding")
			}
			if closer, ok := s.repo.(pendingRefundCloser); ok {
				if err := closer.ClosePendingRefundRequestsForBooking(txCtx, bookingID, "Đã hoàn tiền từ trang quản lý đơn đặt vé", s.currentTime()); err != nil {
					return err
				}
			}
			return s.RefundPaymentTx(txCtx, successPaymentIDs[0], false, "Refunded by booking status update")
		}

		if target == domain.BookingStatusCancelled || target == domain.BookingStatusExpired {
			return s.cancelOrExpireUnpaidBookingTx(txCtx, b, target)
		}

		return s.repo.UpdateBookingStatus(txCtx, b.ID, target)
	})
}

// DeleteBookingByAdmin hard-deletes unpaid/uncompleted bookings after releasing seats, restoring promo/combos, and refunding spent loyalty points.
func (s *Service) DeleteBookingByAdmin(ctx context.Context, bookingID int64) error {
	return database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		b, err := s.lockBookingOrNotFound(txCtx, bookingID)
		if err != nil {
			return err
		}
		if b.Status == domain.BookingStatusPaid ||
			b.Status == domain.BookingStatusCheckedIn ||
			b.Status == domain.BookingStatusCompleted ||
			b.Status == domain.BookingStatusRefunded {
			return domain.NewBusinessException("Cannot hard-delete a paid, checked-in, completed, or refunded booking")
		}
		if checker, ok := s.repo.(bookingHistoryChecker); ok {
			hasHistory, err := checker.HasBookingHistoryRows(txCtx, bookingID)
			if err != nil {
				return err
			}
			if hasHistory {
				return domain.NewBusinessException("Cannot hard-delete a booking with payment, ticket, refund, or loyalty history. Cancel the booking instead.")
			}
		}
		if err := s.repo.UpdateBookingStatus(txCtx, b.ID, domain.BookingStatusCancelled); err != nil {
			return err
		}
		if err := s.ReleaseSeatsForBookingTx(txCtx, bookingID); err != nil {
			return err
		}
		if err := s.RollbackPromotionTx(txCtx, bookingID); err != nil {
			return err
		}
		if err := s.RestoreConcessionStockTx(txCtx, bookingID); err != nil {
			return err
		}
		if err := s.RefundSpentPointsForUnpaidBookingTx(txCtx, b); err != nil {
			return err
		}
		if err := s.repo.DeleteBookingDetailsByBookingID(txCtx, bookingID); err != nil {
			return err
		}
		return s.repo.DeleteBookingByID(txCtx, bookingID)
	})
}

// SubmitRefundRequest implements POST /api/v1/bookings/{id}/refund-request (real SQL, zero stubs).
func (s *Service) SubmitRefundRequest(ctx context.Context, bookingID, userID int64, reason string) (*RefundRequestResponse, error) {
	return s.SubmitRefundRequestWithBank(ctx, bookingID, userID, RefundSubmitRequest{Reason: reason})
}

func normalizeOptionalStrPtr(p *string) *string {
	if p == nil {
		return nil
	}
	t := strings.TrimSpace(*p)
	if t == "" {
		return nil
	}
	return &t
}

func (s *Service) validateRefundEligibilityTx(txCtx context.Context, b *BookingRecord, now time.Time) (*ShowtimeRecord, error) {
	if b.Status != domain.BookingStatusPaid {
		return nil, domain.NewBusinessException("Chỉ đơn đặt vé đã thanh toán (PAID) mới có thể gửi yêu cầu hoàn tiền")
	}
	tickets, err := s.repo.FindTicketsByBookingID(txCtx, b.ID)
	if err != nil {
		return nil, err
	}
	if hasUsedOrCheckedInTicket(tickets) {
		return nil, domain.NewBusinessException("Không thể hoàn tiền vì vé đã được soát vào rạp")
	}
	var showtime *ShowtimeRecord
	if b.ShowtimeID != nil {
		showtime, err = s.repo.FindShowtimeWithDetails(txCtx, *b.ShowtimeID)
		if err != nil {
			return nil, err
		}
	}
	if showtime == nil || showtime.StartTime == nil || !now.Before(showtime.StartTime.Add(-RefundWindow)) {
		return nil, domain.NewBusinessException("Chỉ có thể gửi yêu cầu hoàn tiền trước giờ chiếu tối thiểu 12 giờ")
	}
	return showtime, nil
}

func validateRefundBankInfo(input RefundSubmitRequest) error {
	if normalizeOptionalStrPtr(input.BankBIN) == nil || normalizeOptionalStrPtr(input.BankAccountNo) == nil || normalizeOptionalStrPtr(input.BankAccountName) == nil {
		return domain.NewBusinessException("Vui lòng nhập đầy đủ ngân hàng, số tài khoản và tên chủ tài khoản")
	}
	return nil
}

func (s *Service) SubmitRefundRequestWithBank(ctx context.Context, bookingID, userID int64, input RefundSubmitRequest) (*RefundRequestResponse, error) {
	trimmedReason := strings.TrimSpace(input.Reason)
	if trimmedReason == "" {
		return nil, domain.NewBusinessException("Vui lòng nhập lý do yêu cầu hoàn tiền")
	}
	if err := validateRefundBankInfo(input); err != nil {
		return nil, err
	}

	var response *RefundRequestResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		// Global refund lock order: refund_requests -> bookings (prevents AB-BA deadlock with ApproveRefundRequest).
		if locker, ok := s.repo.(refundRequestLocker); ok {
			if _, _, err := locker.LockRefundRequestForResubmit(txCtx, bookingID); err != nil {
				return err
			}
		}
		b, err := s.repo.LockBookingByID(txCtx, bookingID)
		if err != nil {
			return err
		}
		if b == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Không tìm thấy đơn đặt vé: %d", bookingID))
		}
		if b.UserID == nil || *b.UserID != userID {
			return domain.NewForbiddenException("Bạn không có quyền gửi yêu cầu hoàn tiền cho đơn này")
		}
		now := s.currentTime()
		showtime, err := s.validateRefundEligibilityTx(txCtx, b, now)
		if err != nil {
			return err
		}

		dup, err := s.repo.ExistsActiveRefundRequest(txCtx, bookingID)
		if err != nil {
			return err
		}
		if dup {
			return domain.NewConflictException("Đơn đặt vé này đã có yêu cầu hoàn tiền đang chờ duyệt hoặc đã hoàn tất")
		}

		payments, err := s.repo.FindPaymentsByBookingID(txCtx, bookingID)
		if err != nil {
			return err
		}
		var successPayment *PaymentRecord
		for i := range payments {
			if payments[i].Status == domain.PaymentStatusSuccess {
				successPayment = &payments[i]
				break
			}
		}
		if successPayment == nil {
			return domain.NewBusinessException("Không tìm thấy giao dịch thanh toán hợp lệ cho đơn đặt vé này")
		}

		amount := b.FinalAmount
		if amount == 0 && successPayment.Amount > 0 {
			amount = successPayment.Amount
		}
		if amount <= 0 {
			return domain.NewBusinessException("Đơn đặt vé 0đ không cần yêu cầu hoàn tiền ngân hàng. Vui lòng dùng chức năng Hủy vé để hoàn ghế, combo và điểm thưởng.")
		}
		user, err := s.repo.FindUserByID(txCtx, userID)
		if err != nil {
			return err
		}

		rec := &RefundRequestRecord{
			BookingID:         &b.ID,
			BookingCode:       strPtr(b.BookingCode),
			MovieTitle:        showtime.MovieTitle,
			ShowtimeStartTime: showtime.StartTime,
			UserID:            &userID,
			PaymentID:         &successPayment.ID,
			Amount:            amount,
			Reason:            trimmedReason,
			Status:            domain.RefundRequestStatusPending,
			CreatedAt:         now,
			BankBIN:           normalizeOptionalStrPtr(input.BankBIN),
			BankName:          normalizeOptionalStrPtr(input.BankName),
			BankShortName:     normalizeOptionalStrPtr(input.BankShortName),
			BankLogoURL:       normalizeOptionalStrPtr(input.BankLogoURL),
			BankAccountNo:     normalizeOptionalStrPtr(input.BankAccountNo),
			BankAccountName:   normalizeOptionalStrPtr(input.BankAccountName),
			UpdatedAt:         &now,
		}
		if user != nil {
			rec.UserFullName = strPtr(user.FullName)
			rec.UserEmail = strPtr(user.Email)
		}
		id, err := s.repo.InsertRefundRequest(txCtx, rec)
		if err != nil {
			return err
		}
		rec.ID = id

		s.CreateNotificationSafe(
			txCtx,
			userID,
			"Đã tiếp nhận yêu cầu hoàn tiền #"+b.BookingCode,
			"Yêu cầu hoàn tiền của bạn đang chờ Quản trị viên xét duyệt.",
			domain.NotificationTypeBooking,
			map[string]any{
				"bookingId":       b.ID,
				"bookingCode":     b.BookingCode,
				"refundRequestId": id,
			},
		)

		mapped := mapRefundRequestResponse(*rec)
		response = &mapped
		return nil
	})
	if err != nil {
		return nil, err
	}
	return response, nil
}

// GetLatestRefundRequestForBooking implements GET /api/v1/bookings/{id}/refund-request.
// Returns (nil, nil) when the booking exists and is accessible but has no refund requests yet.
func (s *Service) GetLatestRefundRequestForBooking(ctx context.Context, bookingID, userID int64, isAdmin bool) (*RefundRequestResponse, error) {
	b, err := s.repo.FindBookingByIDWithDetails(ctx, bookingID)
	if err != nil {
		return nil, err
	}
	if b == nil {
		return nil, domain.NewResourceNotFoundException(fmt.Sprintf("Không tìm thấy đơn đặt vé: %d", bookingID))
	}
	if !isAdmin && (b.UserID == nil || *b.UserID != userID) {
		return nil, domain.NewForbiddenException("Bạn không có quyền xem thông tin hoàn tiền của đơn này")
	}
	rec, err := s.repo.FindLatestRefundRequestByBookingID(ctx, bookingID)
	if err != nil {
		return nil, err
	}
	if rec == nil {
		return nil, nil
	}
	mapped := mapRefundRequestResponse(*rec)
	return &mapped, nil
}

// --- Notifications CRUD ---

// GetMyNotifications returns paginated notifications for userID (clamping page >= 0, size in 1..100).
func (s *Service) GetMyNotifications(ctx context.Context, userID int64, page, size int) ([]NotificationResponse, error) {
	safePage := max(page, 0)
	safeSize := size
	if safeSize < 1 {
		safeSize = 1
	}
	if safeSize > 100 {
		safeSize = 100
	}
	if safePage > math.MaxInt/safeSize {
		return []NotificationResponse{}, nil
	}
	offset := safePage * safeSize
	rows, err := s.repo.ListNotificationsByUserID(ctx, userID, safeSize, offset)
	if err != nil {
		return nil, err
	}
	out := make([]NotificationResponse, 0, len(rows))
	for _, n := range rows {
		out = append(out, mapNotificationResponse(n))
	}
	return out, nil
}

// GetUnreadNotificationCount returns the unread notification count for userID.
func (s *Service) GetUnreadNotificationCount(ctx context.Context, userID int64) (int64, error) {
	return s.repo.CountUnreadNotifications(ctx, userID)
}

// MarkNotificationAsRead enforces ownership (403) and idempotently marks a notification read.
func (s *Service) MarkNotificationAsRead(ctx context.Context, notificationID, userID int64) (*NotificationResponse, error) {
	var resp *NotificationResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		n, err := s.repo.FindNotificationByID(txCtx, notificationID)
		if err != nil {
			return err
		}
		if n == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Không tìm thấy thông báo: %d", notificationID))
		}
		if n.UserID == nil || *n.UserID != userID {
			return domain.NewForbiddenException("Bạn không có quyền truy cập thông báo này")
		}
		if n.IsRead == nil || !*n.IsRead {
			if err := s.repo.MarkNotificationRead(txCtx, notificationID); err != nil {
				return err
			}
			t := true
			n.IsRead = &t
		}
		mapped := mapNotificationResponse(*n)
		resp = &mapped
		return nil
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// MarkAllNotificationsAsRead marks all unread notifications for userID as read.
func (s *Service) MarkAllNotificationsAsRead(ctx context.Context, userID int64) (int64, error) {
	var affected int64
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		var err error
		affected, err = s.repo.MarkAllNotificationsRead(txCtx, userID)
		return err
	})
	if err != nil {
		return 0, err
	}
	return affected, nil
}

// DeleteNotification enforces ownership (403) and deletes the notification.
func (s *Service) DeleteNotification(ctx context.Context, notificationID, userID int64) error {
	return database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		n, err := s.repo.FindNotificationByID(txCtx, notificationID)
		if err != nil {
			return err
		}
		if n == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Không tìm thấy thông báo: %d", notificationID))
		}
		if n.UserID == nil || *n.UserID != userID {
			return domain.NewForbiddenException("Bạn không có quyền truy cập thông báo này")
		}
		return s.repo.DeleteNotification(txCtx, notificationID)
	})
}

// CreateNotificationSafe persists a best-effort notification without failing the caller's transaction.
func (s *Service) CreateNotificationSafe(
	ctx context.Context,
	userID int64,
	title, message string,
	notifType domain.NotificationType,
	metadata map[string]any,
) {
	_ = s.createNotificationChecked(ctx, userID, title, message, notifType, metadata)
}

func (s *Service) createNotificationChecked(
	ctx context.Context,
	userID int64,
	title, message string,
	notifType domain.NotificationType,
	metadata map[string]any,
) bool {
	if userID <= 0 {
		return false
	}
	resolvedTitle := strings.TrimSpace(title)
	if resolvedTitle == "" {
		resolvedTitle = "Thông báo"
	}
	resolvedType := notifType
	if !resolvedType.IsValid() {
		resolvedType = domain.NotificationTypeSystem
	}
	var metaPtr *string
	if len(metadata) > 0 {
		raw, err := json.Marshal(metadata)
		if err != nil {
			s.log.Warn("Failed to serialize notification metadata", "user_id", userID, "error", err)
		} else {
			str := string(raw)
			metaPtr = &str
		}
	}
	now := s.currentTime()
	if _, err := s.repo.InsertNotification(ctx, &NotificationRecord{
		UserID:    &userID,
		Title:     resolvedTitle,
		Message:   strings.TrimSpace(message),
		Type:      resolvedType,
		Metadata:  metaPtr,
		CreatedAt: &now,
	}); err != nil {
		s.log.Warn("Failed to persist notification", "user_id", userID, "title", resolvedTitle, "error", err)
		return false
	}
	return true
}

// --- Exported Transactional Hooks (shared with Wave 5A/5B) ---

// FinalizeSuccessfulBookingTx marks a booking PAID (requires an existing SUCCESS payment),
// books seats, creates missing tickets, earns loyalty points, and queues success email AfterCommit.
func (s *Service) FinalizeSuccessfulBookingTx(ctx context.Context, bookingID int64) error {
	b, err := s.lockBookingOrNotFound(ctx, bookingID)
	if err != nil {
		return err
	}
	payments, err := s.repo.FindPaymentsByBookingID(ctx, bookingID)
	if err != nil {
		return err
	}
	var successPayment *PaymentRecord
	for i := range payments {
		if payments[i].Status == domain.PaymentStatusSuccess {
			successPayment = &payments[i]
			break
		}
	}
	if successPayment == nil {
		return domain.NewBusinessException("Successful payment is required before marking booking as paid")
	}

	now := s.currentTime()
	if b.Status == domain.BookingStatusPaid ||
		b.Status == domain.BookingStatusCheckedIn ||
		b.Status == domain.BookingStatusCompleted {
		if successPayment.PaidAt == nil {
			successPayment.PaidAt = &now
			successPayment.UpdatedAt = &now
			return s.repo.UpdatePayment(ctx, successPayment)
		}
		return nil
	}
	if b.Status == domain.BookingStatusCancelled ||
		b.Status == domain.BookingStatusExpired ||
		b.Status == domain.BookingStatusRefunded {
		return domain.NewConflictException(fmt.Sprintf(
			"Booking %s is already %s and cannot be finalized as PAID",
			b.BookingCode,
			b.Status,
		))
	}

	if err := s.MarkSeatsBookedSafelyTx(ctx, b, now); err != nil {
		return err
	}
	if successPayment.PaidAt == nil {
		successPayment.PaidAt = &now
	}
	successPayment.UpdatedAt = &now
	if err := s.repo.UpdatePayment(ctx, successPayment); err != nil {
		return err
	}
	// Supersede any remaining PENDING payments on this booking so lingering links cannot double-charge.
	for i := range payments {
		p := &payments[i]
		if p.ID == successPayment.ID || p.Status != domain.PaymentStatusPending {
			continue
		}
		p.Status = domain.PaymentStatusFailed
		p.UpdatedAt = &now
		if raw, mErr := appendPaymentAuditJSON(p.RawResponse, fmt.Sprintf("Superseded by successful payment #%d", successPayment.ID), now); mErr == nil {
			p.RawResponse = &raw
		}
		if err := s.repo.UpdatePayment(ctx, p); err != nil {
			return err
		}
	}
	if err := s.repo.UpdateBookingStatus(ctx, b.ID, domain.BookingStatusPaid); err != nil {
		return err
	}
	b.Status = domain.BookingStatusPaid

	if err := s.CreateTicketsIfMissingTx(ctx, b, now); err != nil {
		return err
	}
	if err := s.EarnPointsForBookingTx(ctx, b); err != nil {
		return err
	}
	if err := s.queuePaymentSuccessEmail(ctx, b); err != nil {
		return err
	}
	s.notifyBookingLifecycle(
		ctx,
		b,
		"Đặt vé thành công #"+b.BookingCode,
		"Thanh toán thành công cho đơn #"+b.BookingCode+". Vé điện tử đã sẵn sàng!",
	)
	return nil
}

// FinalizeFailedBookingTx cancels an unpaid booking after payment failure/cancellation/expiration,
// releasing seats (SSE AVAILABLE AfterCommit), cancelling non-USED tickets, rolling back promo/combos,
// refunding spent loyalty points, and notifying the user.
// Guards PAID/CHECKED_IN/COMPLETED -> 400 and REFUNDED -> 409; idempotent on CANCELLED/EXPIRED.
func (s *Service) FinalizeFailedBookingTx(ctx context.Context, bookingID int64) error {
	b, err := s.lockBookingOrNotFound(ctx, bookingID)
	if err != nil {
		return err
	}
	if b.Status == domain.BookingStatusPaid ||
		b.Status == domain.BookingStatusCheckedIn ||
		b.Status == domain.BookingStatusCompleted {
		return domain.NewBusinessException("Paid bookings cannot be failed")
	}
	if b.Status == domain.BookingStatusRefunded {
		return domain.NewConflictException(fmt.Sprintf(
			"Booking %s is already %s and cannot be marked failed",
			b.BookingCode,
			b.Status,
		))
	}
	if b.Status == domain.BookingStatusCancelled || b.Status == domain.BookingStatusExpired {
		return nil
	}
	if err := s.cancelOrExpireUnpaidBookingTx(ctx, b, domain.BookingStatusCancelled); err != nil {
		return err
	}
	s.notifyBookingLifecycle(
		ctx,
		b,
		"Thanh toán thất bại #"+b.BookingCode,
		"Giao dịch cho đơn #"+b.BookingCode+" không thành công. Ghế đã được giải phóng.",
	)
	return nil
}

// RefundPaymentTx validates and refunds paymentID inside an active transaction,
// acquiring locks strictly in global order (bookings -> payments) to prevent AB-BA deadlocks,
// appending audit metadata to payments.raw_response, releasing seats, cancelling tickets,
// rolling back promo/combos, and reversing loyalty points.
func (s *Service) RefundPaymentTx(ctx context.Context, paymentID int64, enforceShowtimeWindow bool, auditMessage string) error {
	bookingID, err := s.repo.FindPaymentBookingID(ctx, paymentID)
	if err != nil {
		return err
	}
	if bookingID == nil {
		return domain.NewResourceNotFoundException(fmt.Sprintf("Payment not found: %d", paymentID))
	}
	b, err := s.lockBookingOrNotFound(ctx, *bookingID)
	if err != nil {
		return err
	}
	p, err := s.repo.LockPaymentByID(ctx, paymentID)
	if err != nil {
		return err
	}
	if p == nil || p.BookingID != b.ID {
		return domain.NewResourceNotFoundException(fmt.Sprintf("Payment not found: %d", paymentID))
	}
	if p.Status == domain.PaymentStatusRefunded {
		return nil
	}
	if p.Status != domain.PaymentStatusSuccess {
		return domain.NewBusinessException("Only successful payments can be refunded")
	}
	if b.Status != domain.BookingStatusPaid {
		return domain.NewBusinessException("Only paid bookings can be refunded")
	}
	tickets, err := s.repo.FindTicketsByBookingID(ctx, b.ID)
	if err != nil {
		return err
	}
	if hasUsedOrCheckedInTicket(tickets) {
		return domain.NewBusinessException("Cannot change booking because at least one ticket was used or checked in")
	}
	now := s.currentTime()
	if enforceShowtimeWindow {
		var showtime *ShowtimeRecord
		if b.ShowtimeID != nil {
			showtime, err = s.repo.FindShowtimeWithDetails(ctx, *b.ShowtimeID)
			if err != nil {
				return err
			}
		}
		if showtime == nil || showtime.StartTime == nil || !now.Before(showtime.StartTime.Add(-RefundWindow)) {
			return domain.NewBusinessException("Paid tickets can only be cancelled at least 12 hours before showtime")
		}
	}

	nextRaw, err := appendPaymentAuditJSON(p.RawResponse, auditMessage, now)
	if err != nil {
		return err
	}
	p.RawResponse = &nextRaw
	p.Status = domain.PaymentStatusRefunded
	p.UpdatedAt = &now
	if err := s.repo.UpdatePayment(ctx, p); err != nil {
		return err
	}
	if err := s.repo.UpdateBookingStatus(ctx, b.ID, domain.BookingStatusRefunded); err != nil {
		return err
	}
	b.Status = domain.BookingStatusRefunded

	if err := s.ReleaseSeatsForBookingTx(ctx, b.ID); err != nil {
		return err
	}
	if err := s.cancelNonUsedTicketsTx(ctx, b.ID); err != nil {
		return err
	}
	if err := s.RollbackPromotionTx(ctx, b.ID); err != nil {
		return err
	}
	if err := s.RestoreConcessionStockTx(ctx, b.ID); err != nil {
		return err
	}
	if err := s.ReversePointsForBookingTx(ctx, b); err != nil {
		return err
	}
	s.notifyBookingLifecycle(
		ctx,
		b,
		"Hoàn tiền thành công #"+b.BookingCode,
		"Đơn đặt vé #"+b.BookingCode+" đã được hoàn tiền thành công.",
	)
	return nil
}

// MarkSeatsBookedSafelyTx locks booking's seats ORDER BY id ASC, verifies no other active owner
// or already-BOOKED status (409), marks BOOKED, and queues SSE BOOKED AfterCommit.
func (s *Service) MarkSeatsBookedSafelyTx(ctx context.Context, b *BookingRecord, bookedAt time.Time) error {
	details, err := s.repo.FindBookingDetailsByBookingID(ctx, b.ID)
	if err != nil {
		return err
	}
	seatRowIDs := uniqueShowtimeSeatIDs(details)
	if len(seatRowIDs) == 0 {
		return nil
	}
	locked, err := s.repo.LockShowtimeSeatsByIDs(ctx, seatRowIDs)
	if err != nil {
		return err
	}
	now := s.currentTime()
	for _, seat := range locked {
		ownedByOther, err := s.repo.ExistsActiveBookingForSeatExcl(ctx, seat.ID, b.ID, now)
		if err != nil {
			return err
		}
		if ownedByOther || seat.Status == domain.ShowtimeSeatStatusBooked || seat.Status == domain.ShowtimeSeatStatusMaintenance {
			return domain.NewConflictException(fmt.Sprintf(
				"One or more seats in booking %s are already held, booked, or under maintenance",
				b.BookingCode,
			))
		}
	}
	if err := s.repo.MarkSeatsBookedByIDs(ctx, seatRowIDs, bookedAt); err != nil {
		return err
	}
	if s.hub != nil {
		events := make([]SeatStatusEvent, 0, len(locked))
		for _, seat := range locked {
			events = append(events, SeatStatusEvent{
				ShowtimeID: seat.ShowtimeID,
				SeatID:     seat.SeatID,
				Status:     domain.ShowtimeSeatStatusBooked,
			})
		}
		return s.afterCommit(ctx, func() {
			for _, ev := range events {
				s.hub.Publish(ev.ShowtimeID, ev.SeatID, ev.Status)
			}
		})
	}
	return nil
}

// ReleaseSeatsForBookingTx locks booking's showtime_seats ORDER BY id ASC, skips seats owned by
// another active booking, resets eligible seats to AVAILABLE, and queues SSE AVAILABLE AfterCommit.
func (s *Service) ReleaseSeatsForBookingTx(ctx context.Context, bookingID int64) error {
	details, err := s.repo.FindBookingDetailsByBookingID(ctx, bookingID)
	if err != nil {
		return err
	}
	seatRowIDs := uniqueShowtimeSeatIDs(details)
	if len(seatRowIDs) == 0 {
		return nil
	}
	locked, err := s.repo.LockShowtimeSeatsByIDs(ctx, seatRowIDs)
	if err != nil {
		return err
	}
	if len(locked) == 0 {
		return nil
	}

	releaseIDs := make([]int64, 0, len(locked))
	events := make([]SeatStatusEvent, 0, len(locked))
	now := s.currentTime()
	for _, seat := range locked {
		ownedByOther, err := s.repo.ExistsActiveBookingForSeatExcl(ctx, seat.ID, bookingID, now)
		if err != nil {
			return err
		}
		if ownedByOther || seat.Status == domain.ShowtimeSeatStatusMaintenance {
			continue
		}
		releaseIDs = append(releaseIDs, seat.ID)
		events = append(events, SeatStatusEvent{
			ShowtimeID: seat.ShowtimeID,
			SeatID:     seat.SeatID,
			Status:     domain.ShowtimeSeatStatusAvailable,
		})
	}
	if len(releaseIDs) == 0 {
		return nil
	}
	if err := s.repo.ReleaseSeatsByIDs(ctx, releaseIDs); err != nil {
		return err
	}
	if s.hub != nil {
		return s.afterCommit(ctx, func() {
			for _, ev := range events {
				s.hub.Publish(ev.ShowtimeID, ev.SeatID, ev.Status)
			}
		})
	}
	return nil
}

// RollbackPromotionTx decrements used_count/increments version on promotions used by bookingID and removes usage rows.
func (s *Service) RollbackPromotionTx(ctx context.Context, bookingID int64) error {
	usages, err := s.repo.FindPromotionUsagesByBookingID(ctx, bookingID)
	if err != nil {
		return err
	}
	if len(usages) == 0 {
		return nil
	}
	for _, u := range usages {
		if err := s.repo.DecrementPromotionUsedCount(ctx, u.PromotionID); err != nil {
			return err
		}
	}
	return s.repo.DeletePromotionUsagesByBookingID(ctx, bookingID)
}

// RestoreConcessionStockTx locks concessions ORDER BY id ASC, restores reserved quantities, and deletes booking_concessions.
func (s *Service) RestoreConcessionStockTx(ctx context.Context, bookingID int64) error {
	items, err := s.repo.FindBookingConcessionsByBookingID(ctx, bookingID)
	if err != nil {
		return err
	}
	if len(items) == 0 {
		return nil
	}
	totals := make(map[int64]int)
	for _, item := range items {
		if item.ConcessionID != nil && item.Quantity > 0 {
			totals[*item.ConcessionID] += item.Quantity
		}
	}
	if len(totals) > 0 {
		ids := make([]int64, 0, len(totals))
		for id := range totals {
			ids = append(ids, id)
		}
		sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })

		locked, err := s.repo.LockConcessionsByIDs(ctx, ids)
		if err != nil {
			return err
		}
		for _, c := range locked {
			if qty := totals[c.ID]; qty > 0 {
				if err := s.repo.IncrementConcessionStock(ctx, c.ID, qty); err != nil {
					return err
				}
			}
		}
	}
	return s.repo.DeleteBookingConcessionsByBookingID(ctx, bookingID)
}

// CreateTicketsIfMissingTx creates VALID tickets with TCK_<code>_<detailId>, UUID qr_token, and URL-encoded qr_url.
func (s *Service) CreateTicketsIfMissingTx(ctx context.Context, b *BookingRecord, now time.Time) error {
	details, err := s.repo.FindBookingDetailsByBookingID(ctx, b.ID)
	if err != nil {
		return err
	}
	for _, d := range details {
		exists, err := s.repo.ExistsTicketByBookingDetailID(ctx, d.ID)
		if err != nil {
			return err
		}
		if exists {
			continue
		}
		ticketCode := fmt.Sprintf("TCK_%s_%d", b.BookingCode, d.ID)
		qrToken, err := generateUUIDv4()
		if err != nil {
			return err
		}
		qrURL := s.buildTicketQRURL(ticketCode, qrToken)
		checkedIn := false
		detailID := d.ID
		if _, err := s.repo.InsertTicket(ctx, &TicketRecord{
			BookingDetailID: &detailID,
			TicketCode:      ticketCode,
			QRToken:         qrToken,
			QRURL:           &qrURL,
			Status:          domain.TicketStatusValid,
			CheckedIn:       &checkedIn,
			CreatedAt:       &now,
		}); err != nil {
			return err
		}
	}
	return nil
}

// EarnPointsForBookingTx mirrors MembershipServiceImpl.earnPointsForBooking using exact big.Int math.
func (s *Service) EarnPointsForBookingTx(ctx context.Context, b *BookingRecord) error {
	if b == nil || b.ID == 0 || b.UserID == nil {
		return nil
	}
	user, err := s.repo.FindUserByID(ctx, *b.UserID)
	if err != nil {
		return err
	}
	if user != nil && isWalkInEmail(user.Email) {
		return nil
	}
	alreadyEarned, err := s.repo.ExistsPointLogByBookingAndAction(ctx, b.ID, domain.PointActionTypeEarn)
	if err != nil {
		return err
	}
	if alreadyEarned {
		return nil
	}
	cfg, err := s.getOrCreateLoyaltyConfigTx(ctx)
	if err != nil {
		return err
	}
	profile, err := s.getOrCreateLoyaltyProfileTx(ctx, *b.UserID)
	if err != nil {
		return err
	}
	prevTier := profile.Tier
	if !prevTier.IsValid() {
		prevTier = domain.LoyaltyTierBronze
	}
	prevMultBps := MultiplierBpsForTier(prevTier, cfg)
	earned := CalculateEarnedPoints(b.FinalAmount, cfg.VNDPerPoint, prevMultBps)

	details, err := s.repo.FindBookingDetailsByBookingID(ctx, b.ID)
	if err != nil {
		return err
	}
	now := s.currentTime()
	profile.CurrentPoints += earned
	profile.TotalEarned += earned
	profile.TotalSpend += b.FinalAmount
	profile.TotalTickets += len(details)
	profile.Tier = CalculateLoyaltyTier(profile.TotalEarned, profile.TotalSpend, profile.TotalTickets, cfg)
	profile.UpdatedAt = &now
	if err := s.repo.UpdateLoyaltyProfile(ctx, *profile); err != nil {
		return err
	}
	bookingID := b.ID
	if err := s.repo.InsertPointLog(ctx, PointLogRecord{
		UserID:       *b.UserID,
		BookingID:    &bookingID,
		ChangeAmount: earned,
		ActionType:   domain.PointActionTypeEarn,
		Reason:       "Tích điểm từ đơn đặt vé #" + b.BookingCode,
		CreatedAt:    now,
	}); err != nil {
		return err
	}

	if LoyaltyTierRank(profile.Tier) > LoyaltyTierRank(prevTier) {
		newMult := FormatMultiplierBps(MultiplierBpsForTier(profile.Tier, cfg))
		s.CreateNotificationSafe(
			ctx,
			*b.UserID,
			"Chúc mừng nâng hạng thành viên "+string(profile.Tier)+"!",
			"Bạn vừa đạt hạng "+string(profile.Tier)+" tại Cinema Hub với hệ số tích điểm x"+newMult+".",
			domain.NotificationTypePromotion,
			map[string]any{"kind": "TIER_UPGRADE", "tier": string(profile.Tier)},
		)
	}
	return nil
}

// ReversePointsForBookingTx mirrors MembershipServiceImpl.reversePointsForBooking.
func (s *Service) ReversePointsForBookingTx(ctx context.Context, b *BookingRecord) error {
	if b == nil || b.ID == 0 || b.UserID == nil {
		return nil
	}
	user, err := s.repo.FindUserByID(ctx, *b.UserID)
	if err != nil {
		return err
	}
	if user != nil && isWalkInEmail(user.Email) {
		return nil
	}
	alreadyRefunded, err := s.repo.ExistsPointLogByBookingAndAction(ctx, b.ID, domain.PointActionTypeRefund)
	if err != nil {
		return err
	}
	if alreadyRefunded {
		return nil
	}
	cfg, err := s.getOrCreateLoyaltyConfigTx(ctx)
	if err != nil {
		return err
	}
	profile, err := s.getOrCreateLoyaltyProfileTx(ctx, *b.UserID)
	if err != nil {
		return err
	}
	earnedToReverse, err := s.repo.SumPointLogsByBookingAndAction(ctx, b.ID, domain.PointActionTypeEarn)
	if err != nil {
		return err
	}
	spentToRestore := b.PointsUsed
	details, err := s.repo.FindBookingDetailsByBookingID(ctx, b.ID)
	if err != nil {
		return err
	}

	now := s.currentTime()
	// Allow negative current_points (debt) so refunding a booking whose earned points were
	// already spent cannot mint free points on subsequent refunds.
	profile.CurrentPoints = profile.CurrentPoints - earnedToReverse + spentToRestore
	profile.TotalEarned = max(0, profile.TotalEarned-earnedToReverse)
	profile.TotalSpend = max(0, profile.TotalSpend-b.FinalAmount)
	profile.TotalTickets = max(0, profile.TotalTickets-len(details))
	profile.Tier = CalculateLoyaltyTier(profile.TotalEarned, profile.TotalSpend, profile.TotalTickets, cfg)
	profile.UpdatedAt = &now
	if err := s.repo.UpdateLoyaltyProfile(ctx, *profile); err != nil {
		return err
	}

	netDelta := spentToRestore - earnedToReverse
	if netDelta != 0 || earnedToReverse > 0 || spentToRestore > 0 || b.FinalAmount > 0 || len(details) > 0 {
		bookingID := b.ID
		if err := s.repo.InsertPointLog(ctx, PointLogRecord{
			UserID:       *b.UserID,
			BookingID:    &bookingID,
			ChangeAmount: netDelta,
			ActionType:   domain.PointActionTypeRefund,
			Reason:       "Hoàn / thu hồi điểm do hoàn tiền đơn #" + b.BookingCode,
			CreatedAt:    now,
		}); err != nil {
			return err
		}
	}
	if spentToRestore > 0 {
		if err := s.repo.UpdateBookingPoints(ctx, b.ID, 0, 0); err != nil {
			return err
		}
		b.PointsUsed = 0
		b.PointsDiscount = 0
	}
	return nil
}

// RefundSpentPointsForUnpaidBookingTx mirrors MembershipServiceImpl.refundSpentPointsForUnpaidBooking.
func (s *Service) RefundSpentPointsForUnpaidBookingTx(ctx context.Context, b *BookingRecord) error {
	if b == nil || b.ID == 0 || b.UserID == nil || b.PointsUsed <= 0 {
		return nil
	}
	spent := b.PointsUsed
	profile, err := s.getOrCreateLoyaltyProfileTx(ctx, *b.UserID)
	if err != nil {
		return err
	}
	now := s.currentTime()
	profile.CurrentPoints += spent
	profile.UpdatedAt = &now
	if err := s.repo.UpdateLoyaltyProfile(ctx, *profile); err != nil {
		return err
	}
	bookingID := b.ID
	if err := s.repo.InsertPointLog(ctx, PointLogRecord{
		UserID:       *b.UserID,
		BookingID:    &bookingID,
		ChangeAmount: spent,
		ActionType:   domain.PointActionTypeRefund,
		Reason:       "Hoàn lại điểm đã dùng cho đơn hủy/hết hạn #" + b.BookingCode,
		CreatedAt:    now,
	}); err != nil {
		return err
	}
	if err := s.repo.UpdateBookingPoints(ctx, b.ID, 0, 0); err != nil {
		return err
	}
	b.PointsUsed = 0
	b.PointsDiscount = 0
	return nil
}

// --- Internal helpers ---

func (s *Service) lockBookingOrNotFound(ctx context.Context, bookingID int64) (*BookingRecord, error) {
	b, err := s.repo.LockBookingByID(ctx, bookingID)
	if err != nil {
		return nil, err
	}
	if b == nil {
		return nil, domain.NewResourceNotFoundException(fmt.Sprintf("Booking not found: %d", bookingID))
	}
	return b, nil
}

func (s *Service) expireUnpaidBookingTx(ctx context.Context, b *BookingRecord) error {
	if b.Status != domain.BookingStatusPending && b.Status != domain.BookingStatusConfirmed {
		return nil
	}
	if err := s.cancelOrExpireUnpaidBookingTx(ctx, b, domain.BookingStatusExpired); err != nil {
		return err
	}
	s.notifyBookingLifecycle(
		ctx,
		b,
		"Đơn đặt vé #"+b.BookingCode+" đã hết hạn",
		"Thời gian giữ ghế cho đơn #"+b.BookingCode+" đã kết thúc.",
	)
	return nil
}

func (s *Service) cancelOrExpireUnpaidBookingTx(ctx context.Context, b *BookingRecord, nextStatus domain.BookingStatus) error {
	tickets, err := s.repo.FindTicketsByBookingID(ctx, b.ID)
	if err != nil {
		return err
	}
	if hasUsedOrCheckedInTicket(tickets) {
		return domain.NewBusinessException("Cannot change booking because at least one ticket was used or checked in")
	}
	if err := s.repo.UpdateBookingStatus(ctx, b.ID, nextStatus); err != nil {
		return err
	}
	b.Status = nextStatus
	for _, t := range tickets {
		if t.Status != domain.TicketStatusUsed {
			if err := s.repo.UpdateTicketStatus(ctx, t.ID, domain.TicketStatusCancelled); err != nil {
				return err
			}
		}
	}
	if err := s.failPendingPaymentsTx(ctx, b.ID); err != nil {
		return err
	}
	if err := s.ReleaseSeatsForBookingTx(ctx, b.ID); err != nil {
		return err
	}
	if err := s.RollbackPromotionTx(ctx, b.ID); err != nil {
		return err
	}
	if err := s.RestoreConcessionStockTx(ctx, b.ID); err != nil {
		return err
	}
	return s.RefundSpentPointsForUnpaidBookingTx(ctx, b)
}

func (s *Service) cancelNonUsedTicketsTx(ctx context.Context, bookingID int64) error {
	tickets, err := s.repo.FindTicketsByBookingID(ctx, bookingID)
	if err != nil {
		return err
	}
	for _, t := range tickets {
		if t.Status != domain.TicketStatusUsed {
			if err := s.repo.UpdateTicketStatus(ctx, t.ID, domain.TicketStatusCancelled); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Service) failPendingPaymentsTx(ctx context.Context, bookingID int64) error {
	payments, err := s.repo.FindPaymentsByBookingID(ctx, bookingID)
	if err != nil {
		return err
	}
	now := s.currentTime()
	for i := range payments {
		if payments[i].Status == domain.PaymentStatusPending {
			payments[i].Status = domain.PaymentStatusFailed
			payments[i].UpdatedAt = &now
			if err := s.repo.UpdatePayment(ctx, &payments[i]); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Service) notifyBookingLifecycle(ctx context.Context, b *BookingRecord, title, message string) {
	if b == nil || b.UserID == nil {
		return
	}
	s.CreateNotificationSafe(
		ctx,
		*b.UserID,
		title,
		message,
		domain.NotificationTypeBooking,
		map[string]any{"bookingId": b.ID, "bookingCode": b.BookingCode},
	)
}

func (s *Service) queuePaymentSuccessEmail(ctx context.Context, b *BookingRecord) error {
	if s.mailSvc == nil || b.UserID == nil {
		return nil
	}
	user, err := s.repo.FindUserByID(ctx, *b.UserID)
	if err != nil {
		return err
	}
	if user == nil || strings.TrimSpace(user.Email) == "" || isWalkInEmail(user.Email) {
		return nil
	}

	var showtime *ShowtimeRecord
	if b.ShowtimeID != nil {
		showtime, err = s.repo.FindShowtimeWithDetails(ctx, *b.ShowtimeID)
		if err != nil {
			return err
		}
	}
	details, err := s.repo.FindBookingDetailsByBookingID(ctx, b.ID)
	if err != nil {
		return err
	}

	toEmail := user.Email
	fullName := user.FullName
	bookingCode := b.BookingCode
	totalAmount := strconv.FormatInt(b.FinalAmount, 10) + " VND"
	movieTitle := "Cinema Hub"
	cinemaName := "-"
	roomName := "-"
	showtimeText := "-"
	if showtime != nil {
		if showtime.MovieTitle != nil {
			movieTitle = *showtime.MovieTitle
		}
		if showtime.CinemaName != nil {
			cinemaName = *showtime.CinemaName
		}
		if showtime.RoomName != nil {
			roomName = *showtime.RoomName
		}
		if showtime.StartTime != nil {
			showtimeText = strings.Replace(httpx.FormatTimestamp(*showtime.StartTime), "T", " ", 1)
		}
	}
	seatCodes := joinSeatCodes(details)
	subject := "[Cinema Hub] Xác nhận đặt vé thành công - " + bookingCode
	plainBody := fmt.Sprintf(
		"Xin chào %s,\n\nĐơn đặt vé %s đã thanh toán thành công.\nSố tiền: %s.\nVé điện tử đã được tạo trong hệ thống.\n\nCảm ơn bạn đã sử dụng Cinema Hub.",
		fullName, bookingCode, totalAmount,
	)

	return s.afterCommit(ctx, func() {
		if s.mailTemplates != nil {
			htmlBody := s.mailTemplates.RenderBookingSuccess(fullName, bookingCode, movieTitle, cinemaName, roomName, showtimeText, seatCodes, totalAmount)
			if err := s.mailSvc.SendHTMLEmail(toEmail, subject, htmlBody, plainBody); err != nil {
				s.log.Warn("Failed to enqueue booking success email", "booking_code", bookingCode, "error", err)
			}
			return
		}
		if err := s.mailSvc.SendEmail(toEmail, "Thanh toán thành công - "+bookingCode, plainBody); err != nil {
			s.log.Warn("Failed to enqueue booking success email", "booking_code", bookingCode, "error", err)
		}
	})
}

func (s *Service) getOrCreateLoyaltyConfigTx(ctx context.Context) (LoyaltyConfigRecord, error) {
	cfg, err := s.repo.FindLoyaltyConfig(ctx)
	if err != nil {
		return LoyaltyConfigRecord{}, err
	}
	if cfg != nil {
		return *cfg, nil
	}
	def := DefaultLoyaltyConfig()
	if err := s.repo.InsertDefaultLoyaltyConfig(ctx, def, s.currentTime()); err != nil {
		return LoyaltyConfigRecord{}, err
	}
	return def, nil
}

func (s *Service) getOrCreateLoyaltyProfileTx(ctx context.Context, userID int64) (*LoyaltyProfileRecord, error) {
	profile, err := s.repo.LockLoyaltyProfile(ctx, userID)
	if err != nil {
		return nil, err
	}
	if profile != nil {
		return profile, nil
	}
	now := s.currentTime()
	fresh := LoyaltyProfileRecord{
		UserID:        userID,
		CurrentPoints: 0,
		TotalEarned:   0,
		TotalSpend:    0,
		TotalTickets:  0,
		Tier:          domain.LoyaltyTierBronze,
		UpdatedAt:     &now,
	}
	if err := s.repo.InsertLoyaltyProfile(ctx, fresh); err != nil {
		if !isMySQLDuplicateKey(err) {
			return nil, err
		}
		return s.repo.LockLoyaltyProfile(ctx, userID)
	}
	return &fresh, nil
}

func (s *Service) mapBookingsBatch(ctx context.Context, bookings []BookingRecord) ([]BookingResponse, error) {
	if len(bookings) == 0 {
		return []BookingResponse{}, nil
	}
	ids := make([]int64, len(bookings))
	for i, b := range bookings {
		ids[i] = b.ID
	}
	details, err := s.repo.FindBookingDetailsByBookingIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	tickets, err := s.repo.FindTicketsByBookingIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	concessions, err := s.repo.FindBookingConcessionsByBookingIDs(ctx, ids)
	if err != nil {
		return nil, err
	}

	detailsByBooking := make(map[int64][]BookingDetailRecord, len(bookings))
	for _, d := range details {
		detailsByBooking[d.BookingID] = append(detailsByBooking[d.BookingID], d)
	}
	ticketsByBooking := make(map[int64][]TicketRecord, len(bookings))
	for _, t := range tickets {
		ticketsByBooking[t.BookingID] = append(ticketsByBooking[t.BookingID], t)
	}
	concessionsByBooking := make(map[int64][]BookingConcessionRecord, len(bookings))
	for _, c := range concessions {
		concessionsByBooking[c.BookingID] = append(concessionsByBooking[c.BookingID], c)
	}

	now := s.currentTime()
	out := make([]BookingResponse, 0, len(bookings))
	for _, b := range bookings {
		out = append(out, s.mapBookingResponse(
			b,
			detailsByBooking[b.ID],
			ticketsByBooking[b.ID],
			concessionsByBooking[b.ID],
			now,
		))
	}
	return out, nil
}

func (s *Service) mapBookingResponse(
	b BookingRecord,
	details []BookingDetailRecord,
	ticketList []TicketRecord,
	concessionList []BookingConcessionRecord,
	now time.Time,
) BookingResponse {
	movieTitle := "N/A"
	if b.MovieTitle != nil {
		movieTitle = *b.MovieTitle
	}
	var (
		refundDeadlinePtr *string
		refundable        bool
	)
	if b.ShowtimeStartTime != nil {
		deadline := b.ShowtimeStartTime.Add(-RefundWindow)
		formatted := httpx.FormatTimestamp(deadline)
		refundDeadlinePtr = &formatted
		refundable = b.Status == domain.BookingStatusPaid &&
			now.Before(deadline) &&
			!hasUsedOrCheckedInTicket(ticketList)
	}

	tickets := make([]TicketResponse, 0, len(ticketList))
	for _, t := range ticketList {
		tickets = append(tickets, TicketResponse{
			ID:              t.ID,
			BookingDetailID: t.BookingDetailID,
			TicketCode:      t.TicketCode,
			QRToken:         t.QRToken,
			QRURL:           t.QRURL,
			Status:          t.Status,
			CheckedIn:       t.CheckedIn,
			CheckedInAt:     formatTimePtr(t.CheckedInAt),
			CreatedAt:       formatTimePtr(t.CreatedAt),
		})
	}

	combos := make([]BookingComboItemResponse, 0, len(concessionList))
	for _, c := range concessionList {
		combos = append(combos, BookingComboItemResponse{
			ComboID:   c.ConcessionID,
			ComboName: c.ComboName,
			Quantity:  c.Quantity,
			Price:     c.UnitPrice,
		})
	}

	return BookingResponse{
		ID:                b.ID,
		BookingCode:       b.BookingCode,
		UserID:            b.UserID,
		ShowtimeID:        b.ShowtimeID,
		SubtotalTicket:    b.SubtotalTicket,
		SubtotalFood:      b.SubtotalFood,
		DiscountAmount:    b.DiscountAmount,
		FinalAmount:       b.FinalAmount,
		Status:            b.Status,
		ExpiresAt:         httpx.FormatTimestamp(b.ExpiresAt),
		CreatedAt:         formatTimePtr(b.CreatedAt),
		MovieID:           b.MovieID,
		MovieTitle:        movieTitle,
		MoviePoster:       b.MoviePoster,
		SeatCodes:         joinSeatCodes(details),
		TotalSeats:        len(details),
		UserFullName:      b.UserFullName,
		UserEmail:         b.UserEmail,
		CinemaID:          b.CinemaID,
		CinemaName:        b.CinemaName,
		RoomID:            b.RoomID,
		RoomName:          b.RoomName,
		ShowtimeStartTime: formatTimePtr(b.ShowtimeStartTime),
		Refundable:        refundable,
		RefundDeadline:    refundDeadlinePtr,
		Tickets:           tickets,
		Combos:            combos,
		PointsUsed:        b.PointsUsed,
		PointsDiscount:    b.PointsDiscount,
	}
}

func mapNotificationResponse(n NotificationRecord) NotificationResponse {
	return NotificationResponse{
		ID:        n.ID,
		UserID:    n.UserID,
		Title:     n.Title,
		Message:   n.Message,
		Type:      n.Type,
		Metadata:  n.Metadata,
		IsRead:    n.IsRead,
		CreatedAt: formatTimePtr(n.CreatedAt),
	}
}

// ResubmitRefundRequest updates bank payout details and resets a REJECTED refund request back to PENDING.
func (s *Service) ResubmitRefundRequest(ctx context.Context, bookingID, userID int64, input RefundSubmitRequest) (*RefundRequestResponse, error) {
	trimmedReason := strings.TrimSpace(input.Reason)
	if trimmedReason == "" {
		return nil, domain.NewBusinessException("Vui lòng nhập lý do yêu cầu hoàn tiền")
	}
	if err := validateRefundBankInfo(input); err != nil {
		return nil, err
	}

	var response *RefundRequestResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		// Global refund lock order: refund_requests -> bookings (prevents AB-BA deadlock with ApproveRefundRequest).
		if locker, ok := s.repo.(refundRequestLocker); ok {
			if _, _, err := locker.LockRefundRequestForResubmit(txCtx, bookingID); err != nil {
				return err
			}
		}
		b, err := s.repo.LockBookingByID(txCtx, bookingID)
		if err != nil {
			return err
		}
		if b == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Không tìm thấy đơn đặt vé: %d", bookingID))
		}
		if b.UserID == nil || *b.UserID != userID {
			return domain.NewForbiddenException("Bạn không có quyền cập nhật yêu cầu hoàn tiền cho đơn này")
		}
		now := s.currentTime()
		if _, err := s.validateRefundEligibilityTx(txCtx, b, now); err != nil {
			return err
		}

		latest, err := s.repo.FindLatestRefundRequestByBookingID(txCtx, bookingID)
		if err != nil {
			return err
		}
		if latest == nil {
			return domain.NewResourceNotFoundException("Chưa có yêu cầu hoàn tiền nào cho đơn đặt vé này")
		}
		if latest.Status != domain.RefundRequestStatusRejected {
			return domain.NewConflictException("Chỉ có thể chỉnh sửa và gửi lại yêu cầu hoàn tiền đã bị từ chối")
		}

		latest.Reason = trimmedReason
		latest.Status = domain.RefundRequestStatusPending
		latest.BankBIN = normalizeOptionalStrPtr(input.BankBIN)
		latest.BankName = normalizeOptionalStrPtr(input.BankName)
		latest.BankShortName = normalizeOptionalStrPtr(input.BankShortName)
		latest.BankLogoURL = normalizeOptionalStrPtr(input.BankLogoURL)
		latest.BankAccountNo = normalizeOptionalStrPtr(input.BankAccountNo)
		latest.BankAccountName = normalizeOptionalStrPtr(input.BankAccountName)
		latest.ProofPublicID = nil
		latest.ProofFormat = nil
		latest.ProofUploadedAt = nil
		latest.AdminNote = nil
		latest.RejectionReasonCode = nil
		latest.ReviewedByID = nil
		latest.ReviewedByName = nil
		latest.ReviewedAt = nil
		latest.UpdatedAt = &now

		if err := s.repo.UpdateRefundRequestForResubmit(txCtx, latest); err != nil {
			return err
		}

		s.CreateNotificationSafe(
			txCtx,
			userID,
			"Đã gửi lại yêu cầu hoàn tiền #"+b.BookingCode,
			"Thông tin ngân hàng mới đã được cập nhật và gửi lại cho Quản trị viên xét duyệt.",
			domain.NotificationTypeBooking,
			map[string]any{
				"bookingId":       b.ID,
				"bookingCode":     b.BookingCode,
				"refundRequestId": latest.ID,
			},
		)

		mapped := mapRefundRequestResponse(*latest)
		response = &mapped
		return nil
	})
	if err != nil {
		return nil, err
	}
	return response, nil
}

func mapRefundRequestResponse(r RefundRequestRecord) RefundRequestResponse {
	hasProof := r.ProofPublicID != nil && strings.TrimSpace(*r.ProofPublicID) != ""
	return RefundRequestResponse{
		ID:                  r.ID,
		BookingID:           r.BookingID,
		BookingCode:         r.BookingCode,
		MovieTitle:          r.MovieTitle,
		ShowtimeStartTime:   formatTimePtr(r.ShowtimeStartTime),
		UserID:              r.UserID,
		UserFullName:        r.UserFullName,
		UserEmail:           r.UserEmail,
		PaymentID:           r.PaymentID,
		Amount:              r.Amount,
		Reason:              r.Reason,
		Status:              r.Status,
		AdminNote:           r.AdminNote,
		ReviewedByID:        r.ReviewedByID,
		ReviewedByName:      r.ReviewedByName,
		ReviewedAt:          formatTimePtr(r.ReviewedAt),
		CreatedAt:           httpx.FormatTimestamp(r.CreatedAt),
		BankBIN:             r.BankBIN,
		BankName:            r.BankName,
		BankShortName:       r.BankShortName,
		BankLogoURL:         r.BankLogoURL,
		BankAccountNo:       r.BankAccountNo,
		BankAccountName:     r.BankAccountName,
		HasProof:            hasProof,
		ProofUploadedAt:     formatTimePtr(r.ProofUploadedAt),
		RejectionReasonCode: r.RejectionReasonCode,
		UpdatedAt:           formatTimePtr(r.UpdatedAt),
	}
}

func (s *Service) buildTicketQRURL(ticketCode, qrToken string) string {
	if s.ticketQRCheckinURL == "" {
		return ticketCode
	}
	parsed, err := url.Parse(s.ticketQRCheckinURL)
	if err != nil {
		return ticketCode
	}
	q := parsed.Query()
	q.Set("ticketCode", ticketCode)
	q.Set("qrToken", qrToken)
	parsed.RawQuery = q.Encode()
	return parsed.String()
}

func appendPaymentAuditJSON(raw *string, message string, at time.Time) (string, error) {
	entry := map[string]any{
		"message": message,
		"at":      httpx.FormatTimestamp(at),
	}
	var root map[string]any
	if raw == nil || strings.TrimSpace(*raw) == "" {
		root = map[string]any{
			"audit": []any{entry},
		}
	} else {
		var parsed any
		if err := json.Unmarshal([]byte(*raw), &parsed); err != nil {
			root = map[string]any{
				"previousRawResponse": *raw,
				"audit":               []any{entry},
			}
		} else if obj, ok := parsed.(map[string]any); ok {
			root = obj
			existing, ok := root["audit"].([]any)
			if !ok {
				existing = []any{}
			}
			root["audit"] = append(existing, entry)
		} else {
			root = map[string]any{
				"previousRawResponse": parsed,
				"audit":               []any{entry},
			}
		}
	}
	encoded, err := json.Marshal(root)
	if err != nil {
		return "", domain.NewBusinessException("Cannot append payment audit info")
	}
	return string(encoded), nil
}

func hasUsedOrCheckedInTicket(tickets []TicketRecord) bool {
	for _, t := range tickets {
		if t.Status == domain.TicketStatusUsed || (t.CheckedIn != nil && *t.CheckedIn) {
			return true
		}
	}
	return false
}

func uniqueShowtimeSeatIDs(details []BookingDetailRecord) []int64 {
	seen := make(map[int64]struct{}, len(details))
	ids := make([]int64, 0, len(details))
	for _, d := range details {
		if d.ShowtimeSeatID <= 0 {
			continue
		}
		if _, dup := seen[d.ShowtimeSeatID]; dup {
			continue
		}
		seen[d.ShowtimeSeatID] = struct{}{}
		ids = append(ids, d.ShowtimeSeatID)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

func joinSeatCodes(details []BookingDetailRecord) string {
	parts := make([]string, 0, len(details))
	for _, d := range details {
		if d.SeatRow == "" && d.SeatNumber == 0 {
			continue
		}
		parts = append(parts, d.SeatRow+strconv.Itoa(d.SeatNumber))
	}
	return strings.Join(parts, ", ")
}

func generateBookingCode() (string, error) {
	var b [6]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("generate booking code: %w", err)
	}
	return strings.ToUpper(hex.EncodeToString(b[:])), nil
}

func generateUUIDv4() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("generate uuid: %w", err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

func isMySQLDuplicateKey(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}

func formatTimePtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := httpx.FormatTimestamp(*t)
	return &s
}

func strPtr(s string) *string {
	v := s
	return &v
}
