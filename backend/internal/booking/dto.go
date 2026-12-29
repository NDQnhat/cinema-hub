package booking

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/httpx"
)

// BookingRequest mirrors com.ptit.movie.dto.request.BookingRequest.
type BookingRequest struct {
	UserID     *int64   `json:"user_id"`
	ShowtimeID *int64   `json:"showtime_id"`
	SeatIDs    []*int64 `json:"seat_ids"`
}

// Validate enforces Bean Validation constraints (@NotNull showtimeId, @NotEmpty seatIds).
// Individual seat checks (<=20, >0, unique) execute in Service to match Java BusinessException ordering.
func (r *BookingRequest) Validate() error {
	var errs []string
	if r.ShowtimeID == nil {
		errs = append(errs, "showtime_id: showtimeId is required")
	}
	if len(r.SeatIDs) == 0 {
		errs = append(errs, "seat_ids: seatIds must not be empty")
	}
	if len(errs) > 0 {
		return &httpx.ValidationError{Errors: errs}
	}
	return nil
}

// SeatIDValues extracts raw seat IDs preserving nil elements as 0 so service rejects them cleanly.
func (r *BookingRequest) SeatIDValues() []int64 {
	out := make([]int64, len(r.SeatIDs))
	for i, ptr := range r.SeatIDs {
		if ptr != nil {
			out[i] = *ptr
		}
	}
	return out
}

// BookingStatusUpdateRequest mirrors com.ptit.movie.dto.request.BookingStatusUpdateRequest.
type BookingStatusUpdateRequest struct {
	Status *domain.BookingStatus `json:"status"`
}

// UnmarshalJSON rejects non-object JSON or invalid BookingStatus enum values while permitting null/omitted status
// so the service returns HTTP 400 BusinessException("Status is required").
func (r *BookingStatusUpdateRequest) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return errors.New("request body must be a JSON object")
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &fields); err != nil {
		return fmt.Errorf("request body must be a JSON object: %w", err)
	}
	if fields == nil {
		return errors.New("request body must be a JSON object")
	}

	var out BookingStatusUpdateRequest
	if raw, ok := fields["status"]; ok && !bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return fmt.Errorf("status: %w", err)
		}
		parsed, err := domain.ParseBookingStatus(s)
		if err != nil {
			return fmt.Errorf("status: %w", err)
		}
		out.Status = &parsed
	}
	*r = out
	return nil
}

// RefundSubmitRequest mirrors com.ptit.movie.dto.request.RefundSubmitRequest, extended with
// optional Vietnamese bank payout info (BIN, name, logo, account number/holder name).
type RefundSubmitRequest struct {
	Reason          string  `json:"reason"`
	BankBIN         *string `json:"bank_bin"`
	BankName        *string `json:"bank_name"`
	BankShortName   *string `json:"bank_short_name"`
	BankLogoURL     *string `json:"bank_logo_url"`
	BankAccountNo   *string `json:"bank_account_no"`
	BankAccountName *string `json:"bank_account_name"`
}

