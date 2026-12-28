package domain

import "fmt"

// AgeRating mirrors com.ptit.movie.entity.enums.AgeRating.
type AgeRating string

const (
	AgeRatingP   AgeRating = "P"
	AgeRatingC13 AgeRating = "C13"
	AgeRatingC16 AgeRating = "C16"
	AgeRatingC18 AgeRating = "C18"
)

func AgeRatingValues() []AgeRating {
	return []AgeRating{AgeRatingP, AgeRatingC13, AgeRatingC16, AgeRatingC18}
}

func (e AgeRating) IsValid() bool {
	return containsEnum(AgeRatingValues(), e)
}

func ParseAgeRating(s string) (AgeRating, error) {
	return parseEnum("AgeRating", s, AgeRatingValues())
}

// BookingStatus mirrors com.ptit.movie.entity.enums.BookingStatus.
type BookingStatus string

const (
	BookingStatusPending   BookingStatus = "PENDING"
	BookingStatusConfirmed BookingStatus = "CONFIRMED"
	BookingStatusPaid      BookingStatus = "PAID"
	BookingStatusCheckedIn BookingStatus = "CHECKED_IN"
	BookingStatusCompleted BookingStatus = "COMPLETED"
	BookingStatusCancelled BookingStatus = "CANCELLED"
	BookingStatusRefunded  BookingStatus = "REFUNDED"
	BookingStatusExpired   BookingStatus = "EXPIRED"
)

func BookingStatusValues() []BookingStatus {
	return []BookingStatus{
		BookingStatusPending,
		BookingStatusConfirmed,
		BookingStatusPaid,
		BookingStatusCheckedIn,
		BookingStatusCompleted,
		BookingStatusCancelled,
		BookingStatusRefunded,
		BookingStatusExpired,
	}
}

func (e BookingStatus) IsValid() bool {
	return containsEnum(BookingStatusValues(), e)
}

func ParseBookingStatus(s string) (BookingStatus, error) {
	return parseEnum("BookingStatus", s, BookingStatusValues())
}

// ConcessionCategory mirrors com.ptit.movie.entity.enums.ConcessionCategory.
type ConcessionCategory string

const (
	ConcessionCategoryCombo   ConcessionCategory = "COMBO"
	ConcessionCategoryDrink   ConcessionCategory = "DRINK"
	ConcessionCategoryPopcorn ConcessionCategory = "POPCORN"
	ConcessionCategorySnack   ConcessionCategory = "SNACK"
)

func ConcessionCategoryValues() []ConcessionCategory {
	return []ConcessionCategory{
		ConcessionCategoryCombo,
		ConcessionCategoryDrink,
		ConcessionCategoryPopcorn,
		ConcessionCategorySnack,
	}
}

func (e ConcessionCategory) IsValid() bool {
	return containsEnum(ConcessionCategoryValues(), e)
}

func ParseConcessionCategory(s string) (ConcessionCategory, error) {
	return parseEnum("ConcessionCategory", s, ConcessionCategoryValues())
}

// DiscountType mirrors com.ptit.movie.entity.enums.DiscountType.
type DiscountType string

const (
	DiscountTypePercent     DiscountType = "PERCENT"
	DiscountTypeFixedAmount DiscountType = "FIXED_AMOUNT"
)

func DiscountTypeValues() []DiscountType {
	return []DiscountType{DiscountTypePercent, DiscountTypeFixedAmount}
}

func (e DiscountType) IsValid() bool {
	return containsEnum(DiscountTypeValues(), e)
}

func ParseDiscountType(s string) (DiscountType, error) {
	return parseEnum("DiscountType", s, DiscountTypeValues())
}

// Gender mirrors com.ptit.movie.entity.enums.Gender.
// JSON serializes enum name ("MALE"/"FEMALE"/"OTHER"); DB stores lowercase via GenderToDB/GenderFromDB.
type Gender string

const (
	GenderMale   Gender = "MALE"
	GenderFemale Gender = "FEMALE"
	GenderOther  Gender = "OTHER"
)

func GenderValues() []Gender {
	return []Gender{GenderMale, GenderFemale, GenderOther}
}

func (e Gender) IsValid() bool {
	return containsEnum(GenderValues(), e)
}

func (e Gender) DBValue() (string, error) {
	switch e {
	case GenderMale:
		return "male", nil
	case GenderFemale:
		return "female", nil
	case GenderOther:
		return "other", nil
	default:
		return "", fmt.Errorf("unknown Gender value: %q", e)
	}
}

