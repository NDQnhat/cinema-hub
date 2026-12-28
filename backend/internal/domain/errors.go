package domain

// BaseException mirrors com.ptit.movie.exception.BaseException.
type BaseException struct {
	Message string
	Cause   error
}

func (e *BaseException) Error() string {
	return e.Message
}

func (e *BaseException) Unwrap() error {
	return e.Cause
}

// BusinessException mirrors com.ptit.movie.exception.BusinessException (HTTP 400).
type BusinessException struct {
	BaseException
}

func NewBusinessException(message string) *BusinessException {
	return &BusinessException{BaseException: BaseException{Message: message}}
}

// ConflictException mirrors com.ptit.movie.exception.ConflictException (HTTP 409).
type ConflictException struct {
	BaseException
}

func NewConflictException(message string) *ConflictException {
	return &ConflictException{BaseException: BaseException{Message: message}}
}

// ForbiddenException mirrors com.ptit.movie.exception.ForbiddenException (HTTP 403).
type ForbiddenException struct {
	BaseException
}

func NewForbiddenException(message string) *ForbiddenException {
	return &ForbiddenException{BaseException: BaseException{Message: message}}
}

// ResourceNotFoundException mirrors com.ptit.movie.exception.ResourceNotFoundException (HTTP 404).
type ResourceNotFoundException struct {
	BaseException
}

func NewResourceNotFoundException(message string) *ResourceNotFoundException {
	return &ResourceNotFoundException{BaseException: BaseException{Message: message}}
}

// ShowtimeDeleteConstraint mirrors SoftDeletePreviewResponse.ShowtimeDeleteConstraint.
type ShowtimeDeleteConstraint struct {
	ShowtimeID *int64 `json:"showtime_id,omitempty"`
	RoomID     *int64 `json:"room_id,omitempty"`
	RoomName   string `json:"room_name"`
	MovieTitle string `json:"movie_title"`
	StartTime  string `json:"start_time"`
	Status     string `json:"status"`
}

// TicketDeleteConstraint mirrors SoftDeletePreviewResponse.TicketDeleteConstraint.
type TicketDeleteConstraint struct {
	TicketID   *int64 `json:"ticket_id,omitempty"`
	TicketCode string `json:"ticket_code"`
	ShowtimeID *int64 `json:"showtime_id,omitempty"`
	RoomID     *int64 `json:"room_id,omitempty"`
	RoomName   string `json:"room_name"`
	MovieTitle string `json:"movie_title"`
	StartTime  string `json:"start_time"`
	Status     string `json:"status"`
}

// SoftDeletePreviewResponse mirrors com.ptit.movie.dto.response.SoftDeletePreviewResponse.
// Numeric counts and slices omit `omitempty` so 0 and [] are preserved in JSON.
type SoftDeletePreviewResponse struct {
	TargetType string                     `json:"target_type"`
	TargetID   *int64                     `json:"target_id,omitempty"`
	TargetName string                     `json:"target_name"`
	RoomCount  int64                      `json:"room_count"`
	SeatCount  int64                      `json:"seat_count"`
	Showtimes  []ShowtimeDeleteConstraint `json:"showtimes"`
	Tickets    []TicketDeleteConstraint   `json:"tickets"`
}

// NewSoftDeletePreviewResponse initializes slices to empty non-nil arrays so JSON encodes [].
func NewSoftDeletePreviewResponse(
	targetType string,
	targetID *int64,
	targetName string,
	roomCount, seatCount int64,
	showtimes []ShowtimeDeleteConstraint,
	tickets []TicketDeleteConstraint,
) SoftDeletePreviewResponse {
	if showtimes == nil {
		showtimes = []ShowtimeDeleteConstraint{}
	}
	if tickets == nil {
		tickets = []TicketDeleteConstraint{}
	}
	return SoftDeletePreviewResponse{
		TargetType: targetType,
		TargetID:   targetID,
		TargetName: targetName,
		RoomCount:  roomCount,
		SeatCount:  seatCount,
		Showtimes:  showtimes,
		Tickets:    tickets,
	}
}

// Blocked returns true when any active showtime or ticket prevents soft deletion.
func (p SoftDeletePreviewResponse) Blocked() bool {
	return len(p.Showtimes) > 0 || len(p.Tickets) > 0
}

// SoftDeleteBlockedException mirrors com.ptit.movie.exception.SoftDeleteBlockedException (HTTP 409).
type SoftDeleteBlockedException struct {
	BaseException
	Preview SoftDeletePreviewResponse
}

func NewSoftDeleteBlockedException(message string, preview SoftDeletePreviewResponse) *SoftDeleteBlockedException {
	if preview.Showtimes == nil {
		preview.Showtimes = []ShowtimeDeleteConstraint{}
	}
	if preview.Tickets == nil {
		preview.Tickets = []TicketDeleteConstraint{}
	}
	return &SoftDeleteBlockedException{
		BaseException: BaseException{Message: message},
		Preview:       preview,
	}
}

// TooManyRequestsException mirrors com.ptit.movie.exception.TooManyRequestsException (HTTP 429).
type TooManyRequestsException struct {
	Message string
	Cause   error
}

func NewTooManyRequestsException(message string) *TooManyRequestsException {
	return &TooManyRequestsException{Message: message}
}

func (e *TooManyRequestsException) Error() string {
	return e.Message
}

func (e *TooManyRequestsException) Unwrap() error {
	return e.Cause
}

// UnauthorizedException maps to HTTP 401 with code AUTHENTICATION_FAILED.
// (Go-only addition requested in Wave 0; Java uses Spring AuthenticationException.)
type UnauthorizedException struct {
	BaseException
}

func NewUnauthorizedException(message string) *UnauthorizedException {
	return &UnauthorizedException{BaseException: BaseException{Message: message}}
}

// InvalidCredentialsError mirrors Spring BadCredentialsException (HTTP 401, INVALID_CREDENTIALS).
type InvalidCredentialsError struct {
	Message string
}

func NewInvalidCredentialsError(message string) *InvalidCredentialsError {
	return &InvalidCredentialsError{Message: message}
}

func (e *InvalidCredentialsError) Error() string {
	if e.Message == "" {
		return "Email hoặc mật khẩu không đúng"
	}
	return e.Message
}

// AccountDisabledError mirrors Spring DisabledException (HTTP 403, ACCOUNT_DISABLED).
type AccountDisabledError struct {
	Message string
}

func NewAccountDisabledError(message string) *AccountDisabledError {
	return &AccountDisabledError{Message: message}
}

func (e *AccountDisabledError) Error() string {
	return e.Message
}

// AccessDeniedError mirrors Spring AccessDeniedException (HTTP 403, ACCESS_DENIED).
type AccessDeniedError struct {
	Message string
}

func NewAccessDeniedError(message string) *AccessDeniedError {
	return &AccessDeniedError{Message: message}
}

func (e *AccessDeniedError) Error() string {
	if e.Message == "" {
		return "Access denied"
	}
	return e.Message
}
