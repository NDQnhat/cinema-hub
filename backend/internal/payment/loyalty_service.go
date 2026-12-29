package payment

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"math/big"
	"strings"
	"time"
	"unicode/utf8"

	"cinema-hub-backend-go/internal/booking"
	"cinema-hub-backend-go/internal/database"
	"cinema-hub-backend-go/internal/domain"

	"github.com/go-sql-driver/mysql"
)

// LoyaltyServiceOption customizes optional LoyaltyService settings.
type LoyaltyServiceOption func(*LoyaltyService)

// WithLoyaltyNow overrides the wall clock used by LoyaltyService.
func WithLoyaltyNow(nowFn func() time.Time) LoyaltyServiceOption {
	return func(s *LoyaltyService) {
		if nowFn != nil {
			s.now = nowFn
		}
	}
}

// LoyaltyService implements MembershipServiceImpl.java HTTP operations using exact big.Int math.
type LoyaltyService struct {
	db   *sql.DB
	repo Repository
	log  *slog.Logger
	now  func() time.Time
}

// NewLoyaltyService constructs a LoyaltyService.
func NewLoyaltyService(db *sql.DB, repo Repository, log *slog.Logger, opts ...LoyaltyServiceOption) *LoyaltyService {
	if log == nil {
		log = slog.Default()
	}
	s := &LoyaltyService{
		db:   db,
		repo: repo,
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

// GetConfig returns the singleton loyalty_configs row (auto-inserting defaults if absent).
func (s *LoyaltyService) GetConfig(ctx context.Context) (*LoyaltyConfigResponse, error) {
	var resp *LoyaltyConfigResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		cfg, err := s.getOrCreateConfigTx(txCtx)
		if err != nil {
			return err
		}
		mapped := mapLoyaltyConfigResponse(cfg)
		resp = &mapped
		return nil
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// UpdateConfig validates strict Silver < Gold < Platinum thresholds and updates row id = 1.
func (s *LoyaltyService) UpdateConfig(ctx context.Context, req *LoyaltyConfigRequest) (*LoyaltyConfigResponse, error) {
	parsed, err := req.Validate()
	if err != nil {
		return nil, err
	}
	if err := validateTierOrdering(parsed); err != nil {
		return nil, err
	}

	var resp *LoyaltyConfigResponse
	err = database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		now := s.now()
		if err := s.repo.InsertDefaultLoyaltyConfig(txCtx, booking.DefaultLoyaltyConfig(), now); err != nil {
			return err
		}
		next := booking.LoyaltyConfigRecord{
			ID:                 loyaltyConfigSingletonID,
			VNDPerPoint:        parsed.VNDPerPoint,
			PointRedeemVND:     parsed.PointRedeemVND,
			MaxRedeemPercent:   parsed.MaxRedeemPercent,
			SilverMinPoints:    parsed.SilverMinPoints,
			SilverMinSpend:     parsed.SilverMinSpend,
			SilverMinTickets:   parsed.SilverMinTickets,
			SilverMultBps:      parsed.SilverMultBps,
			GoldMinPoints:      parsed.GoldMinPoints,
			GoldMinSpend:       parsed.GoldMinSpend,
			GoldMinTickets:     parsed.GoldMinTickets,
			GoldMultBps:        parsed.GoldMultBps,
			PlatinumMinPoints:  parsed.PlatinumMinPoints,
			PlatinumMinSpend:   parsed.PlatinumMinSpend,
			PlatinumMinTickets: parsed.PlatinumMinTickets,
			PlatinumMultBps:    parsed.PlatinumMultBps,
		}
		if err := s.repo.UpdateLoyaltyConfig(txCtx, next, now); err != nil {
			return err
		}
		_ = s.repo.InsertAuditLog(txCtx, AuditLogRecord{
			Action:     "LOYALTY_CONFIG_UPDATED",
			EntityName: "loyalty_configs",
			EntityID:   loyaltyConfigSingletonID,
			NewData:    marshalAuditJSON(map[string]any{"vnd_per_point": next.VNDPerPoint, "point_redeem_value_vnd": next.PointRedeemVND, "max_redeem_percent": next.MaxRedeemPercent}),
			CreatedAt:  now,
		})
		mapped := mapLoyaltyConfigResponse(LoyaltyConfigRecord{
			LoyaltyConfigRecord: next,
			UpdatedAt:           &now,
		})
		resp = &mapped
		return nil
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// GetMyProfile returns userID's loyalty profile (auto-creating BRONZE row if missing).
func (s *LoyaltyService) GetMyProfile(ctx context.Context, userID int64) (*LoyaltyProfileResponse, error) {
	var resp *LoyaltyProfileResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		user, err := s.repo.FindUserByID(txCtx, userID)
		if err != nil {
			return err
		}
		if user == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Không tìm thấy người dùng: %d", userID))
		}
		cfg, err := s.getOrCreateConfigTx(txCtx)
		if err != nil {
			return err
		}
		profile, err := s.getOrCreateProfileTx(txCtx, userID, false)
		if err != nil {
			return err
		}
		mapped := buildLoyaltyProfileResponse(*profile, cfg)
		resp = &mapped
		return nil
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// GetMyHistory returns paginated point_logs with clamped page >= 0, size 1..100, and overflow guard.
func (s *LoyaltyService) GetMyHistory(ctx context.Context, userID int64, page, size int) ([]PointLogResponse, error) {
	safePage := max(0, page)
	safeSize := min(max(1, size), 100)
	if safePage > math.MaxInt/safeSize {
		return []PointLogResponse{}, nil
	}
	offset := safePage * safeSize
	rows, err := s.repo.FindPointLogsByUserID(ctx, userID, safeSize, offset)
	if err != nil {
		return nil, err
	}
	out := make([]PointLogResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, PointLogResponse{
			ID:           r.ID,
			BookingID:    r.BookingID,
			BookingCode:  r.BookingCode,
			ChangeAmount: r.ChangeAmount,
			ActionType:   r.ActionType,
			Reason:       r.Reason,
			CreatedAt:    formatTimePtr(r.CreatedAt),
		})
	}
	return out, nil
}

// RedeemPointsForBooking locks bookings -> loyalty_points and applies exact big.Int redemption math.
func (s *LoyaltyService) RedeemPointsForBooking(ctx context.Context, bookingID, userID int64, pointsToUse int) (*LoyaltyRedeemResponse, error) {
	if pointsToUse <= 0 {
		return nil, domain.NewBusinessException("Số điểm quy đổi phải lớn hơn 0")
	}

	var resp *LoyaltyRedeemResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		b, err := s.repo.LockBookingByID(txCtx, bookingID)
		if err != nil {
			return err
		}
		if b == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Không tìm thấy đơn đặt vé: %d", bookingID))
		}
		if b.UserID == nil || *b.UserID != userID {
			return domain.NewForbiddenException("Bạn không có quyền sử dụng điểm cho đơn đặt vé này")
		}
		if b.Status != domain.BookingStatusPending && b.Status != domain.BookingStatusConfirmed {
			return domain.NewBusinessException("Chỉ có thể đổi điểm trước khi thanh toán")
		}
		now := s.now()
		if !b.ExpiresAt.IsZero() && !b.ExpiresAt.After(now) {
			return domain.NewBusinessException("Đơn đặt vé đã hết hạn")
		}
		if b.PointsUsed > 0 {
			return domain.NewConflictException("Đơn đặt vé này đã áp dụng đổi điểm thưởng")
		}

		cfg, err := s.getOrCreateConfigTx(txCtx)
		if err != nil {
			return err
		}
		profile, err := s.getOrCreateProfileTx(txCtx, userID, true)
		if err != nil {
			return err
		}
		if profile.CurrentPoints < pointsToUse {
			return domain.NewBusinessException(fmt.Sprintf("Số dư điểm hiện tại không đủ (hiện có %d điểm)", profile.CurrentPoints))
		}

		baseAfterPromo := computeBaseAfterPromo(b)
		if baseAfterPromo <= 0 {
			return domain.NewBusinessException("Giá trị đơn hàng sau khuyến mãi đã là 0đ")
		}

		// Exact big.Int math (zero float64):
		// maxDiscountAllowed = floor(baseAfterPromo * maxRedeemPercent / 100)
		// maxRedeemablePoints = floor(maxDiscountAllowed / pointRedeemVND)
		baseBig := big.NewInt(baseAfterPromo)
		maxDiscountBig := new(big.Int).Mul(baseBig, big.NewInt(int64(cfg.MaxRedeemPercent)))
		maxDiscountBig.Quo(maxDiscountBig, big.NewInt(100))

		redeemValBig := big.NewInt(cfg.PointRedeemVND)
		maxRedeemableBig := new(big.Int).Quo(maxDiscountBig, redeemValBig)
		if maxRedeemableBig.Sign() <= 0 {
			return domain.NewBusinessException("Giá trị đơn hàng chưa đủ để đổi điểm thưởng")
		}
		if maxRedeemableBig.IsInt64() && int64(pointsToUse) > maxRedeemableBig.Int64() {
			return domain.NewBusinessException(fmt.Sprintf(
				"Đơn hàng này cho phép đổi tối đa %d điểm (giảm tối đa %d%% đơn hàng)",
				maxRedeemableBig.Int64(),
				cfg.MaxRedeemPercent,
			))
		}

		discountBig := new(big.Int).Mul(redeemValBig, big.NewInt(int64(pointsToUse)))
		if discountBig.Cmp(baseBig) > 0 {
			discountBig = new(big.Int).Set(baseBig)
		}
		discount := discountBig.Int64()
		nextFinal := max(int64(0), baseAfterPromo-discount)

		profile.CurrentPoints -= pointsToUse
		profile.UpdatedAt = &now
		if err := s.repo.UpdateLoyaltyProfile(txCtx, *profile); err != nil {
			return err
		}
		if err := s.repo.UpdateBookingRedemption(txCtx, b.ID, pointsToUse, discount, nextFinal); err != nil {
			return err
		}
		if nextFinal != b.FinalAmount {
			if err := s.repo.FailPendingPaymentsByBookingID(txCtx, b.ID, now); err != nil {
				return err
			}
		}
		action := domain.PointActionTypeSpend
		reason := "Đổi điểm giảm giá đơn #" + b.BookingCode
		bkID := b.ID
		if err := s.repo.InsertPointLog(txCtx, PointLogRecord{
			UserID:       userID,
			BookingID:    &bkID,
			ChangeAmount: -pointsToUse,
			ActionType:   &action,
			Reason:       &reason,
			CreatedAt:    &now,
		}); err != nil {
			return err
		}

		resp = &LoyaltyRedeemResponse{
			BookingID:       b.ID,
			PointsUsed:      pointsToUse,
			PointsDiscount:  discount,
			FinalAmount:     nextFinal,
			RemainingPoints: profile.CurrentPoints,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// GetAllMembersAdmin returns all loyalty members joined with users ordered by total_earned DESC.
func (s *LoyaltyService) GetAllMembersAdmin(ctx context.Context) ([]AdminLoyaltyMemberResponse, error) {
	rows, err := s.repo.FindAllLoyaltyMembersWithUser(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]AdminLoyaltyMemberResponse, 0, len(rows))
	for _, r := range rows {
		tier := r.Tier
		if !tier.IsValid() {
			tier = domain.LoyaltyTierBronze
		}
		out = append(out, AdminLoyaltyMemberResponse{
			UserID:        r.UserID,
			FullName:      r.FullName,
			Email:         r.Email,
			CurrentPoints: r.CurrentPoints,
			TotalEarned:   r.TotalEarned,
			TotalSpend:    r.TotalSpend,
			TotalTickets:  r.TotalTickets,
			Tier:          tier,
			UpdatedAt:     formatTimePtr(r.UpdatedAt),
		})
	}
	return out, nil
}

// AdminAdjustPoints adjusts userID's balance manually, preventing negative balances and recording point_logs.
func (s *LoyaltyService) AdminAdjustPoints(ctx context.Context, userID int64, delta int, reason string) (*AdminLoyaltyMemberResponse, error) {
	if delta == 0 {
		return nil, domain.NewBusinessException("Số điểm điều chỉnh phải khác 0")
	}
	logReason := "Điều chỉnh điểm"
	if trimmed := strings.TrimSpace(reason); trimmed != "" {
		if utf8.RuneCountInString(trimmed) > maxAdminAdjustReasonRunes {
			return nil, domain.NewBusinessException(fmt.Sprintf("Lý do tối đa %d ký tự", maxAdminAdjustReasonRunes))
		}
		logReason = trimmed
	}

	var resp *AdminLoyaltyMemberResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		user, err := s.repo.FindUserByID(txCtx, userID)
		if err != nil {
			return err
		}
		if user == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Không tìm thấy người dùng: %d", userID))
		}
		cfg, err := s.getOrCreateConfigTx(txCtx)
		if err != nil {
			return err
		}
		profile, err := s.getOrCreateProfileTx(txCtx, userID, true)
		if err != nil {
			return err
		}

		nextCurrent := int64(profile.CurrentPoints) + int64(delta)
		if nextCurrent < 0 {
			return domain.NewBusinessException(fmt.Sprintf("Số điểm sau điều chỉnh không thể âm (hiện có %d)", profile.CurrentPoints))
		}
		if nextCurrent > math.MaxInt {
			return domain.NewBusinessException("Số điểm sau điều chỉnh vượt quá giới hạn")
		}

		now := s.now()
		profile.CurrentPoints = int(nextCurrent)
		if delta > 0 {
			nextTotalEarned := int64(profile.TotalEarned) + int64(delta)
			if nextTotalEarned > math.MaxInt {
				return domain.NewBusinessException("Tổng điểm tích lũy vượt quá giới hạn")
			}
			profile.TotalEarned = int(nextTotalEarned)
		}
		profile.Tier = booking.CalculateLoyaltyTier(profile.TotalEarned, profile.TotalSpend, profile.TotalTickets, cfg.LoyaltyConfigRecord)
		profile.UpdatedAt = &now
		if err := s.repo.UpdateLoyaltyProfile(txCtx, *profile); err != nil {
			return err
		}

		action := domain.PointActionTypeSpend
		if delta > 0 {
			action = domain.PointActionTypeEarn
		}
		formattedReason := adminPointLogPrefix + logReason
		if err := s.repo.InsertPointLog(txCtx, PointLogRecord{
			UserID:       userID,
			ChangeAmount: delta,
			ActionType:   &action,
			Reason:       &formattedReason,
			CreatedAt:    &now,
		}); err != nil {
			return err
		}
		_ = s.repo.InsertAuditLog(txCtx, AuditLogRecord{
			Action:     "ADMIN_POINT_ADJUST",
			EntityName: "loyalty_points",
			EntityID:   userID,
			NewData:    marshalAuditJSON(map[string]any{"delta": delta, "reason": logReason, "current_points": profile.CurrentPoints, "total_earned": profile.TotalEarned}),
			CreatedAt:  now,
		})

		resp = &AdminLoyaltyMemberResponse{
			UserID:        user.ID,
			FullName:      strPtr(user.FullName),
			Email:         strPtr(user.Email),
			CurrentPoints: profile.CurrentPoints,
			TotalEarned:   profile.TotalEarned,
			TotalSpend:    profile.TotalSpend,
			TotalTickets:  profile.TotalTickets,
			Tier:          profile.Tier,
			UpdatedAt:     formatTimePtr(profile.UpdatedAt),
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// --- Helpers ---

func (s *LoyaltyService) getOrCreateConfigTx(ctx context.Context) (LoyaltyConfigRecord, error) {
	cfg, err := s.repo.FindLoyaltyConfig(ctx)
	if err != nil {
		return LoyaltyConfigRecord{}, err
	}
	if cfg != nil {
		return *cfg, nil
	}
	def := booking.DefaultLoyaltyConfig()
	now := s.now()
	if err := s.repo.InsertDefaultLoyaltyConfig(ctx, def, now); err != nil {
		return LoyaltyConfigRecord{}, err
	}
	return LoyaltyConfigRecord{
		LoyaltyConfigRecord: def,
		UpdatedAt:           &now,
	}, nil
}

func (s *LoyaltyService) getOrCreateProfileTx(ctx context.Context, userID int64, forUpdate bool) (*LoyaltyMemberRecord, error) {
	var (
		profile *LoyaltyMemberRecord
		err     error
	)
	if forUpdate {
		profile, err = s.repo.LockLoyaltyProfile(ctx, userID)
	} else {
		profile, err = s.repo.FindLoyaltyProfile(ctx, userID)
	}
	if err != nil {
		return nil, err
	}
	if profile != nil {
		return profile, nil
	}
	now := s.now()
	fresh := LoyaltyMemberRecord{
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
		if forUpdate {
			return s.repo.LockLoyaltyProfile(ctx, userID)
		}
		return s.repo.FindLoyaltyProfile(ctx, userID)
	}
	return &fresh, nil
}

func validateTierOrdering(r ParsedLoyaltyConfig) error {
	if r.GoldMinPoints <= r.SilverMinPoints || r.PlatinumMinPoints <= r.GoldMinPoints {
		return domain.NewBusinessException("Mốc điểm nâng hạng phải tăng dần: Silver < Gold < Platinum")
	}
	if r.GoldMinSpend <= r.SilverMinSpend || r.PlatinumMinSpend <= r.GoldMinSpend {
		return domain.NewBusinessException("Mốc chi tiêu nâng hạng phải tăng dần: Silver < Gold < Platinum")
	}
	if r.GoldMinTickets <= r.SilverMinTickets || r.PlatinumMinTickets <= r.GoldMinTickets {
		return domain.NewBusinessException("Mốc số vé nâng hạng phải tăng dần: Silver < Gold < Platinum")
	}
	if r.GoldMultBps < r.SilverMultBps || r.PlatinumMultBps < r.GoldMultBps {
		return domain.NewBusinessException("Hệ số tích điểm không được giảm theo hạng: Silver <= Gold <= Platinum")
	}
	return nil
}

func computeBaseAfterPromo(b *BookingRecord) int64 {
	var food, promo int64
	if b.SubtotalFood != nil {
		food = *b.SubtotalFood
	}
	if b.DiscountAmount != nil {
		promo = *b.DiscountAmount
	}
	total := new(big.Int).Add(big.NewInt(b.SubtotalTicket), big.NewInt(food))
	total.Sub(total, big.NewInt(promo))
	if total.Sign() <= 0 {
		return 0
	}
	if !total.IsInt64() {
		return math.MaxInt64
	}
	return total.Int64()
}

func buildLoyaltyProfileResponse(p LoyaltyMemberRecord, cfg LoyaltyConfigRecord) LoyaltyProfileResponse {
	tier := p.Tier
	if !tier.IsValid() {
		tier = booking.CalculateLoyaltyTier(p.TotalEarned, p.TotalSpend, p.TotalTickets, cfg.LoyaltyConfigRecord)
	}

	var (
		nextTier    *domain.LoyaltyTier
		ptsRem      int
		spendRem    int64
		ticketsRem  int
		progressPct = 100
	)

	switch tier {
	case domain.LoyaltyTierBronze:
		nt := domain.LoyaltyTierSilver
		nextTier = &nt
		ptsRem = max(0, cfg.SilverMinPoints-p.TotalEarned)
		spendRem = max(int64(0), cfg.SilverMinSpend-p.TotalSpend)
		ticketsRem = max(0, cfg.SilverMinTickets-p.TotalTickets)
		progressPct = computeBestProgress(p.TotalEarned, cfg.SilverMinPoints, p.TotalSpend, cfg.SilverMinSpend, p.TotalTickets, cfg.SilverMinTickets)
	case domain.LoyaltyTierSilver:
		nt := domain.LoyaltyTierGold
		nextTier = &nt
		ptsRem = max(0, cfg.GoldMinPoints-p.TotalEarned)
		spendRem = max(int64(0), cfg.GoldMinSpend-p.TotalSpend)
		ticketsRem = max(0, cfg.GoldMinTickets-p.TotalTickets)
		progressPct = computeBestProgress(p.TotalEarned, cfg.GoldMinPoints, p.TotalSpend, cfg.GoldMinSpend, p.TotalTickets, cfg.GoldMinTickets)
	case domain.LoyaltyTierGold:
		nt := domain.LoyaltyTierPlatinum
		nextTier = &nt
		ptsRem = max(0, cfg.PlatinumMinPoints-p.TotalEarned)
		spendRem = max(int64(0), cfg.PlatinumMinSpend-p.TotalSpend)
		ticketsRem = max(0, cfg.PlatinumMinTickets-p.TotalTickets)
		progressPct = computeBestProgress(p.TotalEarned, cfg.PlatinumMinPoints, p.TotalSpend, cfg.PlatinumMinSpend, p.TotalTickets, cfg.PlatinumMinTickets)
	}

	tierMultBps := booking.MultiplierBpsForTier(tier, cfg.LoyaltyConfigRecord)
	return LoyaltyProfileResponse{
		UserID:                  p.UserID,
		CurrentPoints:           p.CurrentPoints,
		TotalEarned:             p.TotalEarned,
		TotalSpend:              p.TotalSpend,
		TotalTickets:            p.TotalTickets,
		Tier:                    tier,
		TierMultiplier:          json.Number(booking.FormatMultiplierBps(tierMultBps)),
		NextTier:                nextTier,
		NextTierProgressPercent: progressPct,
		PointsToNextTier:        ptsRem,
		SpendToNextTier:         spendRem,
		TicketsToNextTier:       ticketsRem,
		UpdatedAt:               formatTimePtr(p.UpdatedAt),
		Config:                  mapLoyaltyConfigResponse(cfg),
	}
}

func computeBestProgress(pts, targetPts int, spend, targetSpend int64, tickets, targetTickets int) int {
	var p1, p2, p3 float64
	if targetPts > 0 {
		p1 = min(1.0, float64(pts)/float64(targetPts))
	}
	if targetSpend > 0 {
		p2 = min(1.0, float64(spend)/float64(targetSpend))
	}
	if targetTickets > 0 {
		p3 = min(1.0, float64(tickets)/float64(targetTickets))
	}
	return int(math.Round(max(p1, max(p2, p3)) * 100.0))
}

func mapLoyaltyConfigResponse(cfg LoyaltyConfigRecord) LoyaltyConfigResponse {
	return LoyaltyConfigResponse{
		ID:                 cfg.ID,
		VNDPerPoint:        cfg.VNDPerPoint,
		PointRedeemVND:     cfg.PointRedeemVND,
		MaxRedeemPercent:   cfg.MaxRedeemPercent,
		SilverMinPoints:    cfg.SilverMinPoints,
		SilverMinSpend:     cfg.SilverMinSpend,
		SilverMinTickets:   cfg.SilverMinTickets,
		SilverMultiplier:   multiplierJSONNumber(cfg.SilverMultBps),
		GoldMinPoints:      cfg.GoldMinPoints,
		GoldMinSpend:       cfg.GoldMinSpend,
		GoldMinTickets:     cfg.GoldMinTickets,
		GoldMultiplier:     multiplierJSONNumber(cfg.GoldMultBps),
		PlatinumMinPoints:  cfg.PlatinumMinPoints,
		PlatinumMinSpend:   cfg.PlatinumMinSpend,
		PlatinumMinTickets: cfg.PlatinumMinTickets,
		PlatinumMultiplier: multiplierJSONNumber(cfg.PlatinumMultBps),
		UpdatedAt:          formatTimePtr(cfg.UpdatedAt),
	}
}

func isMySQLDuplicateKey(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}
