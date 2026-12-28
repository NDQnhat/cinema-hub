package booking

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"math"
	"strings"
	"sync"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/config"
	"cinema-hub-backend-go/internal/database"
	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/mail"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/go-sql-driver/mysql"
)

// fakeRepo implements Repository in memory for deterministic Wave 4 lifecycle & rollback testing.
type fakeRepo struct {
	mu sync.Mutex

	users        map[int64]*UserRecord
	showtimes    map[int64]*ShowtimeRecord
	rooms        map[int64]*RoomRecord
	roomSeats    map[int64][]SeatRecord
	surcharges   map[priceKey]int64
	ssRows       map[int64]*ShowtimeSeatRecord
	nextSSID     int64
	insertSSErr  error
	insertBkErr  error
	deleteBkErr  error
	lockBkErr    error
	bookings     map[int64]*BookingRecord
	nextBkID     int64
	details      map[int64]*BookingDetailRecord
	nextDetailID int64
	tickets      map[int64]*TicketRecord
	nextTicketID int64
	payments     map[int64]*PaymentRecord
	promoUsages  []PromotionUsageRecord
	promoCounts  map[int64]int
	promoVers    map[int64]int
	concessions  map[int64]*ConcessionStockRecord
	bkCombos     []BookingConcessionRecord
	loyaltyCfg   *LoyaltyConfigRecord
	loyaltyProfs map[int64]*LoyaltyProfileRecord
	pointLogs    []PointLogRecord
	refundReqs   map[int64]*RefundRequestRecord
	nextRefundID int64
	notifs       map[int64]*NotificationRecord
	nextNotifID  int64
	lockOrder    []string
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		users:        make(map[int64]*UserRecord),
		showtimes:    make(map[int64]*ShowtimeRecord),
		rooms:        make(map[int64]*RoomRecord),
		roomSeats:    make(map[int64][]SeatRecord),
		surcharges:   make(map[priceKey]int64),
		ssRows:       make(map[int64]*ShowtimeSeatRecord),
		nextSSID:     100,
		bookings:     make(map[int64]*BookingRecord),
		nextBkID:     1,
		details:      make(map[int64]*BookingDetailRecord),
		nextDetailID: 1,
		tickets:      make(map[int64]*TicketRecord),
		nextTicketID: 1,
		payments:     make(map[int64]*PaymentRecord),
		promoCounts:  make(map[int64]int),
		promoVers:    make(map[int64]int),
		concessions:  make(map[int64]*ConcessionStockRecord),
		loyaltyProfs: make(map[int64]*LoyaltyProfileRecord),
		refundReqs:   make(map[int64]*RefundRequestRecord),
		nextRefundID: 1,
		notifs:       make(map[int64]*NotificationRecord),
		nextNotifID:  1,
	}
}

func (f *fakeRepo) FindUserByID(_ context.Context, id int64) (*UserRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	u := f.users[id]
	if u == nil {
		return nil, nil
	}
	cp := *u
	return &cp, nil
}

func (f *fakeRepo) FindShowtimeWithDetails(_ context.Context, id int64) (*ShowtimeRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	st := f.showtimes[id]
	if st == nil {
		return nil, nil
	}
	cp := *st
	return &cp, nil
}

func (f *fakeRepo) LockActiveRoom(_ context.Context, roomID int64) (*RoomRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	rm := f.rooms[roomID]
	if rm == nil {
		return nil, nil
	}
	cp := *rm
	return &cp, nil
}

func (f *fakeRepo) ListActiveRoomSeats(_ context.Context, roomID int64) ([]SeatRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []SeatRecord
	for _, s := range f.roomSeats[roomID] {
		if !s.IsDeleted && (s.IsActive == nil || *s.IsActive) {
			out = append(out, s)
		}
	}
	return out, nil
}

func (f *fakeRepo) FindPriceSurcharge(_ context.Context, dayType domain.PriceDayType, timeSlot domain.TimeSlot, seatTypeID int64, hallTypeDB string) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.surcharges[priceKey{dayType: dayType, timeSlot: timeSlot, seatTypeID: seatTypeID, hallTypeDB: hallTypeDB}], nil
}

func (f *fakeRepo) FindShowtimeSeatsWithDetails(_ context.Context, showtimeID int64) ([]ShowtimeSeatRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []ShowtimeSeatRecord
	for _, ss := range f.ssRows {
		if ss.ShowtimeID == showtimeID {
			out = append(out, *ss)
		}
	}
	return out, nil
}

func (f *fakeRepo) InsertShowtimeSeats(_ context.Context, rows []NewShowtimeSeat) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.insertSSErr != nil {
		err := f.insertSSErr
		f.insertSSErr = nil
		return err
	}
	active := true
	for _, row := range rows {
		f.nextSSID++
		rec := &ShowtimeSeatRecord{
			ID:           f.nextSSID,
			ShowtimeID:   row.ShowtimeID,
			SeatID:       row.SeatID,
			Status:       row.Status,
			Price:        row.Price,
			HasSeat:      true,
			SeatIsActive: &active,
		}
		for _, seats := range f.roomSeats {
			for _, s := range seats {
				if s.ID == row.SeatID {
					rec.SeatRoomID = s.RoomID
					rec.SeatRow = s.Row
					rec.SeatNumber = s.SeatNumber
					rec.SeatTypeID = s.SeatTypeID
					rec.SeatTypeName = s.SeatType
					rec.SeatExtra = s.ExtraPrice
					rec.SeatIsActive = s.IsActive
					rec.SeatIsDeleted = s.IsDeleted
				}
			}
		}
		f.ssRows[rec.ID] = rec
	}
	return nil
}

func (f *fakeRepo) LockShowtimeSeatsBySeatIDs(_ context.Context, showtimeID int64, seatIDs []int64) ([]ShowtimeSeatRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	want := make(map[int64]bool)
	for _, id := range seatIDs {
		want[id] = true
	}
	var out []ShowtimeSeatRecord
	for _, ss := range f.ssRows {
		if ss.ShowtimeID == showtimeID && want[ss.SeatID] {
			out = append(out, *ss)
		}
	}
	return out, nil
}

func (f *fakeRepo) LockShowtimeSeatsByIDs(_ context.Context, ids []int64) ([]ShowtimeSeatRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []ShowtimeSeatRecord
	for _, id := range ids {
		if ss := f.ssRows[id]; ss != nil {
			out = append(out, *ss)
		}
	}
	return out, nil
}

func (f *fakeRepo) LockExpiredHeldSeats(_ context.Context, now time.Time) ([]ShowtimeSeatRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []ShowtimeSeatRecord
	for _, ss := range f.ssRows {
		if ss.Status == domain.ShowtimeSeatStatusHeld && ss.HeldUntil != nil && ss.HeldUntil.Before(now) {
			out = append(out, *ss)
		}
	}
	return out, nil
}

func (f *fakeRepo) UpdateShowtimeSeats(_ context.Context, seats []ShowtimeSeatRecord) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, s := range seats {
		if cur := f.ssRows[s.ID]; cur != nil {
			cur.Status = s.Status
			cur.Price = s.Price
			cur.HeldBy = s.HeldBy
			cur.HeldUntil = s.HeldUntil
			cur.BookedAt = s.BookedAt
		}
	}
	return nil
}