// Validate enforces @NotBlank and @Size(max = 1000) plus bank payout field sanity when provided.
func (r *RefundSubmitRequest) Validate() error {
	var errs []string
	if strings.TrimSpace(r.Reason) == "" {
		errs = append(errs, "reason: Vui lòng nhập lý do yêu cầu hoàn tiền")
	}
	if utf8.RuneCountInString(r.Reason) > 1000 {
		errs = append(errs, "reason: Lý do tối đa 1000 ký tự")
	}
	if r.BankAccountNo != nil && strings.TrimSpace(*r.BankAccountNo) != "" {
		acc := strings.TrimSpace(*r.BankAccountNo)
		if len(acc) < 6 || len(acc) > 25 {
			errs = append(errs, "bank_account_no: Số tài khoản phải từ 6 đến 25 ký tự số")
		} else {
			for i := 0; i < len(acc); i++ {
				if acc[i] < '0' || acc[i] > '9' {
					errs = append(errs, "bank_account_no: Số tài khoản chỉ được chứa chữ số")
					break
				}
			}
		}
	}
	if r.BankBIN != nil && strings.TrimSpace(*r.BankBIN) != "" && utf8.RuneCountInString(strings.TrimSpace(*r.BankBIN)) > 20 {
		errs = append(errs, "bank_bin: Mã BIN ngân hàng không hợp lệ")
	}
	if r.BankName != nil && utf8.RuneCountInString(strings.TrimSpace(*r.BankName)) > 150 {
		errs = append(errs, "bank_name: Tên ngân hàng tối đa 150 ký tự")
	}
	if r.BankShortName != nil && utf8.RuneCountInString(strings.TrimSpace(*r.BankShortName)) > 80 {
		errs = append(errs, "bank_short_name: Tên viết tắt ngân hàng tối đa 80 ký tự")
	}
	if r.BankAccountName != nil && utf8.RuneCountInString(strings.TrimSpace(*r.BankAccountName)) > 150 {
		errs = append(errs, "bank_account_name: Tên chủ tài khoản tối đa 150 ký tự")
	}
	if r.BankLogoURL != nil && strings.TrimSpace(*r.BankLogoURL) != "" {
		trimmedLogo := strings.TrimSpace(*r.BankLogoURL)
		u := strings.ToLower(trimmedLogo)
		if utf8.RuneCountInString(trimmedLogo) > 500 || !strings.HasPrefix(u, "https://") {
			errs = append(errs, "bank_logo_url: URL logo ngân hàng không hợp lệ (phải bắt đầu bằng https:// và tối đa 500 ký tự)")
		}
	}
	if len(errs) > 0 {
		return &httpx.ValidationError{Errors: errs}
	}
	return nil
}

// ShowtimeSeatResponse mirrors com.ptit.movie.dto.response.ShowtimeSeatResponse.
type ShowtimeSeatResponse struct {
	ID           int64                     `json:"id"`
	ShowtimeID   int64                     `json:"showtime_id"`
	SeatID       int64                     `json:"seat_id"`
	SeatRow      string                    `json:"seat_row"`
	SeatNumber   int                       `json:"seat_number"`
	SeatCode     string                    `json:"seat_code"`
	SeatTypeID   *int64                    `json:"seat_type_id,omitempty"`
	SeatTypeName *string                   `json:"seat_type_name,omitempty"`
	Status       domain.ShowtimeSeatStatus `json:"status"`
	Price        int64                     `json:"price"`
	BookedAt     *string                   `json:"booked_at,omitempty"`
}

// SeatStatusEvent mirrors com.ptit.movie.event.SeatStatusEvent.
// SeatID carries seats.id (NOT showtime_seats.id), matching all Java emitters and user-web adapters.ts.
type SeatStatusEvent struct {
	ShowtimeID int64                     `json:"showtime_id"`
	SeatID     int64                     `json:"seat_id"`
	Status     domain.ShowtimeSeatStatus `json:"status"`
}

// TicketResponse mirrors com.ptit.movie.dto.response.TicketResponse.
type TicketResponse struct {
	ID              int64               `json:"id"`
	BookingDetailID *int64              `json:"booking_detail_id,omitempty"`
	TicketCode      string              `json:"ticket_code"`
	QRToken         string              `json:"qr_token"`
	QRURL           *string             `json:"qr_url,omitempty"`
	Status          domain.TicketStatus `json:"status"`
	CheckedIn       *bool               `json:"checked_in,omitempty"`
	CheckedInAt     *string             `json:"checked_in_at,omitempty"`
	CreatedAt       *string             `json:"created_at,omitempty"`
}

// BookingComboItemResponse mirrors com.ptit.movie.dto.response.BookingComboItemResponse.
type BookingComboItemResponse struct {
	ComboID   *int64  `json:"combo_id,omitempty"`
	ComboName *string `json:"combo_name,omitempty"`
	Quantity  int     `json:"quantity"`
	Price     int64   `json:"price"`
}

