package adminops

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode"

	"cinema-hub-backend-go/internal/database"
	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/httpx"
	"cinema-hub-backend-go/internal/security"

	"github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
)

const (
	maxBCryptPasswordBytes = 72
	maxTopMoviesLimit      = 100
	defaultRoleUserSlug    = "ROLE_USER"
	defaultRoleUserName    = "Customer"
	mysqlErrDuplicateEntry = 1062
	msgPasswordTooLong     = "Mật khẩu không được vượt quá 72 byte"
	msgPriceConfigDup      = "Price config already exists for this day type, time slot, seat type and hall type"
	msgPromotionCodeDup    = "Promotion code already exists"
	msgEmailTaken          = "Email is already taken"
	msgPhoneTaken          = "Phone number is already taken"
)

// Option customizes optional Service settings.
type Option func(*Service)

// WithClock overrides the wall-clock source used by promotions, users, and dashboard analytics.
func WithClock(now func() time.Time) Option {
	return func(s *Service) {
		if now != nil {
			s.now = now
		}
	}
}

// Service implements all Wave 3B2 admin pricing, combo, promotion, user, and dashboard operations.
// Zero cache, mail, SSE, or cron dependencies exist on any of these 5 Java services.
type Service struct {
	db       *sql.DB
	repo     Repository
	password security.PasswordEncoder
	now      func() time.Time
}

// NewService creates a Wave 3B2 Service.
func NewService(db *sql.DB, repo Repository, password security.PasswordEncoder, opts ...Option) *Service {
	s := &Service{
		db:       db,
		repo:     repo,
		password: password,
		now:      time.Now,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

// --- Price Configs (5 endpoints) ---

func (s *Service) ListPriceConfigs(ctx context.Context) ([]PriceConfigResponse, error) {
	rows, err := s.repo.ListPriceConfigs(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]PriceConfigResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, toPriceConfigResponse(row))
	}
	return out, nil
}

func (s *Service) GetPriceConfigByID(ctx context.Context, id int32) (PriceConfigResponse, error) {
	row, err := s.repo.GetPriceConfigByID(ctx, id)
	if err != nil {
		return PriceConfigResponse{}, err
	}
	if row == nil {
		return PriceConfigResponse{}, domain.NewResourceNotFoundException(fmt.Sprintf("Price config not found: %d", id))
	}
	return toPriceConfigResponse(*row), nil
}

func (s *Service) CreatePriceConfig(ctx context.Context, req PriceConfigRequest) (PriceConfigResponse, error) {
	var resp PriceConfigResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		var rec PriceConfigRecord
		if err := s.applyPriceConfigRequest(txCtx, &rec, req); err != nil {
			return err
		}
		if err := s.validatePriceConfig(txCtx, &rec, nil); err != nil {
			return err
		}
		id, err := s.repo.CreatePriceConfig(txCtx, rec)
		if err != nil {
			if isMySQLDuplicateEntry(err) {
				return domain.NewConflictException(msgPriceConfigDup)
			}
			return err
		}
		rec.ID = id
		resp = toPriceConfigResponse(rec)
		return nil
	})
	return resp, err
}

func (s *Service) UpdatePriceConfig(ctx context.Context, id int32, req PriceConfigRequest) (PriceConfigResponse, error) {
	var resp PriceConfigResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		existing, err := s.repo.GetPriceConfigByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if existing == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Price config not found: %d", id))
		}
		if err := s.applyPriceConfigRequest(txCtx, existing, req); err != nil {
			return err
		}
		if err := s.validatePriceConfig(txCtx, existing, &id); err != nil {
			return err
		}
		if err := s.repo.UpdatePriceConfig(txCtx, *existing); err != nil {
			if isMySQLDuplicateEntry(err) {
				return domain.NewConflictException(msgPriceConfigDup)
			}
			return err
		}
		resp = toPriceConfigResponse(*existing)
		return nil
	})
	return resp, err
}

func (s *Service) DeletePriceConfig(ctx context.Context, id int32) error {
	return database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		existing, err := s.repo.GetPriceConfigByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if existing == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Price config not found: %d", id))
		}
		return s.repo.DeletePriceConfig(txCtx, id)
	})
}

func (s *Service) applyPriceConfigRequest(ctx context.Context, rec *PriceConfigRecord, req PriceConfigRequest) error {
	if req.DayType != nil {
		rec.DayType = *req.DayType
	}
	if req.TimeSlot != nil {
		rec.TimeSlot = *req.TimeSlot
	}
	if req.SeatTypeID != nil {
		exists, err := s.repo.SeatTypeExists(ctx, *req.SeatTypeID)
		if err != nil {
			return err
		}
		if !exists {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Seat type not found: %d", *req.SeatTypeID))
		}
		stID := *req.SeatTypeID
		rec.SeatTypeID = &stID
	}
	if req.HallType != nil {
		rec.HallType = *req.HallType
	}
	if req.SurchargeAmount != nil {
		v := int64(*req.SurchargeAmount)
		rec.SurchargeAmount = &v
	}
	return nil
}