func (f *fakeRepo) ReleaseSeatsByIDs(_ context.Context, ids []int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, id := range ids {
		if cur := f.ssRows[id]; cur != nil {
			cur.Status = domain.ShowtimeSeatStatusAvailable
			cur.BookedAt = nil
			cur.HeldBy = nil
			cur.HeldUntil = nil
		}
	}
	return nil
}

func (f *fakeRepo) MarkSeatsBookedByIDs(_ context.Context, ids []int64, bookedAt time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, id := range ids {
		if cur := f.ssRows[id]; cur != nil {
			cur.Status = domain.ShowtimeSeatStatusBooked
			t := bookedAt
			cur.BookedAt = &t
			cur.HeldBy = nil
			cur.HeldUntil = nil
		}
	}
	return nil
}

func (f *fakeRepo) InsertBooking(_ context.Context, b *BookingRecord) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.insertBkErr != nil {
		return 0, f.insertBkErr
	}
	id := f.nextBkID
	f.nextBkID++
	cp := *b
	cp.ID = id
	f.bookings[id] = &cp
	return id, nil
}

func (f *fakeRepo) UpdateBookingStatus(_ context.Context, id int64, status domain.BookingStatus) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if b := f.bookings[id]; b != nil {
		b.Status = status
	}
	return nil
}

func (f *fakeRepo) UpdateBookingPoints(_ context.Context, id int64, pointsUsed int, pointsDiscount int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if b := f.bookings[id]; b != nil {
		b.PointsUsed = pointsUsed
		b.PointsDiscount = pointsDiscount
	}
	return nil
}

func (f *fakeRepo) DeleteBookingByID(_ context.Context, id int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.deleteBkErr != nil {
		return f.deleteBkErr
	}
	delete(f.bookings, id)
	return nil
}

func (f *fakeRepo) LockBookingByID(_ context.Context, id int64) (*BookingRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lockOrder = append(f.lockOrder, "booking")
	if f.lockBkErr != nil && id == 999 {
		return nil, f.lockBkErr
	}
	b := f.bookings[id]
	if b == nil {
		return nil, nil
	}
	cp := *b
	return &cp, nil
}

func (f *fakeRepo) FindBookingByIDWithDetails(ctx context.Context, id int64) (*BookingRecord, error) {
	return f.LockBookingByID(ctx, id)
}

func (f *fakeRepo) FindAllBookingsWithDetails(_ context.Context) ([]BookingRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []BookingRecord
	for _, b := range f.bookings {
		out = append(out, *b)
	}
	return out, nil
}

func (f *fakeRepo) FindBookingsByUserIDWithDetails(_ context.Context, userID int64) ([]BookingRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []BookingRecord
	for _, b := range f.bookings {
		if b.UserID != nil && *b.UserID == userID {
			out = append(out, *b)
		}
	}
	return out, nil
}

func (f *fakeRepo) FindExpiredBookingIDs(_ context.Context, now time.Time) ([]int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var ids []int64
	for _, b := range f.bookings {
		if (b.Status == domain.BookingStatusPending || b.Status == domain.BookingStatusConfirmed) && b.ExpiresAt.Before(now) {
			ids = append(ids, b.ID)
		}
	}
	return ids, nil
}

func (f *fakeRepo) FindUpcomingPaidBookings(_ context.Context, start, end time.Time) ([]UpcomingBookingRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []UpcomingBookingRecord
	for _, b := range f.bookings {
		if b.Status != domain.BookingStatusPaid || b.ShowtimeStartTime == nil {
			continue
		}
		if !b.ShowtimeStartTime.Before(start) && !b.ShowtimeStartTime.After(end) {
			out = append(out, UpcomingBookingRecord{
				BookingID:   b.ID,
				BookingCode: b.BookingCode,
				UserID:      b.UserID,
				StartTime:   b.ShowtimeStartTime,
				MovieTitle:  b.MovieTitle,
				RoomName:    b.RoomName,
				CinemaName:  b.CinemaName,
			})
		}
	}
	return out, nil
}

func (f *fakeRepo) InsertBookingDetail(_ context.Context, d *BookingDetailRecord) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	id := f.nextDetailID
	f.nextDetailID++
	cp := *d
	cp.ID = id
	f.details[id] = &cp
	return id, nil
}

func (f *fakeRepo) FindBookingDetailsByBookingID(_ context.Context, bookingID int64) ([]BookingDetailRecord, error) {
	return f.FindBookingDetailsByBookingIDs(context.Background(), []int64{bookingID})
}

func (f *fakeRepo) FindBookingDetailsByBookingIDs(_ context.Context, bookingIDs []int64) ([]BookingDetailRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	want := make(map[int64]bool)
	for _, id := range bookingIDs {
		want[id] = true
	}
	var out []BookingDetailRecord
	for _, d := range f.details {
		if want[d.BookingID] {
			out = append(out, *d)
		}
	}
	return out, nil
}

func (f *fakeRepo) DeleteBookingDetailsByBookingID(_ context.Context, bookingID int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for id, d := range f.details {
		if d.BookingID == bookingID {
			delete(f.details, id)
		}
	}
	return nil
}

func (f *fakeRepo) ExistsActiveBookingForSeatExcl(_ context.Context, showtimeSeatID, excludeBookingID int64, now time.Time) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, d := range f.details {
		if d.ShowtimeSeatID != showtimeSeatID || d.BookingID == excludeBookingID {
			continue
		}
		if b := f.bookings[d.BookingID]; b != nil {
			switch b.Status {
			case domain.BookingStatusPaid, domain.BookingStatusCheckedIn, domain.BookingStatusCompleted:
				return true, nil
			case domain.BookingStatusPending, domain.BookingStatusConfirmed:
				if b.ExpiresAt.IsZero() || b.ExpiresAt.After(now) {
					return true, nil
				}
			}
		}
	}
	return false, nil
}

func (f *fakeRepo) FindTicketsByBookingID(_ context.Context, bookingID int64) ([]TicketRecord, error) {
	return f.FindTicketsByBookingIDs(context.Background(), []int64{bookingID})
}

func (f *fakeRepo) FindTicketsByBookingIDs(_ context.Context, bookingIDs []int64) ([]TicketRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	want := make(map[int64]bool)
	for _, id := range bookingIDs {
		want[id] = true
	}
	var out []TicketRecord
	for _, tk := range f.tickets {
		if tk.BookingDetailID != nil {
			if d := f.details[*tk.BookingDetailID]; d != nil && want[d.BookingID] {
				out = append(out, *tk)
			}
		}
	}
	return out, nil
}

func (f *fakeRepo) ExistsTicketByBookingDetailID(_ context.Context, bookingDetailID int64) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, tk := range f.tickets {
		if tk.BookingDetailID != nil && *tk.BookingDetailID == bookingDetailID {
			return true, nil
		}
	}
	return false, nil
}

