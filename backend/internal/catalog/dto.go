package catalog

import (
	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/httpx"
)

// MovieResponseDTO mirrors com.ptit.movie.dto.response.MovieResponseDTO.
// Excluded entity columns (original_title, slug, language, subtitle, banner_url,
// imdb_rating, is_3d) are intentionally absent.
type MovieResponseDTO struct {
	ID              int64    `json:"id"`
	Title           string   `json:"title"`
	Description     *string  `json:"description,omitempty"`
	DurationMinutes int      `json:"duration_minutes"`
	ReleaseDate     *string  `json:"release_date,omitempty"`
	EndDate         *string  `json:"end_date,omitempty"`
	AgeLimit        int      `json:"age_limit"`
	PosterURL       *string  `json:"poster_url,omitempty"`
	TrailerURL      *string  `json:"trailer_url,omitempty"`
	Status          string   `json:"status"`
	Type            *string  `json:"type,omitempty"`
	Country         *string  `json:"country,omitempty"`
	CreatedAt       *string  `json:"created_at,omitempty"`
	UpdatedAt       *string  `json:"updated_at,omitempty"`
	DirectorID      *int64   `json:"director_id,omitempty"`
	DirectorName    *string  `json:"director_name,omitempty"`
	GenreIDs        []int32  `json:"genre_ids"`
	GenreNames      []string `json:"genre_names"`
	ActorIDs        []int64  `json:"actor_ids"`
	ActorNames      []string `json:"actor_names"`
}

// ReplaceBookingComboItem specifies a concession line item for PUT /combos/booking/{bookingId}.
type ReplaceBookingComboItem struct {
	ConcessionID int64 `json:"concession_id"`
	Quantity     int   `json:"quantity"`
}

// ReplaceBookingCombosRequest atomically replaces all combo items on an unpaid booking.
type ReplaceBookingCombosRequest struct {
	Items []ReplaceBookingComboItem `json:"items"`
}

// MovieSearchFilter captures optional parameters for GET /api/v1/movies/search.
type MovieSearchFilter struct {
	Keyword *string
	GenreID *int32
	Type    *domain.MovieType
	Country *string
	Year    *int32
}

// GenreResponse mirrors com.ptit.movie.dto.response.GenreResponse.
type GenreResponse struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// CinemaResponse mirrors com.ptit.movie.dto.response.CinemaResponse.
type CinemaResponse struct {
	ID          int64    `json:"id"`
	Name        string   `json:"name"`
	Address     string   `json:"address"`
	City        string   `json:"city"`
	Phone       *string  `json:"phone,omitempty"`
	ParkingInfo *string  `json:"parking_info,omitempty"`
	Latitude    *float64 `json:"latitude,omitempty"`
	Longitude   *float64 `json:"longitude,omitempty"`
	IsActive    *bool    `json:"is_active,omitempty"`
	RoomCount   int      `json:"room_count"`
}

// ShowtimeResponse mirrors com.ptit.movie.dto.response.ShowtimeResponse.
type ShowtimeResponse struct {
	ID            int64   `json:"id"`
	MovieID       int64   `json:"movie_id"`
	RoomID        int64   `json:"room_id"`
	ScreenID      int64   `json:"screen_id"`
	RoomName      string  `json:"room_name"`
	CinemaID      int64   `json:"cinema_id"`
	CinemaName    string  `json:"cinema_name"`
	CinemaAddress string  `json:"cinema_address"`
	StartTime     string  `json:"start_time"`
	EndTime       string  `json:"end_time"`
	BasePrice     int64   `json:"base_price"`
	Status        string  `json:"status"`
	CreatedAt     *string `json:"created_at,omitempty"`
	MovieTitle    *string `json:"movie_title,omitempty"`
}

// ConcessionResponse mirrors com.ptit.movie.dto.response.ConcessionResponse.
type ConcessionResponse struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	Price       int64   `json:"price"`
	ImageURL    *string `json:"image_url,omitempty"`
	Category    string  `json:"category"`
	IsActive    *bool   `json:"is_active,omitempty"`
	Stock       int     `json:"stock"`
}

// ReviewRequest mirrors com.ptit.movie.dto.request.ReviewRequest.
// UserID and IsSpoiler are accepted for contract compatibility and intentionally ignored.
type ReviewRequest struct {
	UserID    *int64 `json:"user_id"`
	MovieID   *int64 `json:"movie_id" validate:"required"`
	Rating    *int   `json:"rating" validate:"required,min=1,max=5"`
	Comment   string `json:"comment" validate:"required"`
	IsSpoiler *bool  `json:"is_spoiler"`
}

