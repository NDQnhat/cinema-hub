package httpx

import "time"

// ISO8601LocalLayout matches Spring Jackson LocalDateTime serialization (no Unix epochs).
const ISO8601LocalLayout = "2006-01-02T15:04:05.999999999"

// FormatTimestamp formats t as an ISO-8601 string matching Spring LocalDateTime.
func FormatTimestamp(t time.Time) string {
	return t.Format(ISO8601LocalLayout)
}

// NowTimestamp formats time.Now() as ISO-8601.
func NowTimestamp() string {
	return FormatTimestamp(time.Now())
}

// ApiResponse mirrors com.ptit.movie.dto.response.ApiResponse<T> with Jackson non_null semantics.
// Using *T preserves meaningful zero values (0, false, "") when Data is non-nil while omitting null.
type ApiResponse[T any] struct {
	Success   bool    `json:"success"`
	Message   *string `json:"message,omitempty"`
	Data      *T      `json:"data,omitempty"`
	Timestamp string  `json:"timestamp"`
}

// NewSuccess creates a successful ApiResponse containing data (value copied to pointer so 0/false/"" serialize).
func NewSuccess[T any](data T, message string) ApiResponse[T] {
	return ApiResponse[T]{
		Success:   true,
		Message:   strPtrIfNotEmpty(message),
		Data:      &data,
		Timestamp: NowTimestamp(),
	}
}

// NewSuccessPtr creates a successful ApiResponse with a nullable data pointer.
func NewSuccessPtr[T any](data *T, message string) ApiResponse[T] {
	return ApiResponse[T]{
		Success:   true,
		Message:   strPtrIfNotEmpty(message),
		Data:      data,
		Timestamp: NowTimestamp(),
	}
}

// NewSuccessNoData creates a successful ApiResponse with no data field.
func NewSuccessNoData(message string) ApiResponse[any] {
	return ApiResponse[any]{
		Success:   true,
		Message:   strPtrIfNotEmpty(message),
		Timestamp: NowTimestamp(),
	}
}

// NewErrorAPI creates a failed ApiResponse mirroring ApiResponse.error(message).
func NewErrorAPI(message string) ApiResponse[any] {
	return ApiResponse[any]{
		Success:   false,
		Message:   strPtrIfNotEmpty(message),
		Timestamp: NowTimestamp(),
	}
}

// ErrorResponse mirrors com.ptit.movie.dto.response.ErrorResponse with Jackson non_null semantics.
type ErrorResponse struct {
	Success   bool     `json:"success"`
	Message   *string  `json:"message,omitempty"`
	Code      *string  `json:"code,omitempty"`
	Errors    []string `json:"errors,omitempty"`
	Data      any      `json:"data,omitempty"`
	ErrorID   *string  `json:"error_id,omitempty"`
	Timestamp string   `json:"timestamp"`
}

// PageResponse mirrors com.ptit.movie.dto.response.PagedResponse<T>.
// Fields intentionally omit `omitempty` so 0 and false are always emitted.
type PageResponse[T any] struct {
	Content       []T   `json:"content"`
	PageNo        int   `json:"page_no"`
	PageSize      int   `json:"page_size"`
	TotalElements int64 `json:"total_elements"`
	TotalPages    int   `json:"total_pages"`
	Last          bool  `json:"last"`
}

// NewPageResponse creates a PageResponse guaranteeing non-nil Content ([] in JSON) and computing totalPages/last.
func NewPageResponse[T any](content []T, pageNo, pageSize int, totalElements int64) PageResponse[T] {
	if content == nil {
		content = []T{}
	}
	totalPages := 0
	if pageSize > 0 && totalElements > 0 {
		totalPages = int((totalElements + int64(pageSize) - 1) / int64(pageSize))
	}
	last := true
	if totalPages > 0 {
		last = pageNo >= totalPages-1
	}
	return PageResponse[T]{
		Content:       content,
		PageNo:        pageNo,
		PageSize:      pageSize,
		TotalElements: totalElements,
		TotalPages:    totalPages,
		Last:          last,
	}
}

func strPtrIfNotEmpty(s string) *string {
	if s == "" {
		return nil
	}
	v := s
	return &v
}