func (s *Service) validatePriceConfig(ctx context.Context, rec *PriceConfigRecord, currentID *int32) error {
	if rec.DayType == "" || rec.TimeSlot == "" || rec.SeatTypeID == nil || rec.HallType == "" {
		return domain.NewBusinessException("dayType, timeSlot, seatTypeId and hallType are required")
	}
	if !rec.DayType.IsValid() || !rec.TimeSlot.IsValid() || !rec.HallType.IsValid() {
		return domain.NewBusinessException("dayType, timeSlot, seatTypeId and hallType are required")
	}
	if rec.SurchargeAmount == nil {
		zero := int64(0)
		rec.SurchargeAmount = &zero
	}
	if *rec.SurchargeAmount < 0 {
		return domain.NewBusinessException("surchargeAmount must be greater than or equal to 0")
	}
	var (
		dup bool
		err error
	)
	if currentID == nil {
		dup, err = s.repo.ExistsPriceConfigDuplicate(ctx, rec.DayType, rec.TimeSlot, *rec.SeatTypeID, rec.HallType)
	} else {
		dup, err = s.repo.ExistsPriceConfigDuplicateExclID(ctx, rec.DayType, rec.TimeSlot, *rec.SeatTypeID, rec.HallType, *currentID)
	}
	if err != nil {
		return err
	}
	if dup {
		return domain.NewConflictException(msgPriceConfigDup)
	}
	return nil
}

func toPriceConfigResponse(rec PriceConfigRecord) PriceConfigResponse {
	return PriceConfigResponse{
		ID:              rec.ID,
		DayType:         rec.DayType,
		TimeSlot:        rec.TimeSlot,
		SeatTypeID:      rec.SeatTypeID,
		HallType:        rec.HallType,
		SurchargeAmount: rec.SurchargeAmount,
	}
}

// --- Combos / Concessions (5 endpoints) ---

func (s *Service) ListCombos(ctx context.Context) ([]ConcessionResponse, error) {
	rows, err := s.repo.ListConcessions(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]ConcessionResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, toConcessionResponse(row))
	}
	return out, nil
}

func (s *Service) CreateCombo(ctx context.Context, req ConcessionRequest) (ConcessionResponse, error) {
	if err := validateComboBusinessFields(req); err != nil {
		return ConcessionResponse{}, err
	}
	initialStock := 0
	if req.Stock != nil {
		initialStock = *req.Stock
	}
	if initialStock < 0 {
		return ConcessionResponse{}, domain.NewBusinessException("Số lượng tồn kho không thể âm")
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	rec := ConcessionRecord{
		Name:        strings.TrimSpace(*req.Name),
		Description: trimPtrPreserveEmpty(req.Description),
		Price:       int64(*req.Price),
		ImageURL:    trimPtrBlankToNil(req.ImageURL),
		Category:    *req.Category,
		IsActive:    &active,
		Stock:       &initialStock,
	}

	var resp ConcessionResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		id, err := s.repo.CreateConcession(txCtx, rec)
		if err != nil {
			return err
		}
		rec.ID = id
		resp = toConcessionResponse(rec)
		return nil
	})
	return resp, err
}

func (s *Service) UpdateCombo(ctx context.Context, id int64, req ConcessionRequest) (ConcessionResponse, error) {
	var resp ConcessionResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		existing, err := s.repo.GetConcessionByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if existing == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Combo not found: %d", id))
		}
		if err := validateComboBusinessFields(req); err != nil {
			return err
		}
		existing.Name = strings.TrimSpace(*req.Name)
		existing.Description = trimPtrPreserveEmpty(req.Description)
		existing.Price = int64(*req.Price)
		existing.ImageURL = trimPtrBlankToNil(req.ImageURL)
		existing.Category = *req.Category
		if req.IsActive != nil {
			v := *req.IsActive
			existing.IsActive = &v
		}
		if req.Stock != nil {
			if *req.Stock < 0 {
				return domain.NewBusinessException("Số lượng tồn kho không thể âm")
			}
			v := *req.Stock
			existing.Stock = &v
		}
		if err := s.repo.UpdateConcession(txCtx, *existing); err != nil {
			return err
		}
		resp = toConcessionResponse(*existing)
		return nil
	})
	return resp, err
}

