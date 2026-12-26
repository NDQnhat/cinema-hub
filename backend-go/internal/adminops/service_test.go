package adminops

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/adminvenue"
	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/security"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
)

type fakeRepo struct {
	listPriceConfigsFn             func(ctx context.Context) ([]PriceConfigRecord, error)
	getPriceConfigFn               func(ctx context.Context, id int32) (*PriceConfigRecord, error)
	getPriceConfigForUpdateFn      func(ctx context.Context, id int32) (*PriceConfigRecord, error)
	seatTypeExistsFn               func(ctx context.Context, seatTypeID int64) (bool, error)
	existsPriceConfigDupFn         func(ctx context.Context, d domain.PriceDayType, ts domain.TimeSlot, stID int64, ht domain.HallType) (bool, error)
	existsPriceConfigDupExclFn     func(ctx context.Context, d domain.PriceDayType, ts domain.TimeSlot, stID int64, ht domain.HallType, exclID int32) (bool, error)
	createPriceConfigFn            func(ctx context.Context, rec PriceConfigRecord) (int32, error)
	updatePriceConfigFn            func(ctx context.Context, rec PriceConfigRecord) error
	deletePriceConfigFn            func(ctx context.Context, id int32) error
	listConcessionsFn              func(ctx context.Context) ([]ConcessionRecord, error)
	getConcessionForUpdateFn       func(ctx context.Context, id int64) (*ConcessionRecord, error)
	hasBookingConcessionsFn        func(ctx context.Context, concessionID int64) (bool, error)
	createConcessionFn             func(ctx context.Context, rec ConcessionRecord) (int64, error)
	updateConcessionFn             func(ctx context.Context, rec ConcessionRecord) error
	updateConcessionStockFn        func(ctx context.Context, id int64, stock int) error
	deactivateConcessionFn         func(ctx context.Context, id int64) error
	deleteConcessionFn             func(ctx context.Context, id int64) error
	listPromotionsFn               func(ctx context.Context) ([]PromotionRecord, error)
	getPromotionFn                 func(ctx context.Context, id int64) (*PromotionRecord, error)
	getPromotionForUpdateFn        func(ctx context.Context, id int64) (*PromotionRecord, error)
	existsPromotionCodeFn          func(ctx context.Context, code string) (bool, error)
	existsPromotionCodeExclFn      func(ctx context.Context, code string, exclID int64) (bool, error)
	createPromotionFn              func(ctx context.Context, rec PromotionRecord) (int64, error)
	initPromotionCountersIfNullFn  func(ctx context.Context, id int64) error
	updatePromotionFn              func(ctx context.Context, rec PromotionRecord) error
	deletePromotionFn              func(ctx context.Context, id int64) error
	listUsersFn                    func(ctx context.Context) ([]UserRecord, error)
	getUserFn                      func(ctx context.Context, id int64) (*UserRecord, error)
	getUserForUpdateFn             func(ctx context.Context, id int64) (*UserRecord, error)
	listUserRolesFn                func(ctx context.Context, userID int64) ([]RoleRecord, error)
	existsUserByEmailFn            func(ctx context.Context, email string) (bool, error)
	existsUserByPhoneFn            func(ctx context.Context, phone string) (bool, error)
	findRoleBySlugFn               func(ctx context.Context, slug string) (*RoleRecord, error)
	createRoleFn                   func(ctx context.Context, name, slug string) (int, error)
	createUserFn                   func(ctx context.Context, rec UserRecord, passwordHash string, now time.Time) (int64, error)
	assignUserRoleFn               func(ctx context.Context, userID int64, roleID int) error
	updateUserFn                   func(ctx context.Context, rec UserRecord, passwordHash *string, now time.Time) error
	setUserActiveFn                func(ctx context.Context, id int64, active bool, now time.Time) error
	revokeRefreshTokensFn          func(ctx context.Context, userID int64) error
	deleteUserRolesFn              func(ctx context.Context, userID int64) error
	deleteUserFn                   func(ctx context.Context, id int64) error
	findRevenueGroupedByDateFn     func(ctx context.Context, status string, from, toExcl time.Time) ([]RevenueRow, error)
	findTopMoviesByTicketCountFn   func(ctx context.Context, limit int) ([]TopMovieRow, error)
}