// ReviewResponse mirrors com.ptit.movie.dto.response.ReviewResponse.
type ReviewResponse struct {
	ID         int64   `json:"id"`
	UserID     *int64  `json:"user_id,omitempty"`
	MovieID    int64   `json:"movie_id"`
	Rating     int     `json:"rating"`
	Comment    *string `json:"comment,omitempty"`
	IsSpoiler  *bool   `json:"is_spoiler,omitempty"`
	CreatedAt  *string `json:"created_at,omitempty"`
	UserName   *string `json:"user_name,omitempty"`
	UserAvatar *string `json:"user_avatar,omitempty"`
}

// PromotionResponse mirrors com.ptit.movie.dto.response.PromotionResponse.
type PromotionResponse struct {
	ID            int64   `json:"id"`
	Code          string  `json:"code"`
	Description   *string `json:"description,omitempty"`
	DiscountType  string  `json:"discount_type"`
	DiscountValue int64   `json:"discount_value"`
	MinOrderValue *int64  `json:"min_order_value,omitempty"`
	MaxDiscount   *int64  `json:"max_discount,omitempty"`
	UsageLimit    *int    `json:"usage_limit,omitempty"`
	UsedCount     int     `json:"used_count"`
	StartTime     string  `json:"start_time"`
	EndTime       string  `json:"end_time"`
	IsActive      *bool   `json:"is_active,omitempty"`
	CreatedAt     *string `json:"created_at,omitempty"`
}

// PromotionApplyResponse mirrors com.ptit.movie.dto.response.PromotionApplyResponse.
type PromotionApplyResponse struct {
	DiscountAmount int64  `json:"discount_amount"`
	FinalAmount    int64  `json:"final_amount"`
	Message        string `json:"message"`
}

// NewsPostResponse mirrors com.ptit.movie.dto.response.NewsPostResponse plus festival & audit metadata.
type NewsPostResponse struct {
	ID           int64   `json:"id"`
	Title        string  `json:"title"`
	Slug         string  `json:"slug"`
	ThumbnailURL *string `json:"thumbnail_url,omitempty"`
	Summary      *string `json:"summary,omitempty"`
	Content      string  `json:"content"`
	Category     *string `json:"category,omitempty"`
	AuthorID     *int64  `json:"author_id,omitempty"`
	ViewCount    *int    `json:"view_count,omitempty"`
	IsPublished  *bool   `json:"is_published,omitempty"`
	EventDate    *string `json:"event_date,omitempty"`
	Location     *string `json:"location,omitempty"`
	Images       *string `json:"images,omitempty"`
	CreatedAt    *string `json:"created_at,omitempty"`
	UpdatedAt    *string `json:"updated_at,omitempty"`
}

func cloneStringPtr(src *string) *string {
	if src == nil {
		return nil
	}
	v := *src
	return &v
}

func cloneInt64Ptr(src *int64) *int64 {
	if src == nil {
		return nil
	}
	v := *src
	return &v
}

func cloneMovieDTO(src MovieResponseDTO) MovieResponseDTO {
	out := src
	out.Description = cloneStringPtr(src.Description)
	out.ReleaseDate = cloneStringPtr(src.ReleaseDate)
	out.EndDate = cloneStringPtr(src.EndDate)
	out.PosterURL = cloneStringPtr(src.PosterURL)
	out.TrailerURL = cloneStringPtr(src.TrailerURL)
	out.Type = cloneStringPtr(src.Type)
	out.Country = cloneStringPtr(src.Country)
	out.CreatedAt = cloneStringPtr(src.CreatedAt)
	out.UpdatedAt = cloneStringPtr(src.UpdatedAt)
	out.DirectorID = cloneInt64Ptr(src.DirectorID)
	out.DirectorName = cloneStringPtr(src.DirectorName)

	out.GenreIDs = make([]int32, len(src.GenreIDs))
	copy(out.GenreIDs, src.GenreIDs)
	out.GenreNames = make([]string, len(src.GenreNames))
	copy(out.GenreNames, src.GenreNames)
	out.ActorIDs = make([]int64, len(src.ActorIDs))
	copy(out.ActorIDs, src.ActorIDs)
	out.ActorNames = make([]string, len(src.ActorNames))
	copy(out.ActorNames, src.ActorNames)
	return out
}

func cloneMoviePage(src httpx.PageResponse[MovieResponseDTO]) httpx.PageResponse[MovieResponseDTO] {
	content := make([]MovieResponseDTO, len(src.Content))
	for i, item := range src.Content {
		content[i] = cloneMovieDTO(item)
	}
	return httpx.PageResponse[MovieResponseDTO]{
		Content:       content,
		PageNo:        src.PageNo,
		PageSize:      src.PageSize,
		TotalElements: src.TotalElements,
		TotalPages:    src.TotalPages,
		Last:          src.Last,
	}
}