func ParseGender(s string) (Gender, error) {
	return parseEnum("Gender", s, GenderValues())
}

// HallStatus mirrors com.ptit.movie.entity.enums.HallStatus.
type HallStatus string

const (
	HallStatusActive      HallStatus = "ACTIVE"
	HallStatusMaintenance HallStatus = "MAINTENANCE"
	HallStatusInactive    HallStatus = "INACTIVE"
)

func HallStatusValues() []HallStatus {
	return []HallStatus{HallStatusActive, HallStatusMaintenance, HallStatusInactive}
}

func (e HallStatus) IsValid() bool {
	return containsEnum(HallStatusValues(), e)
}

func ParseHallStatus(s string) (HallStatus, error) {
	return parseEnum("HallStatus", s, HallStatusValues())
}

// HallType mirrors com.ptit.movie.entity.enums.HallType.
// JSON serializes enum name ("TWO_D", "THREE_D", ...); DB stores dbValue ("2D", "3D", ...).
type HallType string

const (
	HallTypeTwoD      HallType = "TWO_D"
	HallTypeThreeD    HallType = "THREE_D"
	HallTypeIMAX      HallType = "IMAX"
	HallTypeFourDX    HallType = "FOUR_DX"
	HallTypeGoldClass HallType = "GOLD_CLASS"
)

func HallTypeValues() []HallType {
	return []HallType{HallTypeTwoD, HallTypeThreeD, HallTypeIMAX, HallTypeFourDX, HallTypeGoldClass}
}

func (e HallType) IsValid() bool {
	return containsEnum(HallTypeValues(), e)
}

func (e HallType) DBValue() (string, error) {
	switch e {
	case HallTypeTwoD:
		return "2D", nil
	case HallTypeThreeD:
		return "3D", nil
	case HallTypeIMAX:
		return "IMAX", nil
	case HallTypeFourDX:
		return "4DX", nil
	case HallTypeGoldClass:
		return "GOLD_CLASS", nil
	default:
		return "", fmt.Errorf("unknown HallType value: %q", e)
	}
}

func ParseHallType(s string) (HallType, error) {
	return parseEnum("HallType", s, HallTypeValues())
}

// LoyaltyTier mirrors com.ptit.movie.entity.enums.LoyaltyTier.
type LoyaltyTier string

const (
	LoyaltyTierBronze   LoyaltyTier = "BRONZE"
	LoyaltyTierSilver   LoyaltyTier = "SILVER"
	LoyaltyTierGold     LoyaltyTier = "GOLD"
	LoyaltyTierPlatinum LoyaltyTier = "PLATINUM"
)

func LoyaltyTierValues() []LoyaltyTier {
	return []LoyaltyTier{LoyaltyTierBronze, LoyaltyTierSilver, LoyaltyTierGold, LoyaltyTierPlatinum}
}

func (e LoyaltyTier) IsValid() bool {
	return containsEnum(LoyaltyTierValues(), e)
}

func ParseLoyaltyTier(s string) (LoyaltyTier, error) {
	return parseEnum("LoyaltyTier", s, LoyaltyTierValues())
}

// MovieStatus mirrors com.ptit.movie.entity.enums.MovieStatus.
type MovieStatus string

const (
	MovieStatusComingSoon MovieStatus = "COMING_SOON"
	MovieStatusNowShowing MovieStatus = "NOW_SHOWING"
	MovieStatusEnded      MovieStatus = "ENDED"
)

func MovieStatusValues() []MovieStatus {
	return []MovieStatus{MovieStatusComingSoon, MovieStatusNowShowing, MovieStatusEnded}
}

func (e MovieStatus) IsValid() bool {
	return containsEnum(MovieStatusValues(), e)
}

func ParseMovieStatus(s string) (MovieStatus, error) {
	return parseEnum("MovieStatus", s, MovieStatusValues())
}

// MovieType mirrors com.ptit.movie.entity.enums.MovieType (20 values).
type MovieType string