func (s *Service) UpdateComboStock(ctx context.Context, id int64, req ConcessionStockUpdateRequest) (ConcessionResponse, error) {
	if req.Stock == nil && req.Delta == nil {
		return ConcessionResponse{}, domain.NewBusinessException("Cần cung cấp số lượng tồn kho mới hoặc mức điều chỉnh")
	}

	var resp ConcessionResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		existing, err := s.repo.GetConcessionByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if existing == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Combo not found: %d", id))
		}
		currentStock := 0
		if existing.Stock != nil {
			currentStock = *existing.Stock
		}

		var nextStock int
		if req.Stock != nil {
			nextStock = *req.Stock
		} else {
			sum, ok := safeAddInt64(int64(currentStock), int64(*req.Delta))
			if !ok {
				if *req.Delta < 0 {
					return domain.NewBusinessException("Số lượng tồn kho không thể nhỏ hơn 0")
				}
				return domain.NewBusinessException("Số lượng tồn kho vượt quá giới hạn cho phép")
			}
			if sum > math.MaxInt32 {
				return domain.NewBusinessException("Số lượng tồn kho vượt quá giới hạn cho phép")
			}
			if sum < 0 {
				return domain.NewBusinessException("Số lượng tồn kho không thể nhỏ hơn 0")
			}
			nextStock = int(sum)
		}
		if nextStock < 0 {
			return domain.NewBusinessException("Số lượng tồn kho không thể nhỏ hơn 0")
		}
		if nextStock > math.MaxInt32 {
			return domain.NewBusinessException("Số lượng tồn kho vượt quá giới hạn cho phép")
		}

		if err := s.repo.UpdateConcessionStock(txCtx, id, nextStock); err != nil {
			return err
		}
		existing.Stock = &nextStock
		resp = toConcessionResponse(*existing)
		return nil
	})
	return resp, err
}

// DeleteCombo soft-deactivates when referenced by booking_concessions (returns false),
// and hard-deletes otherwise (returns true), mirroring ComboServiceImpl.deleteCombo.
func (s *Service) DeleteCombo(ctx context.Context, id int64) (bool, error) {
	var hardDeleted bool
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		existing, err := s.repo.GetConcessionByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if existing == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Combo not found: %d", id))
		}
		used, err := s.repo.HasBookingConcessions(txCtx, id)
		if err != nil {
			return err
		}
		if used {
			if err := s.repo.DeactivateConcession(txCtx, id); err != nil {
				return err
			}
			hardDeleted = false
			return nil
		}
		if err := s.repo.DeleteConcession(txCtx, id); err != nil {
			return err
		}
		hardDeleted = true
		return nil
	})
	return hardDeleted, err
}

func validateComboBusinessFields(req ConcessionRequest) error {
	if req.Name == nil || strings.TrimSpace(*req.Name) == "" {
		return domain.NewBusinessException("Tên combo không được để trống")
	}
	if req.Price == nil || *req.Price < 0 {
		return domain.NewBusinessException("Giá combo không được âm")
	}
	if req.Category == nil || !req.Category.IsValid() {
		return domain.NewBusinessException("Danh mục combo không được để trống")
	}
	return nil
}

func toConcessionResponse(rec ConcessionRecord) ConcessionResponse {
	stock := 0
	if rec.Stock != nil {
		stock = *rec.Stock
	}
	return ConcessionResponse{
		ID:          rec.ID,
		Name:        rec.Name,
		Description: rec.Description,
		Price:       rec.Price,
		ImageURL:    rec.ImageURL,
		Category:    rec.Category,
		IsActive:    rec.IsActive,
		Stock:       stock,
	}
}

// --- Promotions (5 endpoints) ---

func (s *Service) ListPromotions(ctx context.Context) ([]PromotionResponse, error) {
	rows, err := s.repo.ListPromotions(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]PromotionResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, toPromotionResponse(row))
	}
	return out, nil
}

func (s *Service) GetPromotionByID(ctx context.Context, id int64) (PromotionResponse, error) {
	row, err := s.repo.GetPromotionByID(ctx, id)
	if err != nil {
		return PromotionResponse{}, err
	}
	if row == nil {
		return PromotionResponse{}, domain.NewResourceNotFoundException(fmt.Sprintf("Promotion not found: %d", id))
	}
	return toPromotionResponse(*row), nil
}

func (s *Service) CreatePromotion(ctx context.Context, req PromotionRequest) (PromotionResponse, error) {
	if req.Code == nil || strings.TrimSpace(*req.Code) == "" {
		return PromotionResponse{}, domain.NewBusinessException("Promotion code is required")
	}
	if req.DiscountType == nil || !req.DiscountType.IsValid() {
		return PromotionResponse{}, domain.NewBusinessException("discountType is required")
	}
	if req.DiscountValue == nil {
		return PromotionResponse{}, domain.NewBusinessException("discountValue is required")
	}
	var resp PromotionResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		var rec PromotionRecord
		applyPromotionRequest(&rec, req, true)
		zero := 0
		rec.UsedCount = &zero
		if err := s.validatePromotion(txCtx, &rec, nil); err != nil {
			return err
		}
		now := s.now()
		rec.CreatedAt = &now
		id, err := s.repo.CreatePromotion(txCtx, rec)
		if err != nil {
			if isMySQLDuplicateEntry(err) {
				return domain.NewConflictException(msgPromotionCodeDup)
			}
			return err
		}
		rec.ID = id
		zeroVer := int64(0)
		rec.Version = &zeroVer
		resp = toPromotionResponse(rec)
		return nil
	})
	return resp, err
}