// BookingResponse mirrors com.ptit.movie.dto.response.BookingResponse (29 fields, non_null semantics).
// Non-null numeric, bool, string, and slice fields omit `omitempty` so 0, false, "", and [] serialize.
type BookingResponse struct {
	ID                int64                      `json:"id"`
	BookingCode       string                     `json:"booking_code"`
	UserID            *int64                     `json:"user_id,omitempty"`
	ShowtimeID        *int64                     `json:"showtime_id,omitempty"`
	SubtotalTicket    int64                      `json:"subtotal_ticket"`
	SubtotalFood      *int64                     `json:"subtotal_food,omitempty"`
	DiscountAmount    *int64                     `json:"discount_amount,omitempty"`
	FinalAmount       int64                      `json:"final_amount"`
	Status            domain.BookingStatus       `json:"status"`
	ExpiresAt         string                     `json:"expires_at"`
	CreatedAt         *string                    `json:"created_at,omitempty"`
	MovieID           *int64                     `json:"movie_id,omitempty"`
	MovieTitle        string                     `json:"movie_title"`
	MoviePoster       *string                    `json:"movie_poster,omitempty"`
	SeatCodes         string                     `json:"seat_codes"`
	TotalSeats        int                        `json:"total_seats"`
	UserFullName      *string                    `json:"user_full_name,omitempty"`
	UserEmail         *string                    `json:"user_email,omitempty"`
	CinemaID          *int64                     `json:"cinema_id,omitempty"`
	CinemaName        *string                    `json:"cinema_name,omitempty"`
	RoomID            *int64                     `json:"room_id,omitempty"`
	RoomName          *string                    `json:"room_name,omitempty"`
	ShowtimeStartTime *string                    `json:"showtime_start_time,omitempty"`
	Refundable        bool                       `json:"refundable"`
	RefundDeadline    *string                    `json:"refund_deadline,omitempty"`
	Tickets           []TicketResponse           `json:"tickets"`
	Combos            []BookingComboItemResponse `json:"combos"`
	PointsUsed        int                        `json:"points_used"`
	PointsDiscount    int64                      `json:"points_discount"`
}

// NotificationResponse mirrors com.ptit.movie.dto.response.NotificationResponse.
// Metadata stays a raw JSON string (not nested object) matching Java & user-web notificationService.ts.
type NotificationResponse struct {
	ID        int64                   `json:"id"`
	UserID    *int64                  `json:"user_id,omitempty"`
	Title     string                  `json:"title"`
	Message   string                  `json:"message"`
	Type      domain.NotificationType `json:"type"`
	Metadata  *string                 `json:"metadata,omitempty"`
	IsRead    *bool                   `json:"is_read,omitempty"`
	CreatedAt *string                 `json:"created_at,omitempty"`
}

// UnreadCountResponse preserves unread_count: 0.
type UnreadCountResponse struct {
	UnreadCount int64 `json:"unread_count"`
}

// ReadAllResponse preserves updated_count: 0.
type ReadAllResponse struct {
	UpdatedCount int64 `json:"updated_count"`
}

// RefundRequestResponse mirrors com.ptit.movie.dto.response.RefundRequestResponse.
type RefundRequestResponse struct {
	ID                  int64                      `json:"id"`
	BookingID           *int64                     `json:"booking_id,omitempty"`
	BookingCode         *string                    `json:"booking_code,omitempty"`
	MovieTitle          *string                    `json:"movie_title,omitempty"`
	ShowtimeStartTime   *string                    `json:"showtime_start_time,omitempty"`
	UserID              *int64                     `json:"user_id,omitempty"`
	UserFullName        *string                    `json:"user_full_name,omitempty"`
	UserEmail           *string                    `json:"user_email,omitempty"`
	PaymentID           *int64                     `json:"payment_id,omitempty"`
	Amount              int64                      `json:"amount"`
	Reason              string                     `json:"reason"`
	Status              domain.RefundRequestStatus `json:"status"`
	AdminNote           *string                    `json:"admin_note,omitempty"`
	ReviewedByID        *int64                     `json:"reviewed_by_id,omitempty"`
	ReviewedByName      *string                    `json:"reviewed_by_name,omitempty"`
	ReviewedAt          *string                    `json:"reviewed_at,omitempty"`
	CreatedAt           string                     `json:"created_at"`
	BankBIN             *string                    `json:"bank_bin,omitempty"`
	BankName            *string                    `json:"bank_name,omitempty"`
	BankShortName       *string                    `json:"bank_short_name,omitempty"`
	BankLogoURL         *string                    `json:"bank_logo_url,omitempty"`
	BankAccountNo       *string                    `json:"bank_account_no,omitempty"`
	BankAccountName     *string                    `json:"bank_account_name,omitempty"`
	HasProof            bool                       `json:"has_proof"`
	ProofUploadedAt     *string                    `json:"proof_uploaded_at,omitempty"`
	RejectionReasonCode *string                    `json:"rejection_reason_code,omitempty"`
	UpdatedAt           *string                    `json:"updated_at,omitempty"`
}