func (f *fakeRepo) InsertTicket(_ context.Context, t *TicketRecord) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	id := f.nextTicketID
	f.nextTicketID++
	cp := *t
	cp.ID = id
	f.tickets[id] = &cp
	return id, nil
}

func (f *fakeRepo) UpdateTicketStatus(_ context.Context, id int64, status domain.TicketStatus) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if tk := f.tickets[id]; tk != nil {
		tk.Status = status
	}
	return nil
}

func (f *fakeRepo) FindPaymentsByBookingID(_ context.Context, bookingID int64) ([]PaymentRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []PaymentRecord
	for _, p := range f.payments {
		if p.BookingID == bookingID {
			out = append(out, *p)
		}
	}
	return out, nil
}

func (f *fakeRepo) FindPaymentBookingID(_ context.Context, id int64) (*int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p := f.payments[id]
	if p == nil {
		return nil, nil
	}
	bid := p.BookingID
	return &bid, nil
}

func (f *fakeRepo) LockPaymentByID(_ context.Context, id int64) (*PaymentRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lockOrder = append(f.lockOrder, "payment")
	p := f.payments[id]
	if p == nil {
		return nil, nil
	}
	cp := *p
	return &cp, nil
}

func (f *fakeRepo) UpdatePayment(_ context.Context, p *PaymentRecord) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if cur := f.payments[p.ID]; cur != nil {
		*cur = *p
	}
	return nil
}

func (f *fakeRepo) FindPromotionUsagesByBookingID(_ context.Context, bookingID int64) ([]PromotionUsageRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []PromotionUsageRecord
	for _, u := range f.promoUsages {
		if u.BookingID == bookingID {
			out = append(out, u)
		}
	}
	return out, nil
}

func (f *fakeRepo) DecrementPromotionUsedCount(_ context.Context, promotionID int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.promoCounts[promotionID] > 0 {
		f.promoCounts[promotionID]--
	}
	f.promoVers[promotionID]++
	return nil
}

func (f *fakeRepo) DeletePromotionUsagesByBookingID(_ context.Context, bookingID int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	var keep []PromotionUsageRecord
	for _, u := range f.promoUsages {
		if u.BookingID != bookingID {
			keep = append(keep, u)
		}
	}
	f.promoUsages = keep
	return nil
}

func (f *fakeRepo) FindBookingConcessionsByBookingID(_ context.Context, bookingID int64) ([]BookingConcessionRecord, error) {
	return f.FindBookingConcessionsByBookingIDs(context.Background(), []int64{bookingID})
}

func (f *fakeRepo) FindBookingConcessionsByBookingIDs(_ context.Context, bookingIDs []int64) ([]BookingConcessionRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	want := make(map[int64]bool)
	for _, id := range bookingIDs {
		want[id] = true
	}
	var out []BookingConcessionRecord
	for _, bc := range f.bkCombos {
		if want[bc.BookingID] {
			out = append(out, bc)
		}
	}
	return out, nil
}

func (f *fakeRepo) LockConcessionsByIDs(_ context.Context, ids []int64) ([]ConcessionStockRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []ConcessionStockRecord
	for _, id := range ids {
		if c := f.concessions[id]; c != nil {
			out = append(out, *c)
		}
	}
	return out, nil
}

func (f *fakeRepo) IncrementConcessionStock(_ context.Context, id int64, qty int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if c := f.concessions[id]; c != nil {
		c.Stock += qty
	}
	return nil
}

func (f *fakeRepo) DeleteBookingConcessionsByBookingID(_ context.Context, bookingID int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	var keep []BookingConcessionRecord
	for _, bc := range f.bkCombos {
		if bc.BookingID != bookingID {
			keep = append(keep, bc)
		}
	}
	f.bkCombos = keep
	return nil
}

func (f *fakeRepo) FindLoyaltyConfig(_ context.Context) (*LoyaltyConfigRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.loyaltyCfg == nil {
		return nil, nil
	}
	cp := *f.loyaltyCfg
	return &cp, nil
}

func (f *fakeRepo) InsertDefaultLoyaltyConfig(_ context.Context, cfg LoyaltyConfigRecord, _ time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	cp := cfg
	f.loyaltyCfg = &cp
	return nil
}

func (f *fakeRepo) LockLoyaltyProfile(_ context.Context, userID int64) (*LoyaltyProfileRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p := f.loyaltyProfs[userID]
	if p == nil {
		return nil, nil
	}
	cp := *p
	return &cp, nil
}

func (f *fakeRepo) InsertLoyaltyProfile(_ context.Context, p LoyaltyProfileRecord) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	cp := p
	f.loyaltyProfs[p.UserID] = &cp
	return nil
}

func (f *fakeRepo) UpdateLoyaltyProfile(_ context.Context, p LoyaltyProfileRecord) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	cp := p
	f.loyaltyProfs[p.UserID] = &cp
	return nil
}

func (f *fakeRepo) ExistsPointLogByBookingAndAction(_ context.Context, bookingID int64, action domain.PointActionType) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, pl := range f.pointLogs {
		if pl.BookingID != nil && *pl.BookingID == bookingID && pl.ActionType == action {
			return true, nil
		}
	}
	return false, nil
}

func (f *fakeRepo) SumPointLogsByBookingAndAction(_ context.Context, bookingID int64, action domain.PointActionType) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	sum := 0
	for _, pl := range f.pointLogs {
		if pl.BookingID != nil && *pl.BookingID == bookingID && pl.ActionType == action {
			sum += pl.ChangeAmount
		}
	}
	return sum, nil
}

func (f *fakeRepo) InsertPointLog(_ context.Context, entry PointLogRecord) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.pointLogs = append(f.pointLogs, entry)
	return nil
}

func (f *fakeRepo) ExistsActiveRefundRequest(_ context.Context, bookingID int64) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, rr := range f.refundReqs {
		if rr.BookingID != nil && *rr.BookingID == bookingID &&
			(rr.Status == domain.RefundRequestStatusPending || rr.Status == domain.RefundRequestStatusApproved) {
			return true, nil
		}
	}
	return false, nil
}

func (f *fakeRepo) InsertRefundRequest(_ context.Context, req *RefundRequestRecord) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	id := f.nextRefundID
	f.nextRefundID++
	cp := *req
	cp.ID = id
	f.refundReqs[id] = &cp
	return id, nil
}

func (f *fakeRepo) UpdateRefundRequestForResubmit(_ context.Context, req *RefundRequestRecord) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	cp := *req
	f.refundReqs[req.ID] = &cp
	return nil
}

func (f *fakeRepo) FindLatestRefundRequestByBookingID(_ context.Context, bookingID int64) (*RefundRequestRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var latest *RefundRequestRecord
	for _, rr := range f.refundReqs {
		if rr.BookingID != nil && *rr.BookingID == bookingID {
			if latest == nil || rr.CreatedAt.After(latest.CreatedAt) || rr.ID > latest.ID {
				cp := *rr
				latest = &cp
			}
		}
	}
	return latest, nil
}

