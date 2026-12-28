package adminops

import (
	"context"
	"errors"
	"math"
	"testing"

	"cinema-hub-backend-go/internal/adminvenue"
	"cinema-hub-backend-go/internal/domain"

	"github.com/DATA-DOG/go-sqlmock"
)

// Ports all 4 AdminComboServiceTest.java cases plus edge-case locking, overflow, and trimming tests.
func TestAdminComboService_CreatePersistsInitialStockAndDefaults(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	repo := &fakeRepo{
		createConcessionFn: func(_ context.Context, rec ConcessionRecord) (int64, error) {
			if rec.Name != "Combo Đôi VIP" {
				t.Errorf("trimmed name = %q", rec.Name)
			}
			if rec.Description == nil || *rec.Description != "2 nước + 1 bắp lớn" {
				t.Errorf("unexpected description = %v", rec.Description)
			}
			if rec.ImageURL != nil {
				t.Errorf("expected blank image_url normalized to nil, got %v", *rec.ImageURL)
			}
			if rec.IsActive == nil || !*rec.IsActive {
				t.Errorf("expected default is_active=true")
			}
			if rec.Stock == nil || *rec.Stock != 50 {
				t.Errorf("expected stock=50, got %v", rec.Stock)
			}
			return 10, nil
		},
	}

	svc := NewService(db, repo, nil)
	mock.ExpectBegin()
	mock.ExpectCommit()

	name := "  Combo Đôi VIP  "
	desc := "  2 nước + 1 bắp lớn  "
	blankImg := "   "
	price := adminvenue.WholeVND(149000)
	cat := domain.ConcessionCategoryCombo
	active := true
	stock := 50

	resp, err := svc.CreateCombo(context.Background(), ConcessionRequest{
		Name:        &name,
		Description: &desc,
		Price:       &price,
		ImageURL:    &blankImg,
		Category:    &cat,
		IsActive:    &active,
		Stock:       &stock,
	})
	if err != nil {
		t.Fatalf("CreateCombo: %v", err)
	}
	if resp.ID != 10 || resp.Stock != 50 || resp.IsActive == nil || !*resp.IsActive || resp.Category != domain.ConcessionCategoryCombo {
		t.Fatalf("unexpected resp: %+v", resp)
	}

	// Verify omitted is_active and stock default to true and 0.
	mock.ExpectBegin()
	mock.ExpectCommit()
	repo.createConcessionFn = func(_ context.Context, rec ConcessionRecord) (int64, error) {
		if rec.IsActive == nil || !*rec.IsActive {
			t.Errorf("expected omitted is_active default true")
		}
		if rec.Stock == nil || *rec.Stock != 0 {
			t.Errorf("expected omitted stock default 0")
		}
		return 11, nil
	}
	resp2, err := svc.CreateCombo(context.Background(), ConcessionRequest{
		Name:     &name,
		Price:    &price,
		Category: &cat,
	})
	if err != nil {
		t.Fatalf("CreateCombo defaults: %v", err)
	}
	if resp2.ID != 11 || resp2.Stock != 0 {
		t.Fatalf("unexpected resp2: %+v", resp2)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestAdminComboService_UpdateStockDeltaPrecedenceAndOverflow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	current := 5
	active := true
	lockedCalls := 0
	repo := &fakeRepo{
		getConcessionForUpdateFn: func(_ context.Context, id int64) (*ConcessionRecord, error) {
			lockedCalls++
			if id != 1 {
				return nil, nil
			}
			s := current
			a := active
			return &ConcessionRecord{
				ID:       1,
				Name:     "Bắp Caramen",
				Price:    65000,
				Category: domain.ConcessionCategoryPopcorn,
				IsActive: &a,
				Stock:    &s,
			}, nil
		},
		updateConcessionStockFn: func(_ context.Context, _ int64, stock int) error {
			current = stock
			return nil
		},
	}
	svc := NewService(db, repo, nil)

	// Both nil rejected before touching DB.
	if _, err := svc.UpdateComboStock(context.Background(), 1, ConcessionStockUpdateRequest{}); err == nil {
		t.Fatal("expected error when both stock and delta are nil")
	}

	// Delta +20 -> 25
	mock.ExpectBegin()
	mock.ExpectCommit()
	delta20 := 20
	resp, err := svc.UpdateComboStock(context.Background(), 1, ConcessionStockUpdateRequest{Delta: &delta20})
	if err != nil || resp.Stock != 25 {
		t.Fatalf("delta +20 got resp=%+v err=%v", resp, err)
	}

	// Delta -30 -> negative rejected and tx rolled back
	mock.ExpectBegin()
	mock.ExpectRollback()
	deltaNeg := -30
	if _, err := svc.UpdateComboStock(context.Background(), 1, ConcessionStockUpdateRequest{Delta: &deltaNeg}); err == nil {
		t.Fatal("expected error for negative resulting stock")
	} else {
		var be *domain.BusinessException
		if !errors.As(err, &be) || be.Message != "Số lượng tồn kho không thể nhỏ hơn 0" {
			t.Fatalf("unexpected error: %v", err)
		}
	}

	// Absolute stock=0 takes precedence over delta=+999
	mock.ExpectBegin()
	mock.ExpectCommit()
	absZero := 0
	deltaBig := 999
	resp, err = svc.UpdateComboStock(context.Background(), 1, ConcessionStockUpdateRequest{Stock: &absZero, Delta: &deltaBig})
	if err != nil || resp.Stock != 0 {
		t.Fatalf("absolute stock=0 precedence got resp=%+v err=%v", resp, err)
	}

	// Overflow past MaxInt32 rejected
	current = math.MaxInt32
	mock.ExpectBegin()
	mock.ExpectRollback()
	plusOne := 1
	if _, err := svc.UpdateComboStock(context.Background(), 1, ConcessionStockUpdateRequest{Delta: &plusOne}); err == nil {
		t.Fatal("expected overflow error past MaxInt32")
	} else {
		var be *domain.BusinessException
		if !errors.As(err, &be) || be.Message != "Số lượng tồn kho vượt quá giới hạn cho phép" {
			t.Fatalf("unexpected overflow error: %v", err)
		}
	}

	if lockedCalls != 4 {
		t.Fatalf("expected 4 FOR UPDATE lock acquisitions, got %d", lockedCalls)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestAdminComboService_DeleteSoftDeactivatesOrHardDeletes(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	active := true
	deactivatedID := int64(0)
	deletedID := int64(0)
	repo := &fakeRepo{
		getConcessionForUpdateFn: func(_ context.Context, id int64) (*ConcessionRecord, error) {
			if id == 2 {
				s := 12
				return &ConcessionRecord{ID: 2, Name: "Coca Lớn", Price: 35000, Category: domain.ConcessionCategoryDrink, IsActive: &active, Stock: &s}, nil
			}
			if id == 3 {
				s := 10
				return &ConcessionRecord{ID: 3, Name: "Snack Mới", Price: 25000, Category: domain.ConcessionCategorySnack, IsActive: &active, Stock: &s}, nil
			}
			return nil, nil
		},
		hasBookingConcessionsFn: func(_ context.Context, id int64) (bool, error) {
			return id == 2, nil
		},
		deactivateConcessionFn: func(_ context.Context, id int64) error {
			deactivatedID = id
			return nil
		},
		deleteConcessionFn: func(_ context.Context, id int64) error {
			deletedID = id
			return nil
		},
	}
	svc := NewService(db, repo, nil)

	mock.ExpectBegin()
	mock.ExpectCommit()
	hardRef, err := svc.DeleteCombo(context.Background(), 2)
	if err != nil || hardRef || deactivatedID != 2 || deletedID != 0 {
		t.Fatalf("referenced delete got hard=%v deactivated=%d deleted=%d err=%v", hardRef, deactivatedID, deletedID, err)
	}

	mock.ExpectBegin()
	mock.ExpectCommit()
	hardUnused, err := svc.DeleteCombo(context.Background(), 3)
	if err != nil || !hardUnused || deletedID != 3 {
		t.Fatalf("unused delete got hard=%v deleted=%d err=%v", hardUnused, deletedID, err)
	}

	mock.ExpectBegin()
	mock.ExpectRollback()
	if _, err := svc.DeleteCombo(context.Background(), 99); err == nil {
		t.Fatal("expected 404 for missing combo")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestAdminComboService_ListIncludesActiveAndInactiveSortedAndCoercesNullStock(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	tVal, fVal := true, false
	s5 := 5
	repo := &fakeRepo{
		listConcessionsFn: func(_ context.Context) ([]ConcessionRecord, error) {
			return []ConcessionRecord{
				{ID: 1, Name: "A", Price: 10, Category: domain.ConcessionCategoryCombo, IsActive: &tVal, Stock: &s5},
				{ID: 2, Name: "B", Price: 10, Category: domain.ConcessionCategoryDrink, IsActive: &fVal, Stock: nil},
			}, nil
		},
	}
	svc := NewService(db, repo, nil)
	got, err := svc.ListCombos(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != 1 || got[1].ID != 2 || got[1].Stock != 0 || got[1].IsActive == nil || *got[1].IsActive {
		t.Fatalf("unexpected list result: %+v", got)
	}
}

func TestAdminComboService_UpdatePreservesOmittedFieldsAndTrimsDescription(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	fVal := false
	s7 := 7
	repo := &fakeRepo{
		getConcessionForUpdateFn: func(_ context.Context, _ int64) (*ConcessionRecord, error) {
			a := fVal
			s := s7
			return &ConcessionRecord{ID: 1, Name: "Old", Price: 10000, Category: domain.ConcessionCategorySnack, IsActive: &a, Stock: &s}, nil
		},
		updateConcessionFn: func(_ context.Context, rec ConcessionRecord) error {
			if rec.IsActive == nil || *rec.IsActive {
				t.Errorf("expected omitted is_active=false preserved")
			}
			if rec.Stock == nil || *rec.Stock != 7 {
				t.Errorf("expected omitted stock=7 preserved, got %v", rec.Stock)
			}
			if rec.Description == nil || *rec.Description != "" {
				t.Errorf("expected whitespace-only description trimmed to empty string, got %v", rec.Description)
			}
			return nil
		},
	}
	svc := NewService(db, repo, nil)
	mock.ExpectBegin()
	mock.ExpectCommit()
	name := " New "
	desc := "   "
	price := adminvenue.WholeVND(20000)
	cat := domain.ConcessionCategoryCombo
	resp, err := svc.UpdateCombo(context.Background(), 1, ConcessionRequest{
		Name:        &name,
		Description: &desc,
		Price:       &price,
		Category:    &cat,
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Stock != 7 || resp.IsActive == nil || *resp.IsActive || resp.Name != "New" {
		t.Fatalf("unexpected resp: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}
