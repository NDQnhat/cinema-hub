package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
)

func TestActuatorHealthPublicAndAuthorized(t *testing.T) {
	// DB UP.
	routerUp, jwtSvc := newTestRouter(t, &fakeDB{})
	userTok, _ := jwtSvc.GenerateAccessToken("user@cinema.vn")

	recAnon := httptest.NewRecorder()
	routerUp.ServeHTTP(recAnon, httptest.NewRequest(http.MethodGet, "/api/v1/actuator/health", nil))
	if recAnon.Code != http.StatusOK || strings.TrimSpace(recAnon.Body.String()) != `{"status":"UP"}` {
		t.Fatalf("anon health UP = %d %s", recAnon.Code, recAnon.Body.String())
	}

	reqAuth := httptest.NewRequest(http.MethodGet, "/api/v1/actuator/health", nil)
	reqAuth.Header.Set("Authorization", "Bearer "+userTok)
	recAuth := httptest.NewRecorder()
	routerUp.ServeHTTP(recAuth, reqAuth)
	if recAuth.Code != http.StatusOK || !strings.Contains(recAuth.Body.String(), `"MySQL Connection is OK"`) {
		t.Fatalf("auth health UP = %d %s", recAuth.Code, recAuth.Body.String())
	}

	// DB DOWN: public callers must NOT receive DB error text.
	routerDown, jwtSvcDown := newTestRouter(t, &fakeDB{pingErr: errors.New("mysql password=secret host=internal")})
	userTokDown, _ := jwtSvcDown.GenerateAccessToken("user@cinema.vn")

	recDownAnon := httptest.NewRecorder()
	routerDown.ServeHTTP(recDownAnon, httptest.NewRequest(http.MethodGet, "/api/v1/actuator/health", nil))
	if recDownAnon.Code != http.StatusServiceUnavailable || strings.TrimSpace(recDownAnon.Body.String()) != `{"status":"DOWN"}` {
		t.Fatalf("anon health DOWN = %d %s", recDownAnon.Code, recDownAnon.Body.String())
	}

	reqDownAuth := httptest.NewRequest(http.MethodGet, "/api/v1/actuator/health", nil)
	reqDownAuth.Header.Set("Authorization", "Bearer "+userTokDown)
	recDownAuth := httptest.NewRecorder()
	routerDown.ServeHTTP(recDownAuth, reqDownAuth)
	if recDownAuth.Code != http.StatusServiceUnavailable || strings.Contains(recDownAuth.Body.String(), "secret") || !strings.Contains(recDownAuth.Body.String(), `"MySQL Connection is not valid"`) {
		t.Fatalf("auth health DOWN leaked details or mismatched: %d %s", recDownAuth.Code, recDownAuth.Body.String())
	}
}

func TestActuatorInfoAndMetricsRBAC(t *testing.T) {
	router, jwtSvc := newTestRouter(t, &fakeDB{})
	adminTok, _ := jwtSvc.GenerateAccessToken("admin@cinema.vn")
	staffTok, _ := jwtSvc.GenerateAccessToken("staff@cinema.vn")

	for _, path := range []string{"/api/v1/actuator/info", "/api/v1/actuator/metrics"} {
		// Unauthenticated -> 401
		rec401 := httptest.NewRecorder()
		router.ServeHTTP(rec401, httptest.NewRequest(http.MethodGet, path, nil))
		if rec401.Code != http.StatusUnauthorized || !strings.Contains(rec401.Body.String(), `"data":null`) {
			t.Fatalf("%s anon got %d %s", path, rec401.Code, rec401.Body.String())
		}

		// STAFF -> 403
		req403 := httptest.NewRequest(http.MethodGet, path, nil)
		req403.Header.Set("Authorization", "Bearer "+staffTok)
		rec403 := httptest.NewRecorder()
		router.ServeHTTP(rec403, req403)
		if rec403.Code != http.StatusForbidden || !strings.Contains(rec403.Body.String(), `"data":null`) {
			t.Fatalf("%s STAFF got %d %s", path, rec403.Code, rec403.Body.String())
		}
	}

	// ADMIN info -> 200
	reqInfo := httptest.NewRequest(http.MethodGet, "/api/v1/actuator/info", nil)
	reqInfo.Header.Set("Authorization", "Bearer "+adminTok)
	recInfo := httptest.NewRecorder()
	router.ServeHTTP(recInfo, reqInfo)
	if recInfo.Code != http.StatusOK || !strings.Contains(recInfo.Body.String(), `"cinema-hub-backend-go"`) {
		t.Fatalf("ADMIN info got %d %s", recInfo.Code, recInfo.Body.String())
	}

	// ADMIN metrics -> 200 sorted names array
	reqMetrics := httptest.NewRequest(http.MethodGet, "/api/v1/actuator/metrics", nil)
	reqMetrics.Header.Set("Authorization", "Bearer "+adminTok)
	recMetrics := httptest.NewRecorder()
	router.ServeHTTP(recMetrics, reqMetrics)
	if recMetrics.Code != http.StatusOK {
		t.Fatalf("ADMIN metrics got %d %s", recMetrics.Code, recMetrics.Body.String())
	}
	var m metricsResponse
	if err := json.Unmarshal(recMetrics.Body.Bytes(), &m); err != nil {
		t.Fatalf("unmarshal metrics: %v", err)
	}
	if len(m.Names) == 0 || !sort.StringsAreSorted(m.Names) {
		t.Fatalf("expected non-empty sorted metrics names, got %v", m.Names)
	}
}