const (
	MovieTypeAction      MovieType = "ACTION"
	MovieTypeComedy      MovieType = "COMEDY"
	MovieTypeDrama       MovieType = "DRAMA"
	MovieTypeHorror      MovieType = "HORROR"
	MovieTypeRomance     MovieType = "ROMANCE"
	MovieTypeSciFi       MovieType = "SCI_FI"
	MovieTypeThriller    MovieType = "THRILLER"
	MovieTypeAnimation   MovieType = "ANIMATION"
	MovieTypeDocumentary MovieType = "DOCUMENTARY"
	MovieTypeFantasy     MovieType = "FANTASY"
	MovieTypeMusical     MovieType = "MUSICAL"
	MovieTypeAdventure   MovieType = "ADVENTURE"
	MovieTypeWar         MovieType = "WAR"
	MovieTypeHistorical  MovieType = "HISTORICAL"
	MovieTypeCrime       MovieType = "CRIME"
	MovieTypeMystery     MovieType = "MYSTERY"
	MovieTypeFamily      MovieType = "FAMILY"
	MovieTypeWestern     MovieType = "WESTERN"
	MovieTypeBiography   MovieType = "BIOGRAPHY"
	MovieTypeSport       MovieType = "SPORT"
)

func MovieTypeValues() []MovieType {
	return []MovieType{
		MovieTypeAction,
		MovieTypeComedy,
		MovieTypeDrama,
		MovieTypeHorror,
		MovieTypeRomance,
		MovieTypeSciFi,
		MovieTypeThriller,
		MovieTypeAnimation,
		MovieTypeDocumentary,
		MovieTypeFantasy,
		MovieTypeMusical,
		MovieTypeAdventure,
		MovieTypeWar,
		MovieTypeHistorical,
		MovieTypeCrime,
		MovieTypeMystery,
		MovieTypeFamily,
		MovieTypeWestern,
		MovieTypeBiography,
		MovieTypeSport,
	}
}

func (e MovieType) IsValid() bool {
	return containsEnum(MovieTypeValues(), e)
}

func ParseMovieType(s string) (MovieType, error) {
	return parseEnum("MovieType", s, MovieTypeValues())
}

// NewsCategory mirrors com.ptit.movie.entity.enums.NewsCategory.
type NewsCategory string

const (
	NewsCategoryNews      NewsCategory = "NEWS"
	NewsCategoryReview    NewsCategory = "REVIEW"
	NewsCategoryCelebrity NewsCategory = "CELEBRITY"
	NewsCategoryGuide     NewsCategory = "GUIDE"
	NewsCategoryEvent     NewsCategory = "EVENT"
)

func NewsCategoryValues() []NewsCategory {
	return []NewsCategory{
		NewsCategoryNews,
		NewsCategoryReview,
		NewsCategoryCelebrity,
		NewsCategoryGuide,
		NewsCategoryEvent,
	}
}

func (e NewsCategory) IsValid() bool {
	return containsEnum(NewsCategoryValues(), e)
}

func ParseNewsCategory(s string) (NewsCategory, error) {
	return parseEnum("NewsCategory", s, NewsCategoryValues())
}

// NotificationType mirrors com.ptit.movie.entity.enums.NotificationType.
type NotificationType string

const (
	NotificationTypeBooking   NotificationType = "BOOKING"
	NotificationTypePromotion NotificationType = "PROMOTION"
	NotificationTypeSystem    NotificationType = "SYSTEM"
	NotificationTypeReminder  NotificationType = "REMINDER"
)

func NotificationTypeValues() []NotificationType {
	return []NotificationType{
		NotificationTypeBooking,
		NotificationTypePromotion,
		NotificationTypeSystem,
		NotificationTypeReminder,
	}
}

func (e NotificationType) IsValid() bool {
	return containsEnum(NotificationTypeValues(), e)
}

func ParseNotificationType(s string) (NotificationType, error) {
	return parseEnum("NotificationType", s, NotificationTypeValues())
}

// OtpPurpose mirrors com.ptit.movie.entity.enums.OtpPurpose.
type OtpPurpose string

const (
	OtpPurposeRegister      OtpPurpose = "REGISTER"
	OtpPurposeResetPassword OtpPurpose = "RESET_PASSWORD"
)

func OtpPurposeValues() []OtpPurpose {
	return []OtpPurpose{OtpPurposeRegister, OtpPurposeResetPassword}
}

func (e OtpPurpose) IsValid() bool {
	return containsEnum(OtpPurposeValues(), e)
}

func ParseOtpPurpose(s string) (OtpPurpose, error) {
	return parseEnum("OtpPurpose", s, OtpPurposeValues())
}

// PaymentProvider mirrors com.ptit.movie.entity.enums.PaymentProvider.
type PaymentProvider string

const (
	PaymentProviderMoMo    PaymentProvider = "MOMO"
	PaymentProviderZaloPay PaymentProvider = "ZALOPAY"
	PaymentProviderVNPay   PaymentProvider = "VNPAY"
	PaymentProviderSePay   PaymentProvider = "SEPAY"
	PaymentProviderStripe  PaymentProvider = "STRIPE"
	PaymentProviderCash    PaymentProvider = "CASH"
)

