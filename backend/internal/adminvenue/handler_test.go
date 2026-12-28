package adminvenue

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/cache"
	"cinema-hub-backend-go/internal/catalog"
	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/security"
	"cinema-hub-backend-go/internal/server"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/go-chi/chi/v5"
	"github.com/go-sql-driver/mysql"
)

type stubUserLoader struct {
	users map[string]*security.AuthPrincipal
}

func (l *stubUserLoader) LoadByEmail(_ context.Context, email string) (*security.AuthPrincipal, error) {
	return l.users[email], nil
}

func newTestRouter(t *testing.T, repo Repository, catReader CatalogReader, catLookup CatalogLookup) (http.Handler, sqlmock.Sqlmock, *security.JWTService, func()) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	jwtSvc, err := security.NewJWTService("0123456789abcdef0123456789abcdef", 15*time.Minute, 24*time.Hour)
	if err != nil {
		t.Fatalf("NewJWTService: %v", err)
	}
	loader := &stubUserLoader{
		users: map[string]*security.AuthPrincipal{
			"admin@test.local":    {ID: 1, Email: "admin@test.local", Roles: []string{"ADMIN"}, Active: true},
			"staff@test.local":    {ID: 2, Email: "staff@test.local", Roles: []string{"STAFF"}, Active: true},
			"user@test.local":     {ID: 3, Email: "user@test.local", Roles: []string{"USER"}, Active: true},
			"disabled@test.local": {ID: 4, Email: "disabled@test.local", Roles: []string{"ADMIN"}, Active: false},
		},
	}
	svc := NewService(db, repo, catReader, catLookup, cache.NewManager())
	h := NewHandler(svc, nil)
	router := server.NewRouter(server.Dependencies{
		JWT:        jwtSvc,
		UserLoader: loader,
		Registrars: []server.RouteRegistrar{h},
	})
	return router, mock, jwtSvc, func() { _ = db.Close() }
}

func bearerFor(t *testing.T, jwtSvc *security.JWTService, email string) string {
	t.Helper()
	tok, err := jwtSvc.GenerateAccessToken(email)
	if err != nil {
		t.Fatalf("GenerateAccessToken(%s): %v", email, err)
	}
	return "Bearer " + tok
}