func (s *Service) UpdatePromotion(ctx context.Context, id int64, req PromotionRequest) (PromotionResponse, error) {
	var resp PromotionResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		existing, err := s.repo.GetPromotionByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if existing == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Promotion not found: %d", id))
		}
		if existing.Version == nil || existing.UsedCount == nil {
			if err := s.repo.InitPromotionCountersIfNull(txCtx, id); err != nil {
				return err
			}
			if existing.Version == nil {
				zeroVer := int64(0)
				existing.Version = &zeroVer
			}
			if existing.UsedCount == nil {
				zeroUsed := 0
				existing.UsedCount = &zeroUsed
			}
		}
		applyPromotionRequest(existing, req, false)
		if err := s.validatePromotion(txCtx, existing, &id); err != nil {
			return err
		}
		if err := s.repo.UpdatePromotion(txCtx, *existing); err != nil {
			if isMySQLDuplicateEntry(err) {
				return domain.NewConflictException(msgPromotionCodeDup)
			}
			return err
		}
		resp = toPromotionResponse(*existing)
		return nil
	})
	return resp, err
}

func (s *Service) DeletePromotion(ctx context.Context, id int64) error {
	return database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		existing, err := s.repo.GetPromotionByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if existing == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Promotion not found: %d", id))
		}
		return s.repo.DeletePromotion(txCtx, id)
	})
}

func applyPromotionRequest(rec *PromotionRecord, req PromotionRequest, isCreate bool) {
	if req.Code != nil {
		rec.Code = strings.ToUpper(strings.TrimSpace(*req.Code))
	}
	if req.ClearDescription {
		rec.Description = nil
	} else if req.Description != nil {
		v := *req.Description
		rec.Description = &v
	}
	if req.DiscountType != nil {
		rec.DiscountType = *req.DiscountType
	}
	if req.DiscountValue != nil {
		rec.DiscountValue = int64(*req.DiscountValue)
	}
	if req.ClearMinOrderValue {
		rec.MinOrderValue = nil
	} else if req.MinOrderValue != nil {
		v := int64(*req.MinOrderValue)
		rec.MinOrderValue = &v
	}
	if req.ClearMaxDiscount {
		rec.MaxDiscount = nil
	} else if req.MaxDiscount != nil {
		v := int64(*req.MaxDiscount)
		rec.MaxDiscount = &v
	}
	if req.ClearUsageLimit {
		rec.UsageLimit = nil
	} else if req.UsageLimit != nil {
		v := *req.UsageLimit
		rec.UsageLimit = &v
	}
	if isCreate {
		zero := 0
		rec.UsedCount = &zero
	}
	if req.StartTime != nil {
		rec.StartTime = req.StartTime.Time
	}
	if req.EndTime != nil {
		rec.EndTime = req.EndTime.Time
	}
	if req.IsActive != nil {
		v := *req.IsActive
		rec.IsActive = &v
	}
}

func (s *Service) validatePromotion(ctx context.Context, rec *PromotionRecord, currentID *int64) error {
	if strings.TrimSpace(rec.Code) == "" {
		return domain.NewBusinessException("Promotion code is required")
	}
	if len([]rune(strings.TrimSpace(rec.Code))) > 50 {
		return domain.NewBusinessException("Promotion code must not exceed 50 characters")
	}
	if rec.Description != nil && len([]rune(*rec.Description)) > 255 {
		return domain.NewBusinessException("Promotion description must not exceed 255 characters")
	}
	if rec.DiscountType == "" || !rec.DiscountType.IsValid() {
		return domain.NewBusinessException("discountType is required")
	}
	if rec.DiscountValue <= 0 {
		return domain.NewBusinessException("discountValue must be greater than 0")
	}
	if rec.DiscountType == domain.DiscountTypePercent && rec.DiscountValue > 100 {
		return domain.NewBusinessException("PERCENT discountValue must not exceed 100")
	}
	if rec.MinOrderValue != nil && *rec.MinOrderValue < 0 {
		return domain.NewBusinessException("minOrderValue must be greater than or equal to 0")
	}
	if rec.MaxDiscount != nil && *rec.MaxDiscount <= 0 {
		return domain.NewBusinessException("maxDiscount must be greater than 0")
	}
	if rec.StartTime.IsZero() || rec.EndTime.IsZero() {
		return domain.NewBusinessException("startTime and endTime are required")
	}
	if !rec.EndTime.After(rec.StartTime) {
		return domain.NewBusinessException("endTime must be after startTime")
	}
	if rec.UsageLimit != nil && *rec.UsageLimit < 0 {
		return domain.NewBusinessException("usageLimit must be greater than or equal to 0")
	}
	if rec.UsedCount != nil && *rec.UsedCount < 0 {
		return domain.NewBusinessException("usedCount must be greater than or equal to 0")
	}
	if rec.UsedCount == nil {
		zero := 0
		rec.UsedCount = &zero
	}
	if rec.UsageLimit != nil && *rec.UsedCount > *rec.UsageLimit {
		return domain.NewBusinessException("usedCount must not exceed usageLimit")
	}
	if rec.IsActive == nil {
		active := true
		rec.IsActive = &active
	}
	var (
		dup bool
		err error
	)
	if currentID == nil {
		dup, err = s.repo.ExistsPromotionCode(ctx, rec.Code)
	} else {
		dup, err = s.repo.ExistsPromotionCodeExclID(ctx, rec.Code, *currentID)
	}
	if err != nil {
		return err
	}
	if dup {
		return domain.NewConflictException(msgPromotionCodeDup)
	}
	return nil
}