func PaymentProviderValues() []PaymentProvider {
	return []PaymentProvider{
		PaymentProviderMoMo,
		PaymentProviderZaloPay,
		PaymentProviderVNPay,
		PaymentProviderSePay,
		PaymentProviderStripe,
		PaymentProviderCash,
	}
}

func (e PaymentProvider) IsValid() bool {
	return containsEnum(PaymentProviderValues(), e)
}

func ParsePaymentProvider(s string) (PaymentProvider, error) {
	return parseEnum("PaymentProvider", s, PaymentProviderValues())
}

// PaymentStatus mirrors com.ptit.movie.entity.enums.PaymentStatus.
type PaymentStatus string

const (
	PaymentStatusPending  PaymentStatus = "PENDING"
	PaymentStatusSuccess  PaymentStatus = "SUCCESS"
	PaymentStatusFailed   PaymentStatus = "FAILED"
	PaymentStatusRefunded PaymentStatus = "REFUNDED"
)

func PaymentStatusValues() []PaymentStatus {
	return []PaymentStatus{
		PaymentStatusPending,
		PaymentStatusSuccess,
		PaymentStatusFailed,
		PaymentStatusRefunded,
	}
}

func (e PaymentStatus) IsValid() bool {
	return containsEnum(PaymentStatusValues(), e)
}

func ParsePaymentStatus(s string) (PaymentStatus, error) {
	return parseEnum("PaymentStatus", s, PaymentStatusValues())
}

// PointActionType mirrors com.ptit.movie.entity.enums.PointActionType.
type PointActionType string

const (
	PointActionTypeEarn   PointActionType = "EARN"
	PointActionTypeSpend  PointActionType = "SPEND"
	PointActionTypeRefund PointActionType = "REFUND"
	PointActionTypeExpire PointActionType = "EXPIRE"
)

func PointActionTypeValues() []PointActionType {
	return []PointActionType{
		PointActionTypeEarn,
		PointActionTypeSpend,
		PointActionTypeRefund,
		PointActionTypeExpire,
	}
}

func (e PointActionType) IsValid() bool {
	return containsEnum(PointActionTypeValues(), e)
}

func ParsePointActionType(s string) (PointActionType, error) {
	return parseEnum("PointActionType", s, PointActionTypeValues())
}

// PriceDayType mirrors com.ptit.movie.entity.enums.PriceDayType.
type PriceDayType string

const (
	PriceDayTypeWeekday PriceDayType = "WEEKDAY"
	PriceDayTypeWeekend PriceDayType = "WEEKEND"
	PriceDayTypeHoliday PriceDayType = "HOLIDAY"
)

func PriceDayTypeValues() []PriceDayType {
	return []PriceDayType{PriceDayTypeWeekday, PriceDayTypeWeekend, PriceDayTypeHoliday}
}

func (e PriceDayType) IsValid() bool {
	return containsEnum(PriceDayTypeValues(), e)
}

func ParsePriceDayType(s string) (PriceDayType, error) {
	return parseEnum("PriceDayType", s, PriceDayTypeValues())
}

// RefundRequestStatus mirrors com.ptit.movie.entity.enums.RefundRequestStatus.
type RefundRequestStatus string

const (
	RefundRequestStatusPending  RefundRequestStatus = "PENDING"
	RefundRequestStatusApproved RefundRequestStatus = "APPROVED"
	RefundRequestStatusRejected RefundRequestStatus = "REJECTED"
)

func RefundRequestStatusValues() []RefundRequestStatus {
	return []RefundRequestStatus{
		RefundRequestStatusPending,
		RefundRequestStatusApproved,
		RefundRequestStatusRejected,
	}
}

func (e RefundRequestStatus) IsValid() bool {
	return containsEnum(RefundRequestStatusValues(), e)
}

func ParseRefundRequestStatus(s string) (RefundRequestStatus, error) {
	return parseEnum("RefundRequestStatus", s, RefundRequestStatusValues())
}

// ScanAction mirrors com.ptit.movie.entity.enums.ScanAction.
type ScanAction string

const (
	ScanActionScan           ScanAction = "SCAN"
	ScanActionManualValidate ScanAction = "MANUAL_VALIDATE"
	ScanActionReject         ScanAction = "REJECT"
)

func ScanActionValues() []ScanAction {
	return []ScanAction{ScanActionScan, ScanActionManualValidate, ScanActionReject}
}

