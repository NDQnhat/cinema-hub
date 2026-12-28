package domain

import "testing"

func TestAll23EnumsCompleteAndValidated(t *testing.T) {
	if got := len(AgeRatingValues()); got != 4 {
		t.Errorf("AgeRating count = %d, want 4", got)
	}
	if got := len(BookingStatusValues()); got != 8 {
		t.Errorf("BookingStatus count = %d, want 8", got)
	}
	if got := len(ConcessionCategoryValues()); got != 4 {
		t.Errorf("ConcessionCategory count = %d, want 4", got)
	}
	if got := len(DiscountTypeValues()); got != 2 {
		t.Errorf("DiscountType count = %d, want 2", got)
	}
	if got := len(GenderValues()); got != 3 {
		t.Errorf("Gender count = %d, want 3", got)
	}
	if got := len(HallStatusValues()); got != 3 {
		t.Errorf("HallStatus count = %d, want 3", got)
	}
	if got := len(HallTypeValues()); got != 5 {
		t.Errorf("HallType count = %d, want 5", got)
	}
	if got := len(LoyaltyTierValues()); got != 4 {
		t.Errorf("LoyaltyTier count = %d, want 4", got)
	}
	if got := len(MovieStatusValues()); got != 3 {
		t.Errorf("MovieStatus count = %d, want 3", got)
	}
	if got := len(MovieTypeValues()); got != 20 {
		t.Errorf("MovieType count = %d, want 20", got)
	}
	if got := len(NewsCategoryValues()); got != 5 {
		t.Errorf("NewsCategory count = %d, want 5", got)
	}
	if got := len(NotificationTypeValues()); got != 4 {
		t.Errorf("NotificationType count = %d, want 4", got)
	}
	if got := len(OtpPurposeValues()); got != 2 {
		t.Errorf("OtpPurpose count = %d, want 2", got)
	}
	if got := len(PaymentProviderValues()); got != 6 {
		t.Errorf("PaymentProvider count = %d, want 6", got)
	}
	if got := len(PaymentStatusValues()); got != 4 {
		t.Errorf("PaymentStatus count = %d, want 4", got)
	}
	if got := len(PointActionTypeValues()); got != 4 {
		t.Errorf("PointActionType count = %d, want 4", got)
	}
	if got := len(PriceDayTypeValues()); got != 3 {
		t.Errorf("PriceDayType count = %d, want 3", got)
	}
	if got := len(RefundRequestStatusValues()); got != 3 {
		t.Errorf("RefundRequestStatus count = %d, want 3", got)
	}
	if got := len(ScanActionValues()); got != 3 {
		t.Errorf("ScanAction count = %d, want 3", got)
	}
	if got := len(ShowtimeSeatStatusValues()); got != 4 {
		t.Errorf("ShowtimeSeatStatus count = %d, want 4", got)
	}
	if got := len(ShowtimeStatusValues()); got != 4 {
		t.Errorf("ShowtimeStatus count = %d, want 4", got)
	}
	if got := len(TicketStatusValues()); got != 4 {
		t.Errorf("TicketStatus count = %d, want 4", got)
	}
	if got := len(TimeSlotValues()); got != 4 {
		t.Errorf("TimeSlot count = %d, want 4", got)
	}

	if v, err := ParseBookingStatus("CHECKED_IN"); err != nil || v != BookingStatusCheckedIn || !v.IsValid() {
		t.Errorf("ParseBookingStatus failed: v=%q err=%v", v, err)
	}
	if _, err := ParseBookingStatus("UNKNOWN"); err == nil {
		t.Error("expected error for invalid BookingStatus")
	}
	if v, err := ParseMovieType("SCI_FI"); err != nil || v != MovieTypeSciFi {
		t.Errorf("ParseMovieType failed: v=%q err=%v", v, err)
	}
	if v, err := ParsePaymentProvider("SEPAY"); err != nil || v != PaymentProviderSePay {
		t.Errorf("ParsePaymentProvider failed: v=%q err=%v", v, err)
	}
	if Gender("male").IsValid() {
		t.Error("Gender JSON enum names must be uppercase MALE/FEMALE/OTHER, not DB lowercase")
	}
	if HallType("2D").IsValid() {
		t.Error("HallType JSON enum names must be TWO_D/THREE_D/..., not DB value 2D")
	}
}