func toPromotionResponse(rec PromotionRecord) PromotionResponse {
	usedCount := 0
	if rec.UsedCount != nil {
		usedCount = *rec.UsedCount
	}
	return PromotionResponse{
		ID:            rec.ID,
		Code:          rec.Code,
		Description:   rec.Description,
		DiscountType:  rec.DiscountType,
		DiscountValue: rec.DiscountValue,
		MinOrderValue: rec.MinOrderValue,
		MaxDiscount:   rec.MaxDiscount,
		UsageLimit:    rec.UsageLimit,
		UsedCount:     usedCount,
		StartTime:     httpx.FormatTimestamp(rec.StartTime),
		EndTime:       httpx.FormatTimestamp(rec.EndTime),
		IsActive:      rec.IsActive,
		CreatedAt:     formatNullTimestamp(rec.CreatedAt),
	}
}

// --- Users (7 endpoints) ---

func (s *Service) ListUsers(ctx context.Context) ([]UserResponse, error) {
	rows, err := s.repo.ListUsers(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]UserResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, toUserResponse(row))
	}
	return out, nil
}

func (s *Service) GetUserByID(ctx context.Context, id int64) (UserResponse, error) {
	row, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		return UserResponse{}, err
	}
	if row == nil {
		return UserResponse{}, domain.NewResourceNotFoundException(fmt.Sprintf("User not found: %d", id))
	}
	return toUserResponse(*row), nil
}

func (s *Service) CreateUser(ctx context.Context, req UserRequest) (UserResponse, error) {
	if req.Password == nil || strings.TrimSpace(*req.Password) == "" {
		return UserResponse{}, domain.NewBusinessException("Password is required")
	}
	if len([]rune(*req.Password)) < 8 {
		return UserResponse{}, domain.NewBusinessException("Password must be at least 8 characters")
	}
	normalizedEmail := ""
	if req.Email != nil {
		normalizedEmail = strings.ToLower(strings.TrimSpace(*req.Email))
	}
	if normalizedEmail == "" || !strings.Contains(normalizedEmail, "@") || strings.ContainsAny(normalizedEmail, " \t\r\n") {
		return UserResponse{}, domain.NewBusinessException("Valid email is required")
	}
	if req.FullName == nil || strings.TrimSpace(*req.FullName) == "" {
		return UserResponse{}, domain.NewBusinessException("Full name is required")
	}
	if len([]byte(*req.Password)) > maxBCryptPasswordBytes {
		return UserResponse{}, domain.NewBusinessException(msgPasswordTooLong)
	}
	normalizedPhone := normalizePhone(req.Phone)

	var resp UserResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		emailExists, err := s.repo.ExistsUserByEmail(txCtx, normalizedEmail)
		if err != nil {
			return err
		}
		if emailExists {
			return domain.NewConflictException(msgEmailTaken)
		}
		if normalizedPhone != nil {
			phoneExists, err := s.repo.ExistsUserByPhone(txCtx, *normalizedPhone)
			if err != nil {
				return err
			}
			if phoneExists {
				return domain.NewConflictException(msgPhoneTaken)
			}
		}

		userRole, err := s.ensureRoleUser(txCtx)
		if err != nil {
			return err
		}

		passwordHash, err := s.hashPassword(*req.Password)
		if err != nil {
			return err
		}

		active := true
		if req.IsActive != nil {
			active = *req.IsActive
		}
		rec := UserRecord{
			Email:    normalizedEmail,
			Phone:    normalizedPhone,
			IsActive: &active,
			Roles:    []RoleRecord{userRole},
		}
		if req.FullName != nil {
			rec.FullName = *req.FullName
		}
		if req.AvatarURL != nil {
			v := *req.AvatarURL
			rec.AvatarURL = &v
		}
		if req.DateOfBirth != nil {
			d := req.DateOfBirth.Time
			rec.DateOfBirth = &d
		}
		if req.Gender != nil {
			g := *req.Gender
			rec.Gender = &g
		}

		now := s.now()
		id, err := s.repo.CreateUser(txCtx, rec, passwordHash, now)
		if err != nil {
			if mapped := mapUserDuplicateErr(err, true); mapped != nil {
				return mapped
			}
			return err
		}
		if err := s.repo.AssignUserRole(txCtx, id, userRole.ID); err != nil {
			return err
		}
		rec.ID = id
		rec.CreatedAt = &now
		rec.UpdatedAt = &now
		resp = toUserResponse(rec)
		return nil
	})
	return resp, err
}