func TestHandlerRegistersExactly25AdminRoutes(t *testing.T) {
	router, _, _, cleanup := newTestRouter(t, &stubRepo{}, &fakeCatalogReader{}, &fakeCatalogLookup{})
	defer cleanup()

	var routes []string
	err := chi.Walk(router.(chi.Routes), func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if strings.HasPrefix(route, "/api/v1/admin/") {
			routes = append(routes, method+" "+route)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("chi.Walk: %v", err)
	}
	sort.Strings(routes)

	expected := []string{
		"DELETE /api/v1/admin/cinemas/{id}",
		"DELETE /api/v1/admin/screen-seats/{id}",
		"DELETE /api/v1/admin/screens/{id}",
		"DELETE /api/v1/admin/showtimes/{id}",
		"GET /api/v1/admin/cinemas",
		"GET /api/v1/admin/cinemas/city/{city}",
		"GET /api/v1/admin/cinemas/{id}",
		"GET /api/v1/admin/cinemas/{id}/delete-preview",
		"GET /api/v1/admin/screen-seats",
		"GET /api/v1/admin/screen-seats/room/{roomId}",
		"GET /api/v1/admin/screen-seats/{id}",
		"GET /api/v1/admin/screens",
		"GET /api/v1/admin/screens/{id}",
		"GET /api/v1/admin/screens/{id}/delete-preview",
		"GET /api/v1/admin/seat-types",
		"GET /api/v1/admin/showtimes",
		"GET /api/v1/admin/showtimes/{id}",
		"POST /api/v1/admin/cinemas",
		"POST /api/v1/admin/screen-seats",
		"POST /api/v1/admin/screens",
		"POST /api/v1/admin/showtimes",
		"PUT /api/v1/admin/cinemas/{id}",
		"PUT /api/v1/admin/screen-seats/{id}",
		"PUT /api/v1/admin/screens/{id}",
		"PUT /api/v1/admin/showtimes/{id}",
	}
	sort.Strings(expected)
	if len(routes) != 25 || strings.Join(routes, "\n") != strings.Join(expected, "\n") {
		t.Fatalf("registered routes (%d):\n%s\nwant (%d):\n%s",
			len(routes), strings.Join(routes, "\n"), len(expected), strings.Join(expected, "\n"))
	}
}

func TestHandlerRBACMatrixAll25Routes(t *testing.T) {
	router, _, jwtSvc, cleanup := newTestRouter(t, &stubRepo{}, &fakeCatalogReader{}, &fakeCatalogLookup{})
	defer cleanup()

	endpoints := []struct{ method, path, body string }{
		{"GET", "/api/v1/admin/cinemas", ""},
		{"GET", "/api/v1/admin/cinemas/city/Ha%20Noi", ""},
		{"GET", "/api/v1/admin/cinemas/1", ""},
		{"POST", "/api/v1/admin/cinemas", `{}`},
		{"PUT", "/api/v1/admin/cinemas/1", `{}`},
		{"GET", "/api/v1/admin/cinemas/1/delete-preview", ""},
		{"DELETE", "/api/v1/admin/cinemas/1", ""},
		{"GET", "/api/v1/admin/screens", ""},
		{"GET", "/api/v1/admin/screens/1", ""},
		{"POST", "/api/v1/admin/screens", `{}`},
		{"PUT", "/api/v1/admin/screens/1", `{}`},
		{"GET", "/api/v1/admin/screens/1/delete-preview", ""},
		{"DELETE", "/api/v1/admin/screens/1", ""},
		{"GET", "/api/v1/admin/screen-seats", ""},
		{"GET", "/api/v1/admin/screen-seats/room/1", ""},
		{"GET", "/api/v1/admin/screen-seats/1", ""},
		{"POST", "/api/v1/admin/screen-seats", `{}`},
		{"PUT", "/api/v1/admin/screen-seats/1", `{}`},
		{"DELETE", "/api/v1/admin/screen-seats/1", ""},
		{"GET", "/api/v1/admin/seat-types", ""},
		{"GET", "/api/v1/admin/showtimes", ""},
		{"GET", "/api/v1/admin/showtimes/1", ""},
		{"POST", "/api/v1/admin/showtimes", `{}`},
		{"PUT", "/api/v1/admin/showtimes/1", `{}`},
		{"DELETE", "/api/v1/admin/showtimes/1", ""},
	}

	checks := []struct {
		name       string
		authHeader string
		wantStatus int
	}{
		{"anonymous", "", http.StatusUnauthorized},
		{"invalid_token", "Bearer not-a-jwt", http.StatusUnauthorized},
		{"disabled_admin", bearerFor(t, jwtSvc, "disabled@test.local"), http.StatusUnauthorized},
		{"role_user", bearerFor(t, jwtSvc, "user@test.local"), http.StatusForbidden},
		{"role_staff", bearerFor(t, jwtSvc, "staff@test.local"), http.StatusForbidden},
	}

	for _, ep := range endpoints {
		for _, chk := range checks {
			req := httptest.NewRequest(ep.method, ep.path, bytes.NewBufferString(ep.body))
			if ep.body != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			if chk.authHeader != "" {
				req.Header.Set("Authorization", chk.authHeader)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != chk.wantStatus {
				t.Errorf("%s %s [%s]: got %d, want %d (body=%s)",
					ep.method, ep.path, chk.name, rec.Code, chk.wantStatus, rec.Body.String())
			}
		}
	}
}

type cityCaptureReader struct {
	fakeCatalogReader
	lastCity string
}

func (c *cityCaptureReader) GetCinemasByCity(_ context.Context, city string) ([]catalog.CinemaResponse, error) {
	c.lastCity = city
	return []catalog.CinemaResponse{}, nil
}

type errCreateCinemaRepo struct {
	stubRepo
	err error
}

func (e *errCreateCinemaRepo) CreateCinema(ctx context.Context, rec CinemaRecord) (int64, error) {
	if e.err != nil {
		return 0, e.err
	}
	return e.stubRepo.CreateCinema(ctx, rec)
}

func (e *errCreateCinemaRepo) ListSeatTypes(context.Context) ([]SeatTypeRecord, error) {
	return []SeatTypeRecord{{ID: 1, Name: "STANDARD", ExtraPrice: 0}}, nil
}

func (e *errCreateCinemaRepo) ListAllShowtimes(context.Context) ([]catalog.ShowtimeRecord, error) {
	if e.showtimeForUpdate != nil {
		st := e.showtimeForUpdate
		return []catalog.ShowtimeRecord{{
			ID: st.ID, MovieID: st.MovieID, RoomID: st.RoomID, RoomName: "R1",
			CinemaID: 1, CinemaName: "CGV", CinemaAddress: "Addr",
			StartTime: st.StartTime, EndTime: st.EndTime, BasePrice: st.BasePrice,
			StoredStatus: st.Status,
		}}, nil
	}
	return []catalog.ShowtimeRecord{}, nil
}

func (e *errCreateCinemaRepo) ListRooms(context.Context) ([]RoomRecord, error) {
	if e.roomByID != nil {
		return []RoomRecord{*e.roomByID}, nil
	}
	return []RoomRecord{}, nil
}

func (e *errCreateCinemaRepo) ListSeats(context.Context) ([]SeatRecord, error) {
	if e.seatForUpdate != nil {
		return []SeatRecord{*e.seatForUpdate}, nil
	}
	return []SeatRecord{}, nil
}

func (e *errCreateCinemaRepo) ListSeatsByRoom(context.Context, int64) ([]SeatRecord, error) {
	if e.seatForUpdate != nil {
		return []SeatRecord{*e.seatForUpdate}, nil
	}
	return []SeatRecord{}, nil
}

func (e *errCreateCinemaRepo) GetSeatByID(context.Context, int64) (*SeatRecord, error) {
	return e.seatForUpdate, nil
}

func TestHandlerContractsEnvelopesErrorsAndMessages(t *testing.T) {
	cityReader := &cityCaptureReader{}
	name := "CGV"
	repo := &errCreateCinemaRepo{
		stubRepo: stubRepo{
			cinemaForUpdate:   &CinemaRecord{ID: 1, Name: &name},
			blockingShowtimes: []domain.ShowtimeDeleteConstraint{{RoomName: "R1", MovieTitle: "M", StartTime: "2026-06-21T10:00:00", Status: "SCHEDULED"}},
			movieInfo:         &MovieScheduleInfo{ID: 1, Title: "M", DurationMinutes: func() *int { d := 120; return &d }()},
			lockedRooms:       map[int64]RoomRecord{1: {ID: 1, Name: "R1", RoomType: "2D", Capacity: 50}},
		},
	}
	lookup := &fakeCatalogLookup{
		showtime: &catalog.ShowtimeRecord{
			ID: 41, MovieID: 1, RoomID: 1, RoomName: "R1", CinemaID: 1, CinemaName: "CGV",
			CinemaAddress: "Addr", StartTime: time.Now().Add(48 * time.Hour), EndTime: time.Now().Add(50 * time.Hour),
			BasePrice: 0,
		},
	}
	router, mock, jwtSvc, cleanup := newTestRouter(t, repo, cityReader, lookup)
	defer cleanup()
	adminAuth := bearerFor(t, jwtSvc, "admin@test.local")

	do := func(method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		req.Header.Set("Authorization", adminAuth)
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	// Static route /city/Ha%20Noi decodes cleanly before {id}
	rec := do("GET", "/api/v1/admin/cinemas/city/Ha%20Noi", "")
	if rec.Code != http.StatusOK || cityReader.lastCity != "Ha Noi" {
		t.Fatalf("city route: code=%d lastCity=%q body=%s", rec.Code, cityReader.lastCity, rec.Body.String())
	}

	// Bad path integer -> 400 VALIDATION_ERROR
	rec = do("GET", "/api/v1/admin/cinemas/abc", "")
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"VALIDATION_ERROR"`) {
		t.Fatalf("bad id: code=%d body=%s", rec.Code, rec.Body.String())
	}

	// Malformed JSON -> 400 INVALID_REQUEST_BODY
	rec = do("POST", "/api/v1/admin/showtimes", `{"start_time":"2026-07-01T10:00:00Z"}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"INVALID_REQUEST_BODY"`) {
		t.Fatalf("malformed showtime json: code=%d body=%s", rec.Code, rec.Body.String())
	}

	// Seat types preserves extra_price:0
	rec = do("GET", "/api/v1/admin/seat-types", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"extra_price":0`) {
		t.Fatalf("seat-types: code=%d body=%s", rec.Code, rec.Body.String())
	}

	// Soft-delete blocked -> 409 SOFT_DELETE_BLOCKED with preview in data
	mock.ExpectBegin()
	mock.ExpectRollback()
	rec = do("DELETE", "/api/v1/admin/cinemas/1", "")
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), `"SOFT_DELETE_BLOCKED"`) || !strings.Contains(rec.Body.String(), `"target_type":"CINEMA"`) {
		t.Fatalf("blocked delete: code=%d body=%s", rec.Code, rec.Body.String())
	}

	// Unblocked DELETE omits data and uses exact Vietnamese message for showtime
	scheduled := domain.ShowtimeStatusScheduled
	repo.showtimeForUpdate = &ShowtimeWriteRecord{ID: 41, MovieID: 1, RoomID: 1, Status: &scheduled}
	mock.ExpectBegin()
	mock.ExpectCommit()
	rec = do("DELETE", "/api/v1/admin/showtimes/41", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"Xóa suất chiếu thành công"`) || strings.Contains(rec.Body.String(), `"data":`) {
		t.Fatalf("delete showtime: code=%d body=%s", rec.Code, rec.Body.String())
	}

	// CreateShowtime 201 + Vietnamese message + base_price:0 preserved
	future := time.Now().Add(48 * time.Hour).Format("2006-01-02T15:04:05")
	mock.ExpectBegin()
	mock.ExpectCommit()
	rec = do("POST", "/api/v1/admin/showtimes", `{"movie_id":1,"room_id":1,"start_time":"`+future+`","base_price":0}`)
	if rec.Code != http.StatusCreated || !strings.Contains(rec.Body.String(), `"Tạo suất chiếu thành công"`) || !strings.Contains(rec.Body.String(), `"base_price":0`) {
		t.Fatalf("create showtime: code=%d body=%s", rec.Code, rec.Body.String())
	}

	// UpdateShowtime negative base_price -> 400 VALIDATION_ERROR (matching ShowtimeRequest @PositiveOrZero)
	rec = do("PUT", "/api/v1/admin/showtimes/41", `{"base_price":-1}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"VALIDATION_ERROR"`) || !strings.Contains(rec.Body.String(), `"base_price: basePrice must be greater than or equal to 0"`) {
		t.Fatalf("update showtime neg base_price: code=%d body=%s", rec.Code, rec.Body.String())
	}

	// MySQL integrity codes map to accurate HTTP statuses and messages
	cases := []struct {
		code   uint16
		status int
		msg    string
	}{
		{1048, http.StatusBadRequest, "Invalid or missing required field value."},
		{1062, http.StatusConflict, "Data already exists."},
		{1406, http.StatusBadRequest, "Input value exceeds maximum allowed length."},
		{1451, http.StatusBadRequest, "Cannot complete request because related data still exists."},
	}
	for _, tc := range cases {
		repo.err = &mysql.MySQLError{Number: tc.code, Message: "constraint"}
		mock.ExpectBegin()
		mock.ExpectRollback()
		rec = do("POST", "/api/v1/admin/cinemas", `{}`)
		var env struct {
			Success bool   `json:"success"`
			Message string `json:"message"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &env)
		if rec.Code != tc.status || env.Success || env.Message != tc.msg {
			t.Fatalf("mysql %d: code=%d want=%d body=%s", tc.code, rec.Code, tc.status, rec.Body.String())
		}
	}
}