func (f *fakeRepo) InsertNotification(_ context.Context, n *NotificationRecord) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	id := f.nextNotifID
	f.nextNotifID++
	cp := *n
	cp.ID = id
	isRead := false
	cp.IsRead = &isRead
	f.notifs[id] = &cp
	return id, nil
}

func (f *fakeRepo) FindNotificationByID(_ context.Context, id int64) (*NotificationRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := f.notifs[id]
	if n == nil {
		return nil, nil
	}
	cp := *n
	return &cp, nil
}

func (f *fakeRepo) ListNotificationsByUserID(_ context.Context, userID int64, limit, offset int) ([]NotificationRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var all []NotificationRecord
	for _, n := range f.notifs {
		if n.UserID != nil && *n.UserID == userID {
			all = append(all, *n)
		}
	}
	if offset >= len(all) {
		return []NotificationRecord{}, nil
	}
	end := min(offset+limit, len(all))
	return all[offset:end], nil
}

func (f *fakeRepo) CountUnreadNotifications(_ context.Context, userID int64) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var cnt int64
	for _, n := range f.notifs {
		if n.UserID != nil && *n.UserID == userID && (n.IsRead == nil || !*n.IsRead) {
			cnt++
		}
	}
	return cnt, nil
}

func (f *fakeRepo) MarkNotificationRead(_ context.Context, id int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if n := f.notifs[id]; n != nil {
		t := true
		n.IsRead = &t
	}
	return nil
}

func (f *fakeRepo) MarkAllNotificationsRead(_ context.Context, userID int64) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var affected int64
	for _, n := range f.notifs {
		if n.UserID != nil && *n.UserID == userID && (n.IsRead == nil || !*n.IsRead) {
			t := true
			n.IsRead = &t
			affected++
		}
	}
	return affected, nil
}

func (f *fakeRepo) DeleteNotification(_ context.Context, id int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.notifs, id)
	return nil
}

func (f *fakeRepo) ExistsReminderForBooking(_ context.Context, userID, bookingID int64) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	needle := `"bookingId":` + strings.TrimSpace(intToStr(bookingID))
	for _, n := range f.notifs {
		if n.UserID == nil || *n.UserID != userID || n.Type != domain.NotificationTypeReminder || n.Metadata == nil {
			continue
		}
		meta := *n.Metadata
		idx := strings.Index(meta, needle)
		if idx < 0 {
			continue
		}
		after := idx + len(needle)
		// Exact delimiter boundary check mirroring JSON_EXTRACT('$.bookingId').
		if after == len(meta) || meta[after] == ',' || meta[after] == '}' {
			return true, nil
		}
	}
	return false, nil
}

func intToStr(v int64) string {
	if v == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[i:])
}

type spyMailSender struct {
	mu   sync.Mutex
	msgs []mail.Message
}

func (s *spyMailSender) Send(_ context.Context, msg mail.Message) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.msgs = append(s.msgs, msg)
	return nil
}

func (s *spyMailSender) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.msgs)
}

func newTestService(t *testing.T, repo *fakeRepo, now time.Time) (*Service, sqlmock.Sqlmock, *SeatEventHub, *spyMailSender, *mail.Service) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	silent := slog.New(slog.NewTextHandler(io.Discard, nil))
	hub := NewSeatEventHub(silent)
	t.Cleanup(hub.Close)

	spy := &spyMailSender{}
	cfg := &config.Config{
		MailUserName:    "noreply@cinema.vn",
		MailAppPassword: "app-password-test",
		MailFromName:    "Cinema Hub",
	}
	mailSvc := mail.NewService(cfg, silent, mail.WithSMTPSender(spy), mail.WithWorkerCount(1))
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = mailSvc.Close(ctx)
	})

	svc := NewService(
		db,
		repo,
		hub,
		silent,
		WithNow(func() time.Time { return now }),
		WithMailService(mailSvc),
		WithMailTemplates(mail.NewTemplateRenderer("Cinema Hub", "support@cinema.vn")),
		WithTicketQRCheckinURL("http://localhost:8080/api/v1/staff/checkin"),
	)
	return svc, mock, hub, spy, mailSvc
}

func seedShowtimeAndSeats(repo *fakeRepo, now time.Time) {
	roomID := int64(10)
	roomType := "2D"
	cinemaID := int64(1)
	cinemaName := "CGV Vincom"
	roomName := "Room 1"
	movieID := int64(2)
	movieTitle := "Dune"
	start := now.Add(24 * time.Hour)
	seatTypeID := int64(1)
	seatTypeName := "STANDARD"
	active := true
	inactive := false

	repo.users[1] = &UserRecord{ID: 1, Email: "alice@cinema.vn", FullName: "Alice"}
	repo.users[2] = &UserRecord{ID: 2, Email: "bob@cinema.vn", FullName: "Bob"}
	repo.rooms[roomID] = &RoomRecord{ID: roomID, CinemaID: &cinemaID, CinemaName: &cinemaName, Name: &roomName, RoomType: &roomType}
	repo.showtimes[100] = &ShowtimeRecord{
		ID: 100, MovieID: &movieID, MovieTitle: &movieTitle,
		RoomID: &roomID, RoomName: &roomName, RoomType: &roomType,
		CinemaID: &cinemaID, CinemaName: &cinemaName,
		StartTime: &start, BasePrice: 80000, Status: domain.ShowtimeStatusScheduled,
	}
	repo.roomSeats[roomID] = []SeatRecord{
		{ID: 1, RoomID: roomID, Row: "A", SeatNumber: 1, SeatTypeID: &seatTypeID, SeatType: &seatTypeName, ExtraPrice: 10000, IsActive: &active},
		{ID: 2, RoomID: roomID, Row: "A", SeatNumber: 2, SeatTypeID: &seatTypeID, SeatType: &seatTypeName, ExtraPrice: 10000, IsActive: &active},
		{ID: 3, RoomID: roomID, Row: "A", SeatNumber: 3, SeatTypeID: &seatTypeID, SeatType: &seatTypeName, ExtraPrice: 10000, IsActive: &active},
		{ID: 4, RoomID: roomID, Row: "A", SeatNumber: 4, SeatTypeID: &seatTypeID, SeatType: &seatTypeName, ExtraPrice: 10000, IsActive: &inactive},
	}
}