func (s *Service) UpdateUser(ctx context.Context, actorID *int64, id int64, req UserRequest) (UserResponse, error) {
	var resp UserResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		existing, err := s.repo.GetUserByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if existing == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("User not found: %d", id))
		}
		if actorID != nil && *actorID == id && req.IsActive != nil && !*req.IsActive {
			return domain.NewBusinessException("Cannot deactivate your own account")
		}
		existingRoles, err := s.repo.ListUserRolesByUserID(txCtx, id)
		if err != nil {
			return err
		}
		existing.Roles = existingRoles
		if req.IsActive != nil && !*req.IsActive && hasAdminRole(existingRoles) {
			remaining, err := s.repo.CountActiveAdminsForUpdate(txCtx, id)
			if err != nil {
				return err
			}
			if remaining == 0 {
				return domain.NewBusinessException("Cannot deactivate the last active ADMIN account")
			}
		}

		var normalizedEmail *string
		if req.Email != nil {
			e := strings.ToLower(strings.TrimSpace(*req.Email))
			if e == "" || !strings.Contains(e, "@") || strings.ContainsAny(e, " \t\r\n") {
				return domain.NewBusinessException("Valid email is required")
			}
			normalizedEmail = &e
			if !strings.EqualFold(e, existing.Email) {
				exists, err := s.repo.ExistsUserByEmail(txCtx, e)
				if err != nil {
					return err
				}
				if exists {
					return domain.NewConflictException(msgEmailTaken)
				}
			}
		}
		if req.Phone != nil {
			np := normalizePhone(req.Phone)
			if np != nil && (existing.Phone == nil || *np != *existing.Phone) {
				exists, err := s.repo.ExistsUserByPhone(txCtx, *np)
				if err != nil {
					return err
				}
				if exists {
					return domain.NewConflictException(msgPhoneTaken)
				}
			}
		}
		if req.FullName != nil && strings.TrimSpace(*req.FullName) == "" {
			return domain.NewBusinessException("Full name cannot be blank")
		}
		if req.AvatarURL != nil && len([]rune(*req.AvatarURL)) > 500 {
			return domain.NewBusinessException("Avatar URL must not exceed 500 characters")
		}

		var passwordHash *string
		if req.Password != nil && strings.TrimSpace(*req.Password) != "" {
			if len([]rune(*req.Password)) < 8 {
				return domain.NewBusinessException("Password must be at least 8 characters")
			}
			if len([]byte(*req.Password)) > maxBCryptPasswordBytes {
				return domain.NewBusinessException(msgPasswordTooLong)
			}
			hashed, err := s.hashPassword(*req.Password)
			if err != nil {
				return err
			}
			passwordHash = &hashed
		}

		wasActive := existing.IsActive != nil && *existing.IsActive
		if normalizedEmail != nil {
			existing.Email = *normalizedEmail
		}
		if req.Phone != nil {
			existing.Phone = normalizePhone(req.Phone)
		}
		if req.FullName != nil {
			existing.FullName = *req.FullName
		}
		if req.AvatarURL != nil {
			v := *req.AvatarURL
			existing.AvatarURL = &v
		}
		if req.DateOfBirth != nil {
			d := req.DateOfBirth.Time
			existing.DateOfBirth = &d
		}
		if req.Gender != nil {
			g := *req.Gender
			existing.Gender = &g
		}
		if req.IsActive != nil {
			v := *req.IsActive
			existing.IsActive = &v
		}

		now := s.now()
		if err := s.repo.UpdateUser(txCtx, *existing, passwordHash, now); err != nil {
			if mapped := mapUserDuplicateErr(err, true); mapped != nil {
				return mapped
			}
			return err
		}
		existing.UpdatedAt = &now

		nextActive := existing.IsActive != nil && *existing.IsActive
		if (wasActive && !nextActive) || passwordHash != nil {
			if err := s.repo.RevokeRefreshTokensByUserID(txCtx, id); err != nil {
				return err
			}
		}

		roles, err := s.repo.ListUserRolesByUserID(txCtx, id)
		if err != nil {
			return err
		}
		existing.Roles = roles
		resp = toUserResponse(*existing)
		return nil
	})
	return resp, err
}