func (f *fakeRepo) ListPriceConfigs(ctx context.Context) ([]PriceConfigRecord, error) {
	if f.listPriceConfigsFn != nil {
		return f.listPriceConfigsFn(ctx)
	}
	return nil, nil
}
func (f *fakeRepo) GetPriceConfigByID(ctx context.Context, id int32) (*PriceConfigRecord, error) {
	if f.getPriceConfigFn != nil {
		return f.getPriceConfigFn(ctx, id)
	}
	return nil, nil
}
func (f *fakeRepo) GetPriceConfigByIDForUpdate(ctx context.Context, id int32) (*PriceConfigRecord, error) {
	if f.getPriceConfigForUpdateFn != nil {
		return f.getPriceConfigForUpdateFn(ctx, id)
	}
	return nil, nil
}
func (f *fakeRepo) SeatTypeExists(ctx context.Context, seatTypeID int64) (bool, error) {
	if f.seatTypeExistsFn != nil {
		return f.seatTypeExistsFn(ctx, seatTypeID)
	}
	return true, nil
}
func (f *fakeRepo) ExistsPriceConfigDuplicate(ctx context.Context, d domain.PriceDayType, ts domain.TimeSlot, stID int64, ht domain.HallType) (bool, error) {
	if f.existsPriceConfigDupFn != nil {
		return f.existsPriceConfigDupFn(ctx, d, ts, stID, ht)
	}
	return false, nil
}
func (f *fakeRepo) ExistsPriceConfigDuplicateExclID(ctx context.Context, d domain.PriceDayType, ts domain.TimeSlot, stID int64, ht domain.HallType, exclID int32) (bool, error) {
	if f.existsPriceConfigDupExclFn != nil {
		return f.existsPriceConfigDupExclFn(ctx, d, ts, stID, ht, exclID)
	}
	return false, nil
}
func (f *fakeRepo) CreatePriceConfig(ctx context.Context, rec PriceConfigRecord) (int32, error) {
	if f.createPriceConfigFn != nil {
		return f.createPriceConfigFn(ctx, rec)
	}
	return 1, nil
}
func (f *fakeRepo) UpdatePriceConfig(ctx context.Context, rec PriceConfigRecord) error {
	if f.updatePriceConfigFn != nil {
		return f.updatePriceConfigFn(ctx, rec)
	}
	return nil
}
func (f *fakeRepo) DeletePriceConfig(ctx context.Context, id int32) error {
	if f.deletePriceConfigFn != nil {
		return f.deletePriceConfigFn(ctx, id)
	}
	return nil
}
func (f *fakeRepo) ListConcessions(ctx context.Context) ([]ConcessionRecord, error) {
	if f.listConcessionsFn != nil {
		return f.listConcessionsFn(ctx)
	}
	return nil, nil
}
func (f *fakeRepo) GetConcessionByIDForUpdate(ctx context.Context, id int64) (*ConcessionRecord, error) {
	if f.getConcessionForUpdateFn != nil {
		return f.getConcessionForUpdateFn(ctx, id)
	}
	return nil, nil
}
func (f *fakeRepo) HasBookingConcessions(ctx context.Context, concessionID int64) (bool, error) {
	if f.hasBookingConcessionsFn != nil {
		return f.hasBookingConcessionsFn(ctx, concessionID)
	}
	return false, nil
}
func (f *fakeRepo) CreateConcession(ctx context.Context, rec ConcessionRecord) (int64, error) {
	if f.createConcessionFn != nil {
		return f.createConcessionFn(ctx, rec)
	}
	return 1, nil
}
func (f *fakeRepo) UpdateConcession(ctx context.Context, rec ConcessionRecord) error {
	if f.updateConcessionFn != nil {
		return f.updateConcessionFn(ctx, rec)
	}
	return nil
}
func (f *fakeRepo) UpdateConcessionStock(ctx context.Context, id int64, stock int) error {
	if f.updateConcessionStockFn != nil {
		return f.updateConcessionStockFn(ctx, id, stock)
	}
	return nil
}
func (f *fakeRepo) DeactivateConcession(ctx context.Context, id int64) error {
	if f.deactivateConcessionFn != nil {
		return f.deactivateConcessionFn(ctx, id)
	}
	return nil
}
func (f *fakeRepo) DeleteConcession(ctx context.Context, id int64) error {
	if f.deleteConcessionFn != nil {
		return f.deleteConcessionFn(ctx, id)
	}
	return nil
}
func (f *fakeRepo) ListPromotions(ctx context.Context) ([]PromotionRecord, error) {
	if f.listPromotionsFn != nil {
		return f.listPromotionsFn(ctx)
	}
	return nil, nil
}
func (f *fakeRepo) GetPromotionByID(ctx context.Context, id int64) (*PromotionRecord, error) {
	if f.getPromotionFn != nil {
		return f.getPromotionFn(ctx, id)
	}
	return nil, nil
}
func (f *fakeRepo) GetPromotionByIDForUpdate(ctx context.Context, id int64) (*PromotionRecord, error) {
	if f.getPromotionForUpdateFn != nil {
		return f.getPromotionForUpdateFn(ctx, id)
	}
	return nil, nil
}
func (f *fakeRepo) ExistsPromotionCode(ctx context.Context, code string) (bool, error) {
	if f.existsPromotionCodeFn != nil {
		return f.existsPromotionCodeFn(ctx, code)
	}
	return false, nil
}
func (f *fakeRepo) ExistsPromotionCodeExclID(ctx context.Context, code string, exclID int64) (bool, error) {
	if f.existsPromotionCodeExclFn != nil {
		return f.existsPromotionCodeExclFn(ctx, code, exclID)
	}
	return false, nil
}
func (f *fakeRepo) CreatePromotion(ctx context.Context, rec PromotionRecord) (int64, error) {
	if f.createPromotionFn != nil {
		return f.createPromotionFn(ctx, rec)
	}
	return 1, nil
}
func (f *fakeRepo) InitPromotionCountersIfNull(ctx context.Context, id int64) error {
	if f.initPromotionCountersIfNullFn != nil {
		return f.initPromotionCountersIfNullFn(ctx, id)
	}
	return nil
}
func (f *fakeRepo) UpdatePromotion(ctx context.Context, rec PromotionRecord) error {
	if f.updatePromotionFn != nil {
		return f.updatePromotionFn(ctx, rec)
	}
	return nil
}
func (f *fakeRepo) DeletePromotion(ctx context.Context, id int64) error {
	if f.deletePromotionFn != nil {
		return f.deletePromotionFn(ctx, id)
	}
	return nil
}
func (f *fakeRepo) ListUsers(ctx context.Context) ([]UserRecord, error) {
	if f.listUsersFn != nil {
		return f.listUsersFn(ctx)
	}
	return nil, nil
}
func (f *fakeRepo) GetUserByID(ctx context.Context, id int64) (*UserRecord, error) {
	if f.getUserFn != nil {
		return f.getUserFn(ctx, id)
	}
	return nil, nil
}
func (f *fakeRepo) GetUserByIDForUpdate(ctx context.Context, id int64) (*UserRecord, error) {
	if f.getUserForUpdateFn != nil {
		return f.getUserForUpdateFn(ctx, id)
	}
	return nil, nil
}
func (f *fakeRepo) ListUserRolesByUserID(ctx context.Context, userID int64) ([]RoleRecord, error) {
	if f.listUserRolesFn != nil {
		return f.listUserRolesFn(ctx, userID)
	}
	return nil, nil
}
func (f *fakeRepo) ExistsUserByEmail(ctx context.Context, email string) (bool, error) {
	if f.existsUserByEmailFn != nil {
		return f.existsUserByEmailFn(ctx, email)
	}
	return false, nil
}
func (f *fakeRepo) ExistsUserByPhone(ctx context.Context, phone string) (bool, error) {
	if f.existsUserByPhoneFn != nil {
		return f.existsUserByPhoneFn(ctx, phone)
	}
	return false, nil
}
func (f *fakeRepo) FindRoleBySlug(ctx context.Context, slug string) (*RoleRecord, error) {
	if f.findRoleBySlugFn != nil {
		return f.findRoleBySlugFn(ctx, slug)
	}
	return &RoleRecord{ID: 3, Name: "Customer", Slug: "ROLE_USER"}, nil
}
func (f *fakeRepo) CreateRole(ctx context.Context, name, slug string) (int, error) {
	if f.createRoleFn != nil {
		return f.createRoleFn(ctx, name, slug)
	}
	return 3, nil
}
func (f *fakeRepo) CreateUser(ctx context.Context, rec UserRecord, passwordHash string, now time.Time) (int64, error) {
	if f.createUserFn != nil {
		return f.createUserFn(ctx, rec, passwordHash, now)
	}
	return 1, nil
}
func (f *fakeRepo) AssignUserRole(ctx context.Context, userID int64, roleID int) error {
	if f.assignUserRoleFn != nil {
		return f.assignUserRoleFn(ctx, userID, roleID)
	}
	return nil
}
func (f *fakeRepo) UpdateUser(ctx context.Context, rec UserRecord, passwordHash *string, now time.Time) error {
	if f.updateUserFn != nil {
		return f.updateUserFn(ctx, rec, passwordHash, now)
	}
	return nil
}
func (f *fakeRepo) SetUserActive(ctx context.Context, id int64, active bool, now time.Time) error {
	if f.setUserActiveFn != nil {
		return f.setUserActiveFn(ctx, id, active, now)
	}
	return nil
}
func (f *fakeRepo) RevokeRefreshTokensByUserID(ctx context.Context, userID int64) error {
	if f.revokeRefreshTokensFn != nil {
		return f.revokeRefreshTokensFn(ctx, userID)
	}
	return nil
}
func (f *fakeRepo) DeleteUserRolesByUserID(ctx context.Context, userID int64) error {
	if f.deleteUserRolesFn != nil {
		return f.deleteUserRolesFn(ctx, userID)
	}
	return nil
}
func (f *fakeRepo) DeleteUser(ctx context.Context, id int64) error {
	if f.deleteUserFn != nil {
		return f.deleteUserFn(ctx, id)
	}
	return nil
}
func (f *fakeRepo) FindRevenueGroupedByDate(ctx context.Context, status string, from, toExcl time.Time) ([]RevenueRow, error) {
	if f.findRevenueGroupedByDateFn != nil {
		return f.findRevenueGroupedByDateFn(ctx, status, from, toExcl)
	}
	return nil, nil
}
func (f *fakeRepo) FindTopMoviesByTicketCount(ctx context.Context, limit int) ([]TopMovieRow, error) {
	if f.findTopMoviesByTicketCountFn != nil {
		return f.findTopMoviesByTicketCountFn(ctx, limit)
	}
	return nil, nil
}