func TestGetSeatsByShowtimeLazyInitDuplicateKeyAndFilter(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.Local) // Saturday morning
	repo := newFakeRepo()
	seedShowtimeAndSeats(repo, now)
	svc, mock, _, _, _ := newTestService(t, repo, now)

	// 404 for unknown showtime
	mock.ExpectBegin()
	mock.ExpectRollback()
	if _, err := svc.GetSeatsByShowtime(context.Background(), 999); err == nil {
		t.Fatal("expected 404 for unknown showtime")
	}

	// Simulate surcharge + lazy init (Sunday morning -> WEEKEND / MORNING).
	repo.surcharges[priceKey{dayType: domain.PriceDayTypeWeekend, timeSlot: domain.TimeSlotMorning, seatTypeID: 1, hallTypeDB: "2D"}] = 15000
	mock.ExpectBegin()
	mock.ExpectCommit()
	seats, err := svc.GetSeatsByShowtime(context.Background(), 100)
	if err != nil {
		t.Fatalf("GetSeatsByShowtime: %v", err)
	}
	// Seat 4 is inactive -> omitted from ListActiveRoomSeats; 3 seats initialized at 80000+15000+10000=105000.
	if len(seats) != 3 || seats[0].Price != 105000 || seats[0].BookedAt != nil {
		t.Fatalf("unexpected lazy-init seats: %+v", seats)
	}

	// Concurrent 1062 duplicate key must still succeed and re-read.
	repo.ssRows = make(map[int64]*ShowtimeSeatRecord)
	repo.insertSSErr = &mysql.MySQLError{Number: 1062, Message: "Duplicate entry"}
	mock.ExpectBegin()
	mock.ExpectCommit()
	if _, err := svc.GetSeatsByShowtime(context.Background(), 100); err != nil {
		t.Fatalf("expected 1062 duplicate key recovery, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestCreateBookingAfterCommitAndRollbackSuppression(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.Local)
	repo := newFakeRepo()
	seedShowtimeAndSeats(repo, now)
	active := true
	repo.ssRows[1] = &ShowtimeSeatRecord{ID: 1, ShowtimeID: 100, SeatID: 1, Status: domain.ShowtimeSeatStatusAvailable, HasSeat: true, SeatRoomID: 10, SeatRow: "A", SeatNumber: 1, SeatTypeID: ptrI64(1), SeatExtra: 10000, SeatIsActive: &active}
	repo.ssRows[2] = &ShowtimeSeatRecord{ID: 2, ShowtimeID: 100, SeatID: 2, Status: domain.ShowtimeSeatStatusAvailable, HasSeat: true, SeatRoomID: 10, SeatRow: "A", SeatNumber: 2, SeatTypeID: ptrI64(1), SeatExtra: 10000, SeatIsActive: &active}
	repo.ssRows[3] = &ShowtimeSeatRecord{ID: 3, ShowtimeID: 100, SeatID: 3, Status: domain.ShowtimeSeatStatusAvailable, HasSeat: true, SeatRoomID: 10, SeatRow: "A", SeatNumber: 3, SeatTypeID: ptrI64(1), SeatExtra: 10000, SeatIsActive: &active}
	repo.ssRows[4] = &ShowtimeSeatRecord{ID: 4, ShowtimeID: 100, SeatID: 4, Status: domain.ShowtimeSeatStatusAvailable, HasSeat: true, SeatRoomID: 10, SeatRow: "A", SeatNumber: 4, SeatTypeID: ptrI64(1), SeatExtra: 10000, SeatIsActive: &active}

	svc, mock, hub, spy, mailSvc := newTestService(t, repo, now)
	sub, _ := hub.Subscribe(100)
	defer hub.Unsubscribe(sub)

	// 1. Validation rejections
	for _, tc := range []struct {
		name string
		ids  []int64
	}{
		{"empty", nil},
		{"too many", make([]int64, 21)},
		{"zero id", []int64{0}},
		{"duplicate", []int64{1, 1}},
	} {
		if _, err := svc.CreateBooking(context.Background(), 1, 100, tc.ids); err == nil {
			t.Errorf("expected error for %s", tc.name)
		}
	}

	// 2. Anti-gap blocks A1+A3
	mock.ExpectBegin()
	mock.ExpectRollback()
	if _, err := svc.CreateBooking(context.Background(), 1, 100, []int64{1, 3}); err == nil || !strings.Contains(err.Error(), "A2") {
		t.Fatalf("expected A2 gap error, got %v", err)
	}

	// 3. Rollback suppresses BOTH SSE and email!
	repo.insertBkErr = errors.New("db write failed")
	mock.ExpectBegin()
	mock.ExpectRollback()
	if _, err := svc.CreateBooking(context.Background(), 1, 100, []int64{1, 2}); err == nil {
		t.Fatal("expected db write error")
	}
	repo.insertBkErr = nil
	select {
	case ev := <-sub.Events():
		t.Fatalf("rollback MUST emit zero SSE events, got %s", string(ev))
	case <-time.After(40 * time.Millisecond):
	}
	if spy.count() != 0 {
		t.Fatalf("rollback MUST send zero emails, got %d", spy.count())
	}
	// Reset in-memory fakeRepo seats to simulate DB rollback of showtime_seats.
	for _, id := range []int64{1, 2} {
		repo.ssRows[id].Status = domain.ShowtimeSeatStatusAvailable
		repo.ssRows[id].HeldBy = nil
		repo.ssRows[id].HeldUntil = nil
	}

	// 4. Happy commit emits 2 SSE HELD events (with seat_id = seats.id) and 1 booking-created email.
	mock.ExpectBegin()
	mock.ExpectCommit()
	resp, err := svc.CreateBooking(context.Background(), 1, 100, []int64{1, 2})
	if err != nil {
		t.Fatalf("CreateBooking commit failed: %v", err)
	}
	if resp.FinalAmount != 180000 || len(resp.BookingCode) != 12 || resp.Status != domain.BookingStatusPending {
		t.Fatalf("unexpected booking response: %+v", resp)
	}
	for range 2 {
		select {
		case raw := <-sub.Events():
			if !strings.Contains(string(raw), `"HELD"`) {
				t.Fatalf("expected HELD SSE event, got %s", string(raw))
			}
		case <-time.After(time.Second):
			t.Fatal("timed out waiting for HELD SSE event after commit")
		}
	}
	// Close mailSvc briefly to flush worker? Better poll stats.
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) && mailSvc.Stats().Sent < 1 {
		time.Sleep(10 * time.Millisecond)
	}
	if spy.count() != 1 {
		t.Fatalf("expected 1 booking-created email after commit, got %d", spy.count())
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestBookingLifecycleTransitionsAndSideEffects(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.Local)
	repo := newFakeRepo()
	seedShowtimeAndSeats(repo, now)
	active := true
	repo.ssRows[1] = &ShowtimeSeatRecord{ID: 1, ShowtimeID: 100, SeatID: 1, Status: domain.ShowtimeSeatStatusHeld, HasSeat: true, SeatRoomID: 10, SeatRow: "A", SeatNumber: 1, SeatIsActive: &active}
	repo.bookings[1] = &BookingRecord{ID: 1, BookingCode: "CODE00000001", UserID: ptrI64(1), ShowtimeID: ptrI64(100), FinalAmount: 100000, Status: domain.BookingStatusPending, ExpiresAt: now.Add(5 * time.Minute), PointsUsed: 10, PointsDiscount: 10000}
	repo.details[1] = &BookingDetailRecord{ID: 1, BookingID: 1, ShowtimeSeatID: 1, TicketPrice: 100000, SeatRow: "A", SeatNumber: 1}
	repo.promoUsages = []PromotionUsageRecord{{ID: 1, BookingID: 1, PromotionID: 5}}
	repo.promoCounts[5] = 2
	repo.concessions[3] = &ConcessionStockRecord{ID: 3, Stock: 4}
	repo.bkCombos = []BookingConcessionRecord{{ID: 1, BookingID: 1, ConcessionID: ptrI64(3), Quantity: 2, UnitPrice: 50000}}
	repo.loyaltyProfs[1] = &LoyaltyProfileRecord{UserID: 1, CurrentPoints: 20, TotalEarned: 50, TotalSpend: 0, TotalTickets: 0, Tier: domain.LoyaltyTierBronze}
	repo.payments[10] = &PaymentRecord{ID: 10, BookingID: 1, Provider: domain.PaymentProviderSePay, Amount: 100000, Status: domain.PaymentStatusPending}

	svc, mock, hub, _, _ := newTestService(t, repo, now)
	sub, _ := hub.Subscribe(100)
	defer hub.Unsubscribe(sub)

	// Confirm IDOR -> 403
	mock.ExpectBegin()
	mock.ExpectRollback()
	var fb *domain.ForbiddenException
	if err := svc.ConfirmBooking(context.Background(), 1, ptrI64(2)); !errors.As(err, &fb) {
		t.Fatalf("expected ForbiddenException on confirm IDOR, got %v", err)
	}

	// Confirm happy
	mock.ExpectBegin()
	mock.ExpectCommit()
	if err := svc.ConfirmBooking(context.Background(), 1, ptrI64(1)); err != nil {
		t.Fatalf("ConfirmBooking failed: %v", err)
	}
	if repo.bookings[1].Status != domain.BookingStatusConfirmed {
		t.Fatalf("expected CONFIRMED, got %s", repo.bookings[1].Status)
	}

	// Cancel unpaid -> rolls back promo, restores combo stock, refunds spent points, fails pending payment, releases seat w/ SSE AVAILABLE.
	mock.ExpectBegin()
	mock.ExpectCommit()
	if err := svc.CancelBooking(context.Background(), 1, 1); err != nil {
		t.Fatalf("CancelBooking failed: %v", err)
	}
	if repo.bookings[1].Status != domain.BookingStatusCancelled || repo.payments[10].Status != domain.PaymentStatusFailed {
		t.Fatalf("unexpected post-cancel status: booking=%s payment=%s", repo.bookings[1].Status, repo.payments[10].Status)
	}
	if repo.promoCounts[5] != 1 || repo.concessions[3].Stock != 6 || repo.loyaltyProfs[1].CurrentPoints != 30 || repo.bookings[1].PointsUsed != 0 {
		t.Fatalf("side effects incomplete: promo=%d stock=%d pts=%d used=%d",
			repo.promoCounts[5], repo.concessions[3].Stock, repo.loyaltyProfs[1].CurrentPoints, repo.bookings[1].PointsUsed)
	}
	if repo.ssRows[1].Status != domain.ShowtimeSeatStatusAvailable {
		t.Fatalf("expected seat AVAILABLE, got %s", repo.ssRows[1].Status)
	}
	select {
	case raw := <-sub.Events():
		if !strings.Contains(string(raw), `"AVAILABLE"`) {
			t.Fatalf("expected AVAILABLE SSE event, got %s", string(raw))
		}
	case <-time.After(time.Second):
		t.Fatal("missing AVAILABLE SSE event")
	}

	// Expire is idempotent on CANCELLED.
	mock.ExpectBegin()
	mock.ExpectCommit()
	if err := svc.ExpireBooking(context.Background(), 1, 1); err != nil {
		t.Fatalf("expected idempotent ExpireBooking on CANCELLED, got %v", err)
	}

	// Admin UpdateBookingStatus -> PAID -> REFUNDED full round-trip.
	repo.bookings[2] = &BookingRecord{ID: 2, BookingCode: "CODE00000002", UserID: ptrI64(1), ShowtimeID: ptrI64(100), FinalAmount: 2000000, Status: domain.BookingStatusPending, ExpiresAt: now.Add(5 * time.Minute)}
	repo.ssRows[2] = &ShowtimeSeatRecord{ID: 2, ShowtimeID: 100, SeatID: 2, Status: domain.ShowtimeSeatStatusHeld, HasSeat: true, SeatRoomID: 10, SeatRow: "A", SeatNumber: 2, SeatIsActive: &active}
	repo.details[2] = &BookingDetailRecord{ID: 2, BookingID: 2, ShowtimeSeatID: 2, TicketPrice: 2000000, SeatRow: "A", SeatNumber: 2}
	repo.payments[20] = &PaymentRecord{ID: 20, BookingID: 2, Provider: domain.PaymentProviderVNPay, Amount: 2000000, Status: domain.PaymentStatusSuccess, RawResponse: ptrStr(`{"payOs":"ok"}`)}

	paid := domain.BookingStatusPaid
	mock.ExpectBegin()
	mock.ExpectCommit()
	if err := svc.UpdateBookingStatus(context.Background(), 2, &paid); err != nil {
		t.Fatalf("UpdateBookingStatus(PAID) failed: %v", err)
	}
	if repo.bookings[2].Status != domain.BookingStatusPaid || repo.ssRows[2].Status != domain.ShowtimeSeatStatusBooked || len(repo.tickets) != 1 {
		t.Fatalf("PAID finalize incomplete: status=%s seat=%s tickets=%d", repo.bookings[2].Status, repo.ssRows[2].Status, len(repo.tickets))
	}
	// Spent 2_000_000 upgrades BRONZE -> SILVER via silver_min_spend!
	if repo.loyaltyProfs[1].Tier != domain.LoyaltyTierSilver {
		t.Fatalf("expected SILVER upgrade, got %s", repo.loyaltyProfs[1].Tier)
	}
	for _, tk := range repo.tickets {
		if !strings.Contains(*tk.QRURL, "ticketCode=") || !strings.Contains(*tk.QRURL, "qrToken=") {
			t.Fatalf("unexpected QR URL: %s", *tk.QRURL)
		}
	}

	// Admin Delete blocks PAID.
	mock.ExpectBegin()
	mock.ExpectRollback()
	if err := svc.DeleteBookingByAdmin(context.Background(), 2); err == nil {
		t.Fatal("expected delete blocked on PAID booking")
	}

	// Admin Refund reverses points, updates raw_response audit JSON, cancels ticket, releases seat.
	refunded := domain.BookingStatusRefunded
	mock.ExpectBegin()
	mock.ExpectCommit()
	if err := svc.UpdateBookingStatus(context.Background(), 2, &refunded); err != nil {
		t.Fatalf("UpdateBookingStatus(REFUNDED) failed: %v", err)
	}
	if repo.bookings[2].Status != domain.BookingStatusRefunded || repo.payments[20].Status != domain.PaymentStatusRefunded {
		t.Fatalf("REFUNDED incomplete: booking=%s payment=%s", repo.bookings[2].Status, repo.payments[20].Status)
	}
	if !strings.Contains(*repo.payments[20].RawResponse, `"audit"`) || !strings.Contains(*repo.payments[20].RawResponse, `"payOs":"ok"`) {
		t.Fatalf("expected preserved raw_response with audit array, got %s", *repo.payments[20].RawResponse)
	}
	if repo.loyaltyProfs[1].TotalSpend != 0 || repo.loyaltyProfs[1].Tier != domain.LoyaltyTierBronze {
		t.Fatalf("expected loyalty reversed back to BRONZE/0 spend, got %+v", repo.loyaltyProfs[1])
	}

	// Active-other-booking guard prevents releasing a seat held by another active booking.
	repo.ssRows[3] = &ShowtimeSeatRecord{ID: 3, ShowtimeID: 100, SeatID: 3, Status: domain.ShowtimeSeatStatusBooked}
	repo.bookings[3] = &BookingRecord{ID: 3, BookingCode: "B3", UserID: ptrI64(1), ShowtimeID: ptrI64(100), Status: domain.BookingStatusPending, ExpiresAt: now.Add(time.Minute)}
	repo.bookings[4] = &BookingRecord{ID: 4, BookingCode: "B4", UserID: ptrI64(2), ShowtimeID: ptrI64(100), Status: domain.BookingStatusPaid, ExpiresAt: now.Add(time.Minute)}
	repo.details[3] = &BookingDetailRecord{ID: 3, BookingID: 3, ShowtimeSeatID: 3}
	repo.details[4] = &BookingDetailRecord{ID: 4, BookingID: 4, ShowtimeSeatID: 3}
	mock.ExpectBegin()
	mock.ExpectCommit()
	if err := svc.CancelBooking(context.Background(), 3, 1); err != nil {
		t.Fatalf("cancel B3 failed: %v", err)
	}
	if repo.ssRows[3].Status != domain.ShowtimeSeatStatusBooked {
		t.Fatalf("seat 3 MUST stay BOOKED due to active booking B4, got %s", repo.ssRows[3].Status)
	}

	// DeleteBookingByAdmin FK 1451 rollback suppresses SSE!
	repo.ssRows[5] = &ShowtimeSeatRecord{ID: 5, ShowtimeID: 100, SeatID: 5, Status: domain.ShowtimeSeatStatusHeld}
	repo.bookings[5] = &BookingRecord{ID: 5, BookingCode: "B5", UserID: ptrI64(1), Status: domain.BookingStatusCancelled}
	repo.details[5] = &BookingDetailRecord{ID: 5, BookingID: 5, ShowtimeSeatID: 5}
	repo.deleteBkErr = &mysql.MySQLError{Number: 1451, Message: "FK constraint"}
	// Drain queued SSE events first.
	drain := true
	for drain {
		select {
		case <-sub.Events():
		default:
			drain = false
		}
	}
	mock.ExpectBegin()
	mock.ExpectRollback()
	if err := svc.DeleteBookingByAdmin(context.Background(), 5); err == nil {
		t.Fatal("expected FK 1451 error")
	}
	select {
	case ev := <-sub.Events():
		t.Fatalf("FK 1451 rollback MUST suppress SSE, got %s", string(ev))
	case <-time.After(30 * time.Millisecond):
	}
}

func TestRefundRequestAndNotificationsAndAuditJSON(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.Local)
	repo := newFakeRepo()
	seedShowtimeAndSeats(repo, now)
	repo.bookings[1] = &BookingRecord{ID: 1, BookingCode: "PAID1", UserID: ptrI64(1), ShowtimeID: ptrI64(100), FinalAmount: 150000, Status: domain.BookingStatusPaid}
	repo.payments[1] = &PaymentRecord{ID: 1, BookingID: 1, Status: domain.PaymentStatusSuccess, Amount: 150000}

	svc, mock, _, _, _ := newTestService(t, repo, now)

	// GET when none exists returns (nil, nil)
	if resp, err := svc.GetLatestRefundRequestForBooking(context.Background(), 1, 1, false); err != nil || resp != nil {
		t.Fatalf("expected nil refund request, got %+v err=%v", resp, err)
	}
	// GET IDOR -> 403
	var fb *domain.ForbiddenException
	if _, err := svc.GetLatestRefundRequestForBooking(context.Background(), 1, 2, false); !errors.As(err, &fb) {
		t.Fatalf("expected ForbiddenException, got %v", err)
	}
	// Submit happy -> PENDING
	mock.ExpectBegin()
	mock.ExpectCommit()
	bin, bName, accNo, accName := "970422", "MB Bank", "0123456789", "NGUYEN VAN A"
	rr, err := svc.SubmitRefundRequestWithBank(context.Background(), 1, 1, RefundSubmitRequest{
		Reason:          "  Bận việc đột xuất  ",
		BankBIN:         &bin,
		BankName:        &bName,
		BankAccountNo:   &accNo,
		BankAccountName: &accName,
	})
	if err != nil || rr.Status != domain.RefundRequestStatusPending || rr.Reason != "Bận việc đột xuất" {
		t.Fatalf("SubmitRefundRequest failed: rr=%+v err=%v", rr, err)
	}
	// Duplicate PENDING -> 409
	mock.ExpectBegin()
	mock.ExpectRollback()
	var ce *domain.ConflictException
	if _, err := svc.SubmitRefundRequestWithBank(context.Background(), 1, 1, RefundSubmitRequest{
		Reason:          "Again",
		BankBIN:         &bin,
		BankName:        &bName,
		BankAccountNo:   &accNo,
		BankAccountName: &accName,
	}); !errors.As(err, &ce) {
		t.Fatalf("expected ConflictException on duplicate refund request, got %v", err)
	}
	// Within 12h window -> 400
	tooSoon := now.Add(6 * time.Hour)
	repo.showtimes[101] = &ShowtimeRecord{ID: 101, StartTime: &tooSoon, Status: domain.ShowtimeStatusScheduled}
	repo.bookings[2] = &BookingRecord{ID: 2, BookingCode: "SOON", UserID: ptrI64(1), ShowtimeID: ptrI64(101), FinalAmount: 100000, Status: domain.BookingStatusPaid}
	repo.payments[2] = &PaymentRecord{ID: 2, BookingID: 2, Status: domain.PaymentStatusSuccess, Amount: 100000}
	mock.ExpectBegin()
	mock.ExpectRollback()
	if _, err := svc.SubmitRefundRequestWithBank(context.Background(), 2, 1, RefundSubmitRequest{
		Reason:          "Late",
		BankBIN:         &bin,
		BankName:        &bName,
		BankAccountNo:   &accNo,
		BankAccountName: &accName,
	}); err == nil {
		t.Fatal("expected <12h rejection")
	}

	// Notifications IDOR & clamping
	nID, _ := repo.InsertNotification(context.Background(), &NotificationRecord{UserID: ptrI64(1), Title: "T", Message: "M", Type: domain.NotificationTypeSystem})
	mock.ExpectBegin()
	mock.ExpectRollback()
	if _, err := svc.MarkNotificationAsRead(context.Background(), nID, 2); !errors.As(err, &fb) {
		t.Fatalf("expected ForbiddenException on notif read IDOR, got %v", err)
	}
	mock.ExpectBegin()
	mock.ExpectRollback()
	if err := svc.DeleteNotification(context.Background(), nID, 2); !errors.As(err, &fb) {
		t.Fatalf("expected ForbiddenException on notif delete IDOR, got %v", err)
	}
	if _, err := svc.GetMyNotifications(context.Background(), 1, -5, 500); err != nil {
		t.Fatalf("clamped pagination failed: %v", err)
	}

	// appendPaymentAuditJSON edge cases
	plain := "raw-gateway-text"
	if out, err := appendPaymentAuditJSON(&plain, "refund", now); err != nil || !strings.Contains(out, `"previousRawResponse":"raw-gateway-text"`) {
		t.Fatalf("unexpected plain audit wrap: %s err=%v", out, err)
	}
	arr := `[1,2]`
	if out, err := appendPaymentAuditJSON(&arr, "refund", now); err != nil || !strings.Contains(out, `"previousRawResponse":[1,2]`) {
		t.Fatalf("unexpected array audit wrap: %s err=%v", out, err)
	}
}