func (s *Service) DeleteUser(ctx context.Context, actorID *int64, id int64) error {
	if actorID != nil && *actorID == id {
		return domain.NewBusinessException("Cannot delete your own account")
	}
	return database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		existing, err := s.repo.GetUserByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if existing == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("User not found: %d", id))
		}
		roles, err := s.repo.ListUserRolesByUserID(txCtx, id)
		if err != nil {
			return err
		}
		if hasAdminRole(roles) {
			remaining, err := s.repo.CountActiveAdminsForUpdate(txCtx, id)
			if err != nil {
				return err
			}
			if remaining == 0 {
				return domain.NewBusinessException("Cannot delete the last active ADMIN account")
			}
		}
		if err := s.repo.RevokeRefreshTokensByUserID(txCtx, id); err != nil {
			return err
		}
		if err := s.repo.DeleteUserRolesByUserID(txCtx, id); err != nil {
			return err
		}
		return s.repo.DeleteUser(txCtx, id)
	})
}

func (s *Service) BanUser(ctx context.Context, actorID *int64, id int64) (UserResponse, error) {
	if actorID != nil && *actorID == id {
		return UserResponse{}, domain.NewBusinessException("Cannot ban your own account")
	}
	var resp UserResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		existing, err := s.repo.GetUserByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if existing == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("User not found: %d", id))
		}
		roles, err := s.repo.ListUserRolesByUserID(txCtx, id)
		if err != nil {
			return err
		}
		if hasAdminRole(roles) {
			remaining, err := s.repo.CountActiveAdminsForUpdate(txCtx, id)
			if err != nil {
				return err
			}
			if remaining == 0 {
				return domain.NewBusinessException("Cannot ban the last active ADMIN account")
			}
		}
		now := s.now()
		if err := s.repo.SetUserActive(txCtx, id, false, now); err != nil {
			return err
		}
		if err := s.repo.RevokeRefreshTokensByUserID(txCtx, id); err != nil {
			return err
		}
		active := false
		existing.IsActive = &active
		existing.UpdatedAt = &now
		existing.Roles = roles
		resp = toUserResponse(*existing)
		return nil
	})
	return resp, err
}

func (s *Service) UnbanUser(ctx context.Context, id int64) (UserResponse, error) {
	var resp UserResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		existing, err := s.repo.GetUserByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if existing == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("User not found: %d", id))
		}
		now := s.now()
		if err := s.repo.SetUserActive(txCtx, id, true, now); err != nil {
			return err
		}
		roles, err := s.repo.ListUserRolesByUserID(txCtx, id)
		if err != nil {
			return err
		}
		active := true
		existing.IsActive = &active
		existing.UpdatedAt = &now
		existing.Roles = roles
		resp = toUserResponse(*existing)
		return nil
	})
	return resp, err
}

func (s *Service) ensureRoleUser(ctx context.Context) (RoleRecord, error) {
	role, err := s.repo.FindRoleBySlug(ctx, defaultRoleUserSlug)
	if err != nil {
		return RoleRecord{}, err
	}
	if role != nil {
		return *role, nil
	}
	roleID, err := s.repo.CreateRole(ctx, defaultRoleUserName, defaultRoleUserSlug)
	if err != nil {
		if isMySQLDuplicateEntry(err) {
			role, retryErr := s.repo.FindRoleBySlug(ctx, defaultRoleUserSlug)
			if retryErr != nil {
				return RoleRecord{}, retryErr
			}
			if role != nil {
				return *role, nil
			}
		}
		return RoleRecord{}, err
	}
	return RoleRecord{ID: roleID, Name: defaultRoleUserName, Slug: defaultRoleUserSlug}, nil
}

func (s *Service) hashPassword(raw string) (string, error) {
	if s.password == nil {
		return "", errors.New("password encoder is not configured")
	}
	hashed, err := s.password.Hash(raw)
	if err != nil {
		if errors.Is(err, bcrypt.ErrPasswordTooLong) {
			return "", domain.NewBusinessException(msgPasswordTooLong)
		}
		return "", err
	}
	return hashed, nil
}