func (e ScanAction) IsValid() bool {
	return containsEnum(ScanActionValues(), e)
}

func ParseScanAction(s string) (ScanAction, error) {
	return parseEnum("ScanAction", s, ScanActionValues())
}

// ShowtimeSeatStatus mirrors com.ptit.movie.entity.enums.ShowtimeSeatStatus.
type ShowtimeSeatStatus string

const (
	ShowtimeSeatStatusAvailable   ShowtimeSeatStatus = "AVAILABLE"
	ShowtimeSeatStatusHeld        ShowtimeSeatStatus = "HELD"
	ShowtimeSeatStatusBooked      ShowtimeSeatStatus = "BOOKED"
	ShowtimeSeatStatusMaintenance ShowtimeSeatStatus = "MAINTENANCE"
)

func ShowtimeSeatStatusValues() []ShowtimeSeatStatus {
	return []ShowtimeSeatStatus{
		ShowtimeSeatStatusAvailable,
		ShowtimeSeatStatusHeld,
		ShowtimeSeatStatusBooked,
		ShowtimeSeatStatusMaintenance,
	}
}

func (e ShowtimeSeatStatus) IsValid() bool {
	return containsEnum(ShowtimeSeatStatusValues(), e)
}

func ParseShowtimeSeatStatus(s string) (ShowtimeSeatStatus, error) {
	return parseEnum("ShowtimeSeatStatus", s, ShowtimeSeatStatusValues())
}

// ShowtimeStatus mirrors com.ptit.movie.entity.enums.ShowtimeStatus.
type ShowtimeStatus string

const (
	ShowtimeStatusScheduled ShowtimeStatus = "SCHEDULED"
	ShowtimeStatusOngoing   ShowtimeStatus = "ONGOING"
	ShowtimeStatusEnded     ShowtimeStatus = "ENDED"
	ShowtimeStatusCancelled ShowtimeStatus = "CANCELLED"
)

func ShowtimeStatusValues() []ShowtimeStatus {
	return []ShowtimeStatus{
		ShowtimeStatusScheduled,
		ShowtimeStatusOngoing,
		ShowtimeStatusEnded,
		ShowtimeStatusCancelled,
	}
}

func (e ShowtimeStatus) IsValid() bool {
	return containsEnum(ShowtimeStatusValues(), e)
}

func ParseShowtimeStatus(s string) (ShowtimeStatus, error) {
	return parseEnum("ShowtimeStatus", s, ShowtimeStatusValues())
}

// TicketStatus mirrors com.ptit.movie.entity.enums.TicketStatus.
type TicketStatus string

const (
	TicketStatusValid     TicketStatus = "VALID"
	TicketStatusUsed      TicketStatus = "USED"
	TicketStatusExpired   TicketStatus = "EXPIRED"
	TicketStatusCancelled TicketStatus = "CANCELLED"
)

func TicketStatusValues() []TicketStatus {
	return []TicketStatus{
		TicketStatusValid,
		TicketStatusUsed,
		TicketStatusExpired,
		TicketStatusCancelled,
	}
}

func (e TicketStatus) IsValid() bool {
	return containsEnum(TicketStatusValues(), e)
}

func ParseTicketStatus(s string) (TicketStatus, error) {
	return parseEnum("TicketStatus", s, TicketStatusValues())
}

// TimeSlot mirrors com.ptit.movie.entity.enums.TimeSlot.
type TimeSlot string

const (
	TimeSlotMorning   TimeSlot = "MORNING"
	TimeSlotAfternoon TimeSlot = "AFTERNOON"
	TimeSlotEvening   TimeSlot = "EVENING"
	TimeSlotNight     TimeSlot = "NIGHT"
)

func TimeSlotValues() []TimeSlot {
	return []TimeSlot{
		TimeSlotMorning,
		TimeSlotAfternoon,
		TimeSlotEvening,
		TimeSlotNight,
	}
}

func (e TimeSlot) IsValid() bool {
	return containsEnum(TimeSlotValues(), e)
}

func ParseTimeSlot(s string) (TimeSlot, error) {
	return parseEnum("TimeSlot", s, TimeSlotValues())
}

func containsEnum[T ~string](vals []T, target T) bool {
	for _, v := range vals {
		if v == target {
			return true
		}
	}
	return false
}

func parseEnum[T ~string](typeName, raw string, vals []T) (T, error) {
	candidate := T(raw)
	for _, v := range vals {
		if v == candidate {
			return v, nil
		}
	}
	var zero T
	return zero, fmt.Errorf("invalid %s value: %q", typeName, raw)
}