func TestHandlerActiveAdminAllowsAll25Routes(t *testing.T) {
	name := "CGV"
	cid := int64(1)
	rowA := "A"
	seatNum := 1
	seatTypeName := "STANDARD"
	active := true
	dur := 120
	rel, endDate := "2026-01-01", "2099-12-31"
	startTime := time.Now().Add(48 * time.Hour)
	future := startTime.Format("2006-01-02T15:04:05")
	scheduled := domain.ShowtimeStatusScheduled
	repo := &errCreateCinemaRepo{
		stubRepo: stubRepo{
			cinemaForUpdate:    &CinemaRecord{ID: 1, Name: &name},
			roomByID:           &RoomRecord{ID: 1, CinemaID: &cid, Name: "R1", RoomType: "2D", Capacity: 50, IsActive: &active},
			lockedRooms:        map[int64]RoomRecord{1: {ID: 1, CinemaID: &cid, Name: "R1", RoomType: "2D", Capacity: 50, IsActive: &active}},
			peekSeatFound:      true,
			peekSeatRoomID:     &cid,
			seatForUpdate:      &SeatRecord{ID: 1, RoomID: &cid, Row: &rowA, SeatNumber: &seatNum, SeatTypeName: &seatTypeName, IsActive: &active},
			movieInfo:          &MovieScheduleInfo{ID: 1, Title: "M", DurationMinutes: &dur, ReleaseDate: &rel, EndDate: &endDate},
			peekShowtimeFound:  true,
			peekShowtimeRoomID: 1,
			showtimeForUpdate:  &ShowtimeWriteRecord{ID: 1, MovieID: 1, RoomID: 1, StartTime: startTime, EndTime: startTime.Add(2 * time.Hour), BasePrice: 80000, Status: &scheduled},
		},
	}
	catReader := &fakeCatalogReader{
		cinemas:  []catalog.CinemaResponse{{ID: 1, Name: "CGV", RoomCount: 1}},
		cinema:   &catalog.CinemaResponse{ID: 1, Name: "CGV", RoomCount: 1},
		showtime: &catalog.ShowtimeResponse{ID: 1, MovieID: 1, RoomID: 1, ScreenID: 1, BasePrice: 80000, Status: "SCHEDULED"},
	}
	catLookup := &fakeCatalogLookup{
		roomCount: 1,
		showtime: &catalog.ShowtimeRecord{
			ID: 1, MovieID: 1, RoomID: 1, RoomName: "R1", CinemaID: 1, CinemaName: "CGV",
			CinemaAddress: "Addr", StartTime: startTime, EndTime: startTime.Add(2 * time.Hour), BasePrice: 80000,
		},
	}
	router, mock, jwtSvc, cleanup := newTestRouter(t, repo, catReader, catLookup)
	defer cleanup()
	adminAuth := bearerFor(t, jwtSvc, "admin@test.local")

	cases := []struct {
		method, path, body string
		wantStatus         int
		wantMsg            string
		hasTx              bool
		expectNoData       bool
		wantDataContains   []string
	}{
		{"GET", "/api/v1/admin/cinemas", "", http.StatusOK, "Success", false, false, []string{`"name":"CGV"`, `"room_count":1`}},
		{"GET", "/api/v1/admin/cinemas/city/HaNoi", "", http.StatusOK, "Success", false, false, []string{`"name":"CGV"`, `"room_count":1`}},
		{"GET", "/api/v1/admin/cinemas/1", "", http.StatusOK, "Success", false, false, []string{`"id":1`, `"name":"CGV"`, `"room_count":1`}},
		{"POST", "/api/v1/admin/cinemas", `{"name":"CGV"}`, http.StatusCreated, "Created successfully", true, false, []string{`"id":11`, `"name":"CGV"`, `"is_active":true`, `"room_count":0`}},
		{"PUT", "/api/v1/admin/cinemas/1", `{"name":"CGV2"}`, http.StatusOK, "Updated successfully", true, false, []string{`"id":1`, `"name":"CGV2"`, `"room_count":1`}},
		{"GET", "/api/v1/admin/cinemas/1/delete-preview", "", http.StatusOK, "Delete preview", false, false, []string{`"target_type":"CINEMA"`, `"room_count":1`, `"seat_count":0`, `"showtimes":[]`, `"tickets":[]`}},
		{"DELETE", "/api/v1/admin/cinemas/1", "", http.StatusOK, "Deleted successfully", true, true, nil},
		{"GET", "/api/v1/admin/screens", "", http.StatusOK, "Success", false, false, []string{`"id":1`, `"cinema_id":1`, `"name":"R1"`, `"room_type":"2D"`, `"capacity":50`, `"is_active":true`}},
		{"GET", "/api/v1/admin/screens/1", "", http.StatusOK, "Success", false, false, []string{`"id":1`, `"name":"R1"`, `"capacity":50`}},
		{"POST", "/api/v1/admin/screens", `{"cinema_id":1,"name":"R1","room_type":"2D","capacity":50,"is_active":true}`, http.StatusCreated, "Created successfully", true, false, []string{`"id":21`, `"cinema_id":1`, `"name":"R1"`, `"capacity":50`, `"is_active":true`}},
		{"PUT", "/api/v1/admin/screens/1", `{"cinema_id":1,"name":"R1","room_type":"2D","capacity":50,"is_active":false}`, http.StatusOK, "Updated successfully", true, false, []string{`"id":1`, `"name":"R1"`, `"capacity":50`, `"is_active":false`}},
		{"GET", "/api/v1/admin/screens/1/delete-preview", "", http.StatusOK, "Delete preview", false, false, []string{`"target_type":"ROOM"`, `"room_count":1`, `"showtimes":[]`, `"tickets":[]`}},
		{"DELETE", "/api/v1/admin/screens/1", "", http.StatusOK, "Deleted successfully", true, true, nil},
		{"GET", "/api/v1/admin/screen-seats", "", http.StatusOK, "Success", false, false, []string{`"id":1`, `"room_id":1`, `"row":"A"`, `"seat_number":1`, `"seat_type":"STANDARD"`, `"is_active":true`}},
		{"GET", "/api/v1/admin/screen-seats/room/1", "", http.StatusOK, "Success", false, false, []string{`"id":1`, `"room_id":1`, `"row":"A"`, `"seat_number":1`}},
		{"GET", "/api/v1/admin/screen-seats/1", "", http.StatusOK, "Success", false, false, []string{`"id":1`, `"row":"A"`, `"seat_number":1`, `"seat_type":"STANDARD"`}},
		{"POST", "/api/v1/admin/screen-seats", `{"room_id":1,"row":"a","seat_number":1}`, http.StatusCreated, "Created successfully", true, false, []string{`"id":31`, `"room_id":1`, `"row":"A"`, `"seat_number":1`, `"is_active":true`}},
		{"PUT", "/api/v1/admin/screen-seats/1", `{"row":"b","seat_number":2}`, http.StatusOK, "Updated successfully", true, false, []string{`"id":1`, `"row":"B"`, `"seat_number":2`}},
		{"DELETE", "/api/v1/admin/screen-seats/1", "", http.StatusOK, "Deleted successfully", true, true, nil},
		{"GET", "/api/v1/admin/seat-types", "", http.StatusOK, "Success", false, false, []string{`"id":1`, `"name":"STANDARD"`, `"extra_price":0`}},
		{"GET", "/api/v1/admin/showtimes", "", http.StatusOK, "Success", false, false, []string{`"id":1`, `"room_id":1`, `"screen_id":1`, `"base_price":80000`, `"status":"SCHEDULED"`}},
		{"GET", "/api/v1/admin/showtimes/1", "", http.StatusOK, "Success", false, false, []string{`"id":1`, `"room_id":1`, `"screen_id":1`, `"base_price":80000`, `"status":"SCHEDULED"`}},
		{"POST", "/api/v1/admin/showtimes", `{"movie_id":1,"room_id":1,"start_time":"` + future + `","base_price":80000}`, http.StatusCreated, "Tạo suất chiếu thành công", true, false, []string{`"id":1`, `"room_id":1`, `"screen_id":1`, `"base_price":80000`, `"status":"SCHEDULED"`}},
		{"PUT", "/api/v1/admin/showtimes/1", `{"base_price":90000}`, http.StatusOK, "Cập nhật suất chiếu thành công", true, false, []string{`"id":1`, `"room_id":1`, `"screen_id":1`, `"base_price":80000`, `"status":"SCHEDULED"`}},
		{"DELETE", "/api/v1/admin/showtimes/1", "", http.StatusOK, "Xóa suất chiếu thành công", true, true, nil},
	}

	for _, tc := range cases {
		if tc.hasTx {
			mock.ExpectBegin()
			mock.ExpectCommit()
		}
		req := httptest.NewRequest(tc.method, tc.path, bytes.NewBufferString(tc.body))
		req.Header.Set("Authorization", adminAuth)
		if tc.body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		var env struct {
			Success bool            `json:"success"`
			Message string          `json:"message"`
			Data    json.RawMessage `json:"data"`
		}
		rawBody := rec.Body.String()
		if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
			t.Fatalf("%s %s invalid json: %v (body=%s)", tc.method, tc.path, err, rawBody)
		}
		if rec.Code != tc.wantStatus || !env.Success || env.Message != tc.wantMsg {
			t.Errorf("%s %s: got (%d, %v, %q), want (%d, true, %q) body=%s",
				tc.method, tc.path, rec.Code, env.Success, env.Message, tc.wantStatus, tc.wantMsg, rawBody)
		}
		if tc.expectNoData {
			if strings.Contains(rawBody, `"data":`) || len(env.Data) != 0 {
				t.Errorf("%s %s expected no data field, got body=%s", tc.method, tc.path, rawBody)
			}
			continue
		}
		dataStr := string(env.Data)
		if len(env.Data) == 0 {
			t.Errorf("%s %s missing data payload, body=%s", tc.method, tc.path, rawBody)
			continue
		}
		for _, wantSub := range tc.wantDataContains {
			if !strings.Contains(dataStr, wantSub) {
				t.Errorf("%s %s data=%s missing %s", tc.method, tc.path, dataStr, wantSub)
			}
		}
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sqlmock expectations: %v", err)
	}
}