func TestPriceConfigService_CRUDAndDuplicateRaceMapping(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	dt := domain.PriceDayTypeWeekend
	ts := domain.TimeSlotEvening
	stID := int64(2)
	ht := domain.HallTypeIMAX
	amt := adminvenue.WholeVND(25000)

	repo := &fakeRepo{
		seatTypeExistsFn: func(_ context.Context, id int64) (bool, error) { return id == 2, nil },
		createPriceConfigFn: func(_ context.Context, _ PriceConfigRecord) (int32, error) {
			return 0, &mysql.MySQLError{Number: 1062, Message: "Duplicate entry for key 'uq_price_config_business_key'"}
		},
		getPriceConfigForUpdateFn: func(_ context.Context, id int32) (*PriceConfigRecord, error) {
			if id == 1 {
				z := int64(0)
				return &PriceConfigRecord{ID: 1, DayType: dt, TimeSlot: ts, SeatTypeID: &stID, HallType: ht, SurchargeAmount: &z}, nil
			}
			return nil, nil
		},
	}
	svc := NewService(db, repo, nil)

	// Missing seat type -> 404
	missingST := int64(999)
	mock.ExpectBegin()
	mock.ExpectRollback()
	_, err = svc.CreatePriceConfig(context.Background(), PriceConfigRequest{
		DayType: &dt, TimeSlot: &ts, SeatTypeID: &missingST, HallType: &ht, SurchargeAmount: &amt,
	})
	var nf *domain.ResourceNotFoundException
	if !errors.As(err, &nf) || nf.Message != "Seat type not found: 999" {
		t.Fatalf("expected 404 seat type, got %v", err)
	}

	// Concurrent 1062 race -> 409 ConflictException
	mock.ExpectBegin()
	mock.ExpectRollback()
	_, err = svc.CreatePriceConfig(context.Background(), PriceConfigRequest{
		DayType: &dt, TimeSlot: &ts, SeatTypeID: &stID, HallType: &ht, SurchargeAmount: &amt,
	})
	var cf *domain.ConflictException
	if !errors.As(err, &cf) || cf.Message != msgPriceConfigDup {
		t.Fatalf("expected 409 conflict on 1062 race, got %v", err)
	}

	// Duplicate on UPDATE excl self -> 409
	repo.existsPriceConfigDupExclFn = func(_ context.Context, _ domain.PriceDayType, _ domain.TimeSlot, _ int64, _ domain.HallType, excl int32) (bool, error) {
		return excl == 1, nil
	}
	mock.ExpectBegin()
	mock.ExpectRollback()
	_, err = svc.UpdatePriceConfig(context.Background(), 1, PriceConfigRequest{
		DayType: &dt, TimeSlot: &ts, SeatTypeID: &stID, HallType: &ht, SurchargeAmount: &amt,
	})
	if !errors.As(err, &cf) {
		t.Fatalf("expected 409 conflict on update dup, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestPromotionService_ValidationUppercaseCountersAndRace(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	fixedNow := time.Date(2026, 12, 26, 9, 0, 0, 0, time.Local)
	start := adminvenue.LocalDateTime{Time: time.Date(2026, 12, 26, 0, 0, 0, 0, time.Local)}
	end := adminvenue.LocalDateTime{Time: time.Date(2026, 12, 31, 23, 59, 59, 0, time.Local)}
	pct := domain.DiscountTypePercent
	val10 := adminvenue.WholeVND(10)
	val101 := adminvenue.WholeVND(101)
	code := "  sale10  "
	blank := "   "
	neg := adminvenue.WholeVND(-1)
	negInt := -1
	lim5 := 5
	used6 := 6

	initCalled := false
	repo := &fakeRepo{
		createPromotionFn: func(_ context.Context, rec PromotionRecord) (int64, error) {
			if rec.Code != "SALE10" {
				t.Errorf("code = %q, want SALE10", rec.Code)
			}
			if rec.UsedCount == nil || *rec.UsedCount != 0 {
				t.Errorf("expected default used_count=0")
			}
			if rec.IsActive == nil || !*rec.IsActive {
				t.Errorf("expected default is_active=true")
			}
			return 42, nil
		},
		getPromotionForUpdateFn: func(_ context.Context, id int64) (*PromotionRecord, error) {
			if id == 42 {
				return &PromotionRecord{
					ID:            42,
					Code:          "OLD",
					DiscountType:  pct,
					DiscountValue: 10,
					UsedCount:     nil,
					Version:       nil,
					StartTime:     start.Time,
					EndTime:       end.Time,
				}, nil
			}
			return nil, nil
		},
		initPromotionCountersIfNullFn: func(_ context.Context, id int64) error {
			initCalled = id == 42
			return nil
		},
	}
	svc := NewService(db, repo, nil, WithClock(func() time.Time { return fixedNow }))

	// Validation rules table (exact Java error messages).
	cases := []struct {
		name string
		req  PromotionRequest
		want string
	}{
		{"blank code", PromotionRequest{Code: &blank, DiscountType: &pct, DiscountValue: &val10}, "Promotion code is required"},
		{"nil type", PromotionRequest{Code: &code, DiscountValue: &val10}, "discountType is required"},
		{"nil discount value", PromotionRequest{Code: &code, DiscountType: &pct}, "discountValue is required"},
		{"neg discount value", PromotionRequest{Code: &code, DiscountType: &pct, DiscountValue: &neg, StartTime: &start, EndTime: &end}, "discountValue must be greater than or equal to 0"},
		{"percent > 100", PromotionRequest{Code: &code, DiscountType: &pct, DiscountValue: &val101, StartTime: &start, EndTime: &end}, "PERCENT discountValue must not exceed 100"},
		{"neg min order", PromotionRequest{Code: &code, DiscountType: &pct, DiscountValue: &val10, MinOrderValue: &neg, StartTime: &start, EndTime: &end}, "minOrderValue must be greater than or equal to 0"},
		{"neg max discount", PromotionRequest{Code: &code, DiscountType: &pct, DiscountValue: &val10, MaxDiscount: &neg, StartTime: &start, EndTime: &end}, "maxDiscount must be greater than or equal to 0"},
		{"missing times", PromotionRequest{Code: &code, DiscountType: &pct, DiscountValue: &val10}, "startTime and endTime are required"},
		{"end <= start", PromotionRequest{Code: &code, DiscountType: &pct, DiscountValue: &val10, StartTime: &end, EndTime: &start}, "endTime must be after startTime"},
		{"neg usage limit", PromotionRequest{Code: &code, DiscountType: &pct, DiscountValue: &val10, StartTime: &start, EndTime: &end, UsageLimit: &negInt}, "usageLimit must be greater than or equal to 0"},
		{"neg used count", PromotionRequest{Code: &code, DiscountType: &pct, DiscountValue: &val10, StartTime: &start, EndTime: &end, UsedCount: &negInt}, "usedCount must be greater than or equal to 0"},
		{"used > limit", PromotionRequest{Code: &code, DiscountType: &pct, DiscountValue: &val10, StartTime: &start, EndTime: &end, UsageLimit: &lim5, UsedCount: &used6}, "usedCount must not exceed usageLimit"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.name != "blank code" && tc.name != "nil type" && tc.name != "nil discount value" {
				mock.ExpectBegin()
				mock.ExpectRollback()
			}
			_, err := svc.CreatePromotion(context.Background(), tc.req)
			var be *domain.BusinessException
			if !errors.As(err, &be) || be.Message != tc.want {
				t.Fatalf("got err=%v, want %q", err, tc.want)
			}
		})
	}

	// Valid create uppercases code and defaults used_count/is_active.
	mock.ExpectBegin()
	mock.ExpectCommit()
	created, err := svc.CreatePromotion(context.Background(), PromotionRequest{
		Code: &code, DiscountType: &pct, DiscountValue: &val10, StartTime: &start, EndTime: &end,
	})
	if err != nil || created.ID != 42 || created.Code != "SALE10" || created.UsedCount != 0 {
		t.Fatalf("CreatePromotion got %+v err=%v", created, err)
	}

	// Update initializes null counters and overwrites used_count if non-nil.
	used3 := 3
	mock.ExpectBegin()
	mock.ExpectCommit()
	updated, err := svc.UpdatePromotion(context.Background(), 42, PromotionRequest{UsedCount: &used3})
	if err != nil || !initCalled || updated.UsedCount != 3 {
		t.Fatalf("UpdatePromotion got %+v initCalled=%v err=%v", updated, initCalled, err)
	}

	// Concurrent 1062 -> 409
	repo.createPromotionFn = func(_ context.Context, _ PromotionRecord) (int64, error) {
		return 0, &mysql.MySQLError{Number: 1062, Message: "Duplicate entry 'SALE10' for key 'UKjdho73ymbyu46p2hh562dk4kk'"}
	}
	mock.ExpectBegin()
	mock.ExpectRollback()
	_, err = svc.CreatePromotion(context.Background(), PromotionRequest{
		Code: &code, DiscountType: &pct, DiscountValue: &val10, StartTime: &start, EndTime: &end,
	})
	var cf *domain.ConflictException
	if !errors.As(err, &cf) || cf.Message != msgPromotionCodeDup {
		t.Fatalf("expected 409 on dup promo race, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestUserService_RoleIgnoredBCryptRevocationAndSelfGuards(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	enc := security.NewBCryptEncoder(bcrypt.MinCost)
	revokedFor := int64(0)
	var savedHash string
	var createdRoleAssigned int
	activeTrue := true
	roleCreated := false

	repo := &fakeRepo{
		findRoleBySlugFn: func(_ context.Context, slug string) (*RoleRecord, error) {
			if slug == "ROLE_USER" && !roleCreated {
				return nil, nil
			}
			return &RoleRecord{ID: 7, Name: "Customer", Slug: "ROLE_USER"}, nil
		},
		createRoleFn: func(_ context.Context, name, slug string) (int, error) {
			roleCreated = true
			return 0, &mysql.MySQLError{Number: 1062, Message: "duplicate role"}
		},
		createUserFn: func(_ context.Context, rec UserRecord, passwordHash string, _ time.Time) (int64, error) {
			if rec.Phone != nil {
				t.Errorf("expected blank phone normalized to nil, got %q", *rec.Phone)
			}
			if rec.Email != "alice@cinema.vn" {
				t.Errorf("expected lowercased email, got %q", rec.Email)
			}
			savedHash = passwordHash
			return 55, nil
		},
		assignUserRoleFn: func(_ context.Context, _ int64, roleID int) error {
			createdRoleAssigned = roleID
			return nil
		},
		getUserForUpdateFn: func(_ context.Context, id int64) (*UserRecord, error) {
			if id == 10 || id == 11 {
				a := activeTrue
				return &UserRecord{ID: id, Email: "other@cinema.vn", FullName: "Other", IsActive: &a}, nil
			}
			return nil, nil
		},
		listUserRolesFn: func(_ context.Context, _ int64) ([]RoleRecord, error) {
			return []RoleRecord{
				{ID: 1, Name: "User", Slug: "ROLE_USER"},
				{ID: 2, Name: "Staff", Slug: "ROLE_STAFF"},
				{ID: 3, Name: "Admin", Slug: "ROLE_ADMIN"},
			}, nil
		},
		revokeRefreshTokensFn: func(_ context.Context, userID int64) error {
			revokedFor = userID
			return nil
		},
	}
	svc := NewService(db, repo, enc)

	// Create user with role_id=1 (ADMIN) ignored, blank phone normalized to NULL, ROLE_USER 1062 retry.
	mock.ExpectBegin()
	mock.ExpectCommit()
	email := "  Alice@Cinema.VN  "
	pw := "Str0ngPass!"
	blankPhone := "   \t  "
	fullName := "Alice"
	adminRoleID := 1
	gender := domain.GenderFemale
	created, err := svc.CreateUser(context.Background(), UserRequest{
		Email: &email, Phone: &blankPhone, Password: &pw, FullName: &fullName, RoleID: &adminRoleID, Gender: &gender,
	})
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	if createdRoleAssigned != 7 || created.Role == nil || *created.Role != "ROLE_USER" {
		t.Fatalf("expected ROLE_USER assigned ignoring role_id, got roleID=%d resp=%+v", createdRoleAssigned, created)
	}
	if !enc.Verify(pw, savedHash) {
		t.Fatal("stored bcrypt hash does not verify raw password")
	}

	// Omitted/null full_name rejected with 400 instead of inserting empty string (F-2).
	if _, err := svc.CreateUser(context.Background(), UserRequest{Email: &email, Password: &pw}); err == nil {
		t.Fatal("expected missing full_name error")
	} else {
		var be *domain.BusinessException
		if !errors.As(err, &be) || be.Message != "Full name is required" {
			t.Fatalf("unexpected error: %v", err)
		}
	}

	// Password > 72 bytes rejected with 400.
	longPW := strings.Repeat("a", 73)
	if _, err := svc.CreateUser(context.Background(), UserRequest{Email: &email, Password: &longPW, FullName: &fullName}); err == nil {
		t.Fatal("expected 72-byte password error")
	} else {
		var be *domain.BusinessException
		if !errors.As(err, &be) || be.Message != msgPasswordTooLong {
			t.Fatalf("unexpected error: %v", err)
		}
	}

	// Self-guards (ban, deactivate, delete).
	actor := int64(10)
	falseVal := false
	if _, err := svc.BanUser(context.Background(), &actor, 10); err == nil || !strings.Contains(err.Error(), "Cannot ban your own account") {
		t.Fatalf("expected self-ban guard, got %v", err)
	}
	if err := svc.DeleteUser(context.Background(), &actor, 10); err == nil || !strings.Contains(err.Error(), "Cannot delete your own account") {
		t.Fatalf("expected self-delete guard, got %v", err)
	}
	mock.ExpectBegin()
	mock.ExpectRollback()
	if _, err := svc.UpdateUser(context.Background(), &actor, 10, UserRequest{IsActive: &falseVal}); err == nil || !strings.Contains(err.Error(), "Cannot deactivate your own account") {
		t.Fatalf("expected self-deactivate guard, got %v", err)
	}

	// Banning ANOTHER admin is allowed and revokes refresh tokens; primary role picks ROLE_ADMIN.
	mock.ExpectBegin()
	mock.ExpectCommit()
	banned, err := svc.BanUser(context.Background(), &actor, 11)
	if err != nil {
		t.Fatalf("BanUser other admin: %v", err)
	}
	if revokedFor != 11 || banned.IsActive == nil || *banned.IsActive || banned.Role == nil || *banned.Role != "ROLE_ADMIN" || banned.RoleID == nil || *banned.RoleID != 3 {
		t.Fatalf("unexpected banned resp=%+v revokedFor=%d", banned, revokedFor)
	}

	// Deactivating via UpdateUser revokes refresh tokens.
	revokedFor = 0
	mock.ExpectBegin()
	mock.ExpectCommit()
	updated, err := svc.UpdateUser(context.Background(), &actor, 11, UserRequest{IsActive: &falseVal})
	if err != nil || revokedFor != 11 || updated.IsActive == nil || *updated.IsActive {
		t.Fatalf("UpdateUser deactivate got %+v revokedFor=%d err=%v", updated, revokedFor, err)
	}

	// UpdateUser with blank password must pass passwordHash == nil (never blanking existing hash),
	// and blank phone must normalize to nil (SQL NULL).
	blankPW := "   "
	blankPh := "  "
	repo.updateUserFn = func(_ context.Context, rec UserRecord, passwordHash *string, _ time.Time) error {
		if passwordHash != nil {
			t.Errorf("expected nil passwordHash on blank password update, got %q", *passwordHash)
		}
		if rec.Phone != nil {
			t.Errorf("expected nil phone on blank phone update, got %q", *rec.Phone)
		}
		return nil
	}
	mock.ExpectBegin()
	mock.ExpectCommit()
	if _, err := svc.UpdateUser(context.Background(), &actor, 11, UserRequest{Password: &blankPW, Phone: &blankPh}); err != nil {
		t.Fatalf("UpdateUser blank pw/phone: %v", err)
	}
	repo.updateUserFn = nil

	// Delete rollback on FK 1451.
	repo.deleteUserFn = func(_ context.Context, _ int64) error {
		return &mysql.MySQLError{Number: 1451, Message: "foreign key constraint fails"}
	}
	mock.ExpectBegin()
	mock.ExpectRollback()
	err = svc.DeleteUser(context.Background(), &actor, 11)
	var mysqlErr *mysql.MySQLError
	if !errors.As(err, &mysqlErr) || mysqlErr.Number != 1451 {
		t.Fatalf("expected 1451 error propagated for httpx mapping, got %v", err)
	}

	// 1062 mapping: email -> 409 on create & update, phone -> 409 on create only.
	if got := mapUserDuplicateErr(&mysql.MySQLError{Number: 1062, Message: "UK6dotkott2kjsp8vw4d0m25fb7"}, false); got == nil {
		t.Fatal("expected email 1062 mapped to 409")
	}
	if got := mapUserDuplicateErr(&mysql.MySQLError{Number: 1062, Message: "UKdu5v5sr43g5bfnji4vb8hg5s3"}, true); got == nil {
		t.Fatal("expected phone 1062 mapped to 409 on create")
	}
	if got := mapUserDuplicateErr(&mysql.MySQLError{Number: 1062, Message: "UKdu5v5sr43g5bfnji4vb8hg5s3"}, false); got != nil {
		t.Fatalf("expected phone 1062 left unmapped on update, got %v", got)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestDashboardService_RevenueZeroFillAndTopMoviesClamping(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	fixedNow := time.Date(2026, 12, 26, 14, 30, 0, 0, time.Local)
	var capturedLimits []int
	repo := &fakeRepo{
		findRevenueGroupedByDateFn: func(_ context.Context, status string, from, toExcl time.Time) ([]RevenueRow, error) {
			if status != "SUCCESS" {
				t.Errorf("status = %q", status)
			}
			if from.Format(localDateDBLayout) != "2026-12-20" || toExcl.Format(localDateDBLayout) != "2026-12-27" {
				t.Errorf("unexpected bounds: from=%v toExcl=%v", from, toExcl)
			}
			return []RevenueRow{
				{Date: "2026-12-20", Revenue: 100000},
				{Date: "2026-12-26", Revenue: 500000},
			}, nil
		},
		findTopMoviesByTicketCountFn: func(_ context.Context, limit int) ([]TopMovieRow, error) {
			capturedLimits = append(capturedLimits, limit)
			return []TopMovieRow{}, nil
		},
	}
	svc := NewService(db, repo, nil, WithClock(func() time.Time { return fixedNow }))

	points, err := svc.GetRevenueLast7Days(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(points) != 7 {
		t.Fatalf("len = %d, want 7", len(points))
	}
	if points[0].Date != "2026-12-20" || points[0].Revenue != 100000 ||
		points[1].Date != "2026-12-21" || points[1].Revenue != 0 ||
		points[6].Date != "2026-12-26" || points[6].Revenue != 500000 {
		t.Fatalf("unexpected points: %+v", points)
	}

	for _, in := range []int{-5, 0, 5, 999} {
		top, err := svc.GetTopMovies(context.Background(), in)
		if err != nil || top == nil || len(top) != 0 {
			t.Fatalf("GetTopMovies(%d) got %v err=%v", in, top, err)
		}
	}
	wantLimits := []int{1, 1, 5, 100}
	for i := range wantLimits {
		if capturedLimits[i] != wantLimits[i] {
			t.Fatalf("capturedLimits = %v, want %v", capturedLimits, wantLimits)
		}
	}
}

func TestService_ConcurrentStockUpdatesRaceFree(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	mock.MatchExpectationsInOrder(false)

	var mu sync.Mutex
	stock := 100
	repo := &fakeRepo{
		getConcessionForUpdateFn: func(_ context.Context, _ int64) (*ConcessionRecord, error) {
			mu.Lock()
			s := stock
			mu.Unlock()
			a := true
			return &ConcessionRecord{ID: 1, Name: "Combo", Price: 10000, Category: domain.ConcessionCategoryCombo, IsActive: &a, Stock: &s}, nil
		},
		updateConcessionStockFn: func(_ context.Context, _ int64, next int) error {
			mu.Lock()
			stock = next
			mu.Unlock()
			return nil
		},
	}
	for i := 0; i < 8; i++ {
		mock.ExpectBegin()
		mock.ExpectCommit()
	}

	// Note: fakeRepo does not hold a MySQL row lock across Commit; real SELECT ... FOR UPDATE
	// serialization is asserted in repository_test.go. This test verifies zero Go data races
	// across concurrent UpdateComboStock service calls under -race.
	svc := NewService(db, repo, nil)
	errCh := make(chan error, 8)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			delta := -10
			_, callErr := svc.UpdateComboStock(context.Background(), 1, ConcessionStockUpdateRequest{Delta: &delta})
			errCh <- callErr
		}()
	}
	wg.Wait()
	close(errCh)
	for callErr := range errCh {
		if callErr != nil {
			t.Fatalf("concurrent UpdateComboStock failed: %v", callErr)
		}
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func negVal(v int64) adminvenue.WholeVND {
	return adminvenue.WholeVND(v)
}