func toUserResponse(rec UserRecord) UserResponse {
	primary := selectPrimaryRole(rec.Roles)
	var (
		roleID   *int
		roleSlug *string
	)
	if primary != nil {
		id := primary.ID
		slug := primary.Slug
		roleID = &id
		roleSlug = &slug
	}
	return UserResponse{
		ID:              rec.ID,
		Email:           rec.Email,
		Phone:           rec.Phone,
		FullName:        rec.FullName,
		AvatarURL:       rec.AvatarURL,
		DateOfBirth:     formatNullDate(rec.DateOfBirth),
		Gender:          rec.Gender,
		RoleID:          roleID,
		IsActive:        rec.IsActive,
		EmailVerifiedAt: formatNullTimestamp(rec.EmailVerifiedAt),
		LastLoginAt:     formatNullTimestamp(rec.LastLoginAt),
		CreatedAt:       formatNullTimestamp(rec.CreatedAt),
		UpdatedAt:       formatNullTimestamp(rec.UpdatedAt),
		Role:            roleSlug,
	}
}

func hasAdminRole(roles []RoleRecord) bool {
	for _, r := range roles {
		if strings.EqualFold(r.Slug, "ROLE_ADMIN") {
			return true
		}
	}
	return false
}

func selectPrimaryRole(roles []RoleRecord) *RoleRecord {
	if len(roles) == 0 {
		return nil
	}
	for i := range roles {
		if strings.EqualFold(roles[i].Slug, "ROLE_ADMIN") {
			return &roles[i]
		}
	}
	for i := range roles {
		if strings.EqualFold(roles[i].Slug, "ROLE_STAFF") {
			return &roles[i]
		}
	}
	return &roles[0]
}

// --- Dashboard Analytics (2 endpoints) ---

func (s *Service) GetRevenueLast7Days(ctx context.Context) ([]RevenuePoint, error) {
	now := s.now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	from := today.AddDate(0, 0, -6)
	toExclusive := today.AddDate(0, 0, 1)

	rows, err := s.repo.FindRevenueGroupedByDate(ctx, "SUCCESS", from, toExclusive)
	if err != nil {
		return nil, err
	}
	byDate := make(map[string]int64, len(rows))
	for _, row := range rows {
		if row.Date != "" {
			byDate[row.Date] = row.Revenue
		}
	}

	out := make([]RevenuePoint, 0, 7)
	for i := 0; i < 7; i++ {
		dateKey := from.AddDate(0, 0, i).Format(localDateDBLayout)
		out = append(out, RevenuePoint{
			Date:    dateKey,
			Revenue: byDate[dateKey],
		})
	}
	return out, nil
}

func (s *Service) GetTopMovies(ctx context.Context, limit int) ([]TopMovieItem, error) {
	safeLimit := limit
	if safeLimit < 1 {
		safeLimit = 1
	} else if safeLimit > maxTopMoviesLimit {
		safeLimit = maxTopMoviesLimit
	}
	rows, err := s.repo.FindTopMoviesByTicketCount(ctx, safeLimit)
	if err != nil {
		return nil, err
	}
	out := make([]TopMovieItem, 0, len(rows))
	for _, row := range rows {
		out = append(out, TopMovieItem{
			MovieID:     row.MovieID,
			Title:       row.Title,
			TicketCount: row.TicketCount,
			Revenue:     row.Revenue,
		})
	}
	return out, nil
}

// --- Helpers ---

func normalizePhone(raw *string) *string {
	if raw == nil {
		return nil
	}
	var b strings.Builder
	b.Grow(len(*raw))
	for _, r := range *raw {
		if !unicode.IsSpace(r) {
			b.WriteRune(r)
		}
	}
	stripped := b.String()
	if stripped == "" {
		return nil
	}
	return &stripped
}

func trimPtrPreserveEmpty(raw *string) *string {
	if raw == nil {
		return nil
	}
	v := strings.TrimSpace(*raw)
	return &v
}

func trimPtrBlankToNil(raw *string) *string {
	if raw == nil {
		return nil
	}
	v := strings.TrimSpace(*raw)
	if v == "" {
		return nil
	}
	return &v
}

func isMySQLDuplicateEntry(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == mysqlErrDuplicateEntry
}

func mapUserDuplicateErr(err error, includePhone bool) error {
	var mysqlErr *mysql.MySQLError
	if !errors.As(err, &mysqlErr) || mysqlErr.Number != mysqlErrDuplicateEntry {
		return nil
	}
	msg := strings.ToLower(mysqlErr.Message)
	switch {
	case strings.Contains(msg, "uk6dotkott2kjsp8vw4d0m25fb7") || strings.Contains(msg, "email"):
		return domain.NewConflictException(msgEmailTaken)
	case includePhone && (strings.Contains(msg, "ukdu5v5sr43g5bfnji4vb8hg5s3") || strings.Contains(msg, "phone")):
		return domain.NewConflictException(msgPhoneTaken)
	default:
		return nil
	}
}

func safeAddInt64(a, b int64) (int64, bool) {
	if b > 0 && a > math.MaxInt64-b {
		return 0, false
	}
	if b < 0 && a < math.MinInt64-b {
		return 0, false
	}
	return a + b, true
}