func TestRefundPaymentTxLocksBookingBeforePaymentAndFinalizeFailedBookingTx(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.Local)
	repo := newFakeRepo()
	seedShowtimeAndSeats(repo, now)
	active := true
	repo.ssRows[1] = &ShowtimeSeatRecord{ID: 1, ShowtimeID: 100, SeatID: 1, Status: domain.ShowtimeSeatStatusBooked, HasSeat: true, SeatRoomID: 10, SeatRow: "A", SeatNumber: 1, SeatIsActive: &active}
	repo.bookings[1] = &BookingRecord{ID: 1, BookingCode: "LK1", UserID: ptrI64(1), ShowtimeID: ptrI64(100), FinalAmount: 100000, Status: domain.BookingStatusPaid, ExpiresAt: now.Add(time.Hour)}
	repo.details[1] = &BookingDetailRecord{ID: 1, BookingID: 1, ShowtimeSeatID: 1, TicketPrice: 100000, SeatRow: "A", SeatNumber: 1}
	repo.payments[10] = &PaymentRecord{ID: 10, BookingID: 1, Provider: domain.PaymentProviderVNPay, Amount: 100000, Status: domain.PaymentStatusSuccess}
	repo.loyaltyProfs[1] = &LoyaltyProfileRecord{UserID: 1, CurrentPoints: 20, TotalEarned: 20, TotalSpend: 100000, TotalTickets: 1, Tier: domain.LoyaltyTierBronze}

	svc, mock, hub, _, _ := newTestService(t, repo, now)
	sub, _ := hub.Subscribe(100)
	defer hub.Unsubscribe(sub)

	// [A-3] RefundPaymentTx MUST lock booking before payment.
	repo.lockOrder = nil
	mock.ExpectBegin()
	mock.ExpectCommit()
	if err := database.WithTx(context.Background(), svc.db, func(ctx context.Context, _ *database.Tx) error {
		return svc.RefundPaymentTx(ctx, 10, false, "lock order test")
	}); err != nil {
		t.Fatalf("RefundPaymentTx failed: %v", err)
	}
	if len(repo.lockOrder) < 2 || repo.lockOrder[0] != "booking" || repo.lockOrder[1] != "payment" {
		t.Fatalf("expected [booking payment ...] lock order, got %v", repo.lockOrder)
	}

	// FinalizeFailedBookingTx rejects REFUNDED -> 409.
	var ce *domain.ConflictException
	mock.ExpectBegin()
	mock.ExpectRollback()
	if err := database.WithTx(context.Background(), svc.db, func(ctx context.Context, _ *database.Tx) error {
		return svc.FinalizeFailedBookingTx(ctx, 1)
	}); !errors.As(err, &ce) {
		t.Fatalf("expected ConflictException on REFUNDED booking, got %v", err)
	}

	// FinalizeFailedBookingTx rejects PAID -> 400.
	repo.bookings[2] = &BookingRecord{ID: 2, BookingCode: "PD2", UserID: ptrI64(1), Status: domain.BookingStatusPaid}
	var be *domain.BusinessException
	mock.ExpectBegin()
	mock.ExpectRollback()
	if err := database.WithTx(context.Background(), svc.db, func(ctx context.Context, _ *database.Tx) error {
		return svc.FinalizeFailedBookingTx(ctx, 2)
	}); !errors.As(err, &be) {
		t.Fatalf("expected BusinessException on PAID booking, got %v", err)
	}

	// FinalizeFailedBookingTx cancels unpaid booking, releases seat, refunds spent points, and notifies once.
	repo.ssRows[3] = &ShowtimeSeatRecord{ID: 3, ShowtimeID: 100, SeatID: 3, Status: domain.ShowtimeSeatStatusHeld, HasSeat: true, SeatRoomID: 10, SeatRow: "A", SeatNumber: 3, SeatIsActive: &active}
	repo.bookings[3] = &BookingRecord{ID: 3, BookingCode: "FL3", UserID: ptrI64(1), ShowtimeID: ptrI64(100), FinalAmount: 80000, Status: domain.BookingStatusPending, PointsUsed: 5, PointsDiscount: 5000}
	repo.details[3] = &BookingDetailRecord{ID: 3, BookingID: 3, ShowtimeSeatID: 3, TicketPrice: 85000, SeatRow: "A", SeatNumber: 3}
	beforeNotifs := len(repo.notifs)
	mock.ExpectBegin()
	mock.ExpectCommit()
	if err := database.WithTx(context.Background(), svc.db, func(ctx context.Context, _ *database.Tx) error {
		return svc.FinalizeFailedBookingTx(ctx, 3)
	}); err != nil {
		t.Fatalf("FinalizeFailedBookingTx unpaid failed: %v", err)
	}
	if repo.bookings[3].Status != domain.BookingStatusCancelled || repo.ssRows[3].Status != domain.ShowtimeSeatStatusAvailable || repo.bookings[3].PointsUsed != 0 {
		t.Fatalf("unexpected state after fail: bk=%s seat=%s ptsUsed=%d", repo.bookings[3].Status, repo.ssRows[3].Status, repo.bookings[3].PointsUsed)
	}
	if len(repo.notifs) != beforeNotifs+1 {
		t.Fatalf("expected 1 failure notification, got delta %d", len(repo.notifs)-beforeNotifs)
	}

	// Idempotent on already CANCELLED -> no duplicate notification.
	mock.ExpectBegin()
	mock.ExpectCommit()
	if err := database.WithTx(context.Background(), svc.db, func(ctx context.Context, _ *database.Tx) error {
		return svc.FinalizeFailedBookingTx(ctx, 3)
	}); err != nil {
		t.Fatalf("FinalizeFailedBookingTx idempotent failed: %v", err)
	}
	if len(repo.notifs) != beforeNotifs+1 {
		t.Fatalf("expected no duplicate notification on CANCELLED, got delta %d", len(repo.notifs)-beforeNotifs)
	}
}

func ptrI64(v int64) *int64   { return &v }
func ptrStr(v string) *string { return &v }

func TestGetMyNotificationsPaginationOverflowReturnsEmpty(t *testing.T) {
	svc := NewService(nil, newFakeRepo(), nil, nil, nil, nil)
	res, err := svc.GetMyNotifications(context.Background(), 1, math.MaxInt, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res) != 0 {
		t.Fatalf("expected empty notifications slice on offset overflow, got %d", len(res))
	}
}
