package main

import (
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/cache"
	"cinema-hub-backend-go/internal/config"
	"cinema-hub-backend-go/internal/mail"
	"cinema-hub-backend-go/internal/security"
	"cinema-hub-backend-go/internal/server"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/go-chi/chi/v5"
)

var goldenJavaControllerRoutes = []string{
	"DELETE /api/v1/admin/actors/{id}",
	"DELETE /api/v1/admin/bookings/{id}",
	"DELETE /api/v1/admin/cinemas/{id}",
	"DELETE /api/v1/admin/combos/{id}",
	"DELETE /api/v1/admin/directors/{id}",
	"DELETE /api/v1/admin/festivals/{id}",
	"DELETE /api/v1/admin/genres/{id}",
	"DELETE /api/v1/admin/movies/{id}",
	"DELETE /api/v1/admin/news/{id}",
	"DELETE /api/v1/admin/payments/{id}",
	"DELETE /api/v1/admin/price-tickets/{id}",
	"DELETE /api/v1/admin/promotions/{id}",
	"DELETE /api/v1/admin/screen-seats/{id}",
	"DELETE /api/v1/admin/screens/{id}",
	"DELETE /api/v1/admin/showtimes/{id}",
	"DELETE /api/v1/admin/users/{id}",
	"DELETE /api/v1/notifications/{id}",
	"GET /api/v1/admin/actors",
	"GET /api/v1/admin/actors/{id}",
	"GET /api/v1/admin/bookings",
	"GET /api/v1/admin/bookings/user/{userId}",
	"GET /api/v1/admin/bookings/{id}",
	"GET /api/v1/admin/cinemas",
	"GET /api/v1/admin/cinemas/city/{city}",
	"GET /api/v1/admin/cinemas/{id}",
	"GET /api/v1/admin/cinemas/{id}/delete-preview",
	"GET /api/v1/admin/combos",
	"GET /api/v1/admin/dashboard/revenue-7days",
	"GET /api/v1/admin/dashboard/top-movies",
	"GET /api/v1/admin/directors",
	"GET /api/v1/admin/directors/{id}",
	"GET /api/v1/admin/festivals",
	"GET /api/v1/admin/genres",
	"GET /api/v1/admin/genres/{id}",
	"GET /api/v1/admin/loyalty/config",
	"GET /api/v1/admin/loyalty/members",
	"GET /api/v1/admin/movies",
	"GET /api/v1/admin/movies/now-playing",
	"GET /api/v1/admin/movies/search",
	"GET /api/v1/admin/movies/upcoming",
	"GET /api/v1/admin/movies/{id}",
	"GET /api/v1/admin/news",
	"GET /api/v1/admin/news/{id}",
	"GET /api/v1/admin/payments",
	"GET /api/v1/admin/payments/booking/{bookingId}",
	"GET /api/v1/admin/payments/{id}",
	"GET /api/v1/admin/price-tickets",
	"GET /api/v1/admin/price-tickets/{id}",
	"GET /api/v1/admin/promotions",
	"GET /api/v1/admin/promotions/{id}",
	"GET /api/v1/admin/refunds",
	"GET /api/v1/admin/screen-seats",
	"GET /api/v1/admin/screen-seats/room/{roomId}",
	"GET /api/v1/admin/screen-seats/{id}",
	"GET /api/v1/admin/screens",
	"GET /api/v1/admin/screens/{id}",
	"GET /api/v1/admin/screens/{id}/delete-preview",
	"GET /api/v1/admin/seat-types",
	"GET /api/v1/admin/showtimes",
	"GET /api/v1/admin/showtimes/{id}",
	"GET /api/v1/admin/users",
	"GET /api/v1/admin/users/{id}",
	"GET /api/v1/auth/me",
	"GET /api/v1/bookings/my",
	"GET /api/v1/bookings/{id}",
	"GET /api/v1/bookings/{id}/refund-request",
	"GET /api/v1/cinemas",
	"GET /api/v1/cinemas/city/{city}",
	"GET /api/v1/cinemas/nearby",
	"GET /api/v1/cinemas/{id}",
	"GET /api/v1/combos",
	"GET /api/v1/genres",
	"GET /api/v1/genres/{id}",
	"GET /api/v1/loyalty/history",
	"GET /api/v1/loyalty/me",
	"GET /api/v1/loyalty/tiers",
	"GET /api/v1/movies",
	"GET /api/v1/movies/by-type",
	"GET /api/v1/movies/coming-soon",
	"GET /api/v1/movies/news",
	"GET /api/v1/movies/news/category/{category}",
	"GET /api/v1/movies/news/{id}",
	"GET /api/v1/movies/search",
	"GET /api/v1/movies/sort-by-duration",
	"GET /api/v1/movies/{id}",
	"GET /api/v1/notifications",
	"GET /api/v1/notifications/unread-count",
	"GET /api/v1/payments/payos/check-status/{orderCode}",
	"GET /api/v1/payments/sepay/check-status/{orderCode}",
	"GET /api/v1/promotions/public",
	"GET /api/v1/promotions/saved",
	"GET /api/v1/reviews/movie/{movieId}",
	"GET /api/v1/seats/showtime/{showtimeId}",
	"GET /api/v1/seats/showtime/{showtimeId}/stream",
	"GET /api/v1/showtimes/by-cinema",
	"GET /api/v1/showtimes/by-movie",
	"GET /api/v1/showtimes/by-movie/dates",
	"GET /api/v1/showtimes/{id}",
	"GET /api/v1/staff/bookings",
	"GET /api/v1/staff/bookings/{id}",
	"GET /api/v1/staff/payments",
	"GET /api/v1/staff/payments/booking/{bookingId}",
	"GET /api/v1/staff/payments/{id}",
	"GET /api/v1/staff/users",
	"GET /api/v1/staff/users/{id}",
	"PATCH /api/v1/admin/combos/{id}/stock",
	"PATCH /api/v1/notifications/read-all",
	"PATCH /api/v1/notifications/{id}/read",
	"POST /api/v1/admin/actors",
	"POST /api/v1/admin/bookings",
	"POST /api/v1/admin/cinemas",
	"POST /api/v1/admin/combos",
	"POST /api/v1/admin/directors",
	"POST /api/v1/admin/festivals",
	"POST /api/v1/admin/genres",
	"POST /api/v1/admin/loyalty/members/{userId}/adjust",
	"POST /api/v1/admin/movies",
	"POST /api/v1/admin/news",
	"POST /api/v1/admin/payments",
	"POST /api/v1/admin/payments/{id}/refund",
	"POST /api/v1/admin/price-tickets",
	"POST /api/v1/admin/promotions",
	"POST /api/v1/admin/refunds/{id}/approve",
	"POST /api/v1/admin/refunds/{id}/reject",
	"POST /api/v1/admin/screen-seats",
	"POST /api/v1/admin/screens",
	"POST /api/v1/admin/showtimes",
	"POST /api/v1/admin/users",
	"POST /api/v1/auth/change-password",
	"POST /api/v1/auth/forgot-password",
	"POST /api/v1/auth/forgot-password/verify-otp",
	"POST /api/v1/auth/google",
	"POST /api/v1/auth/login",
	"POST /api/v1/auth/logout",
	"POST /api/v1/auth/refresh",
	"POST /api/v1/auth/register",
	"POST /api/v1/auth/register-staff",
	"POST /api/v1/auth/register/send-otp",
	"POST /api/v1/auth/register/verify",
	"POST /api/v1/auth/reset-password",
	"POST /api/v1/bookings",
	"POST /api/v1/bookings/{id}/refund-request",
	"POST /api/v1/combos/add-to-booking",
	"POST /api/v1/loyalty/redeem/{bookingId}",
	"POST /api/v1/payments/initiate",
	"POST /api/v1/payments/mock-success/{bookingId}",
	"POST /api/v1/payments/payos/create",
	"POST /api/v1/payments/payos/webhook",
	"POST /api/v1/payments/sepay/create",
	"POST /api/v1/payments/webhook",
	"POST /api/v1/promotions/apply",
	"POST /api/v1/promotions/save",
	"POST /api/v1/reviews",
	"POST /api/v1/staff/bookings",
	"POST /api/v1/staff/bookings/{id}/combos",
	"POST /api/v1/staff/checkin",
	"POST /api/v1/staff/checkin/upload",
	"POST /api/v1/staff/payments",
	"POST /api/v1/staff/users",
	"PUT /api/v1/admin/actors/{id}",
	"PUT /api/v1/admin/bookings/{id}",
	"PUT /api/v1/admin/cinemas/{id}",
	"PUT /api/v1/admin/combos/{id}",
	"PUT /api/v1/admin/directors/{id}",
	"PUT /api/v1/admin/festivals/{id}",
	"PUT /api/v1/admin/genres/{id}",
	"PUT /api/v1/admin/loyalty/config",
	"PUT /api/v1/admin/movies/{id}",
	"PUT /api/v1/admin/news/{id}",
	"PUT /api/v1/admin/payments/{id}",
	"PUT /api/v1/admin/price-tickets/{id}",
	"PUT /api/v1/admin/promotions/{id}",
	"PUT /api/v1/admin/screen-seats/{id}",
	"PUT /api/v1/admin/screens/{id}",
	"PUT /api/v1/admin/showtimes/{id}",
	"PUT /api/v1/admin/users/{id}",
	"PUT /api/v1/admin/users/{id}/ban",
	"PUT /api/v1/admin/users/{id}/unban",
	"PUT /api/v1/auth/me",
	"PUT /api/v1/bookings/{id}/cancel",
	"PUT /api/v1/bookings/{id}/confirm",
	"PUT /api/v1/bookings/{id}/expire",
	"PUT /api/v1/staff/bookings/{id}",
	"PUT /api/v1/staff/payments/{id}",
}

var goldenActuatorRoutes = []string{
	"GET /api/v1/actuator/health",
	"GET /api/v1/actuator/info",
	"GET /api/v1/actuator/metrics",
}

var forbiddenRoutes = []string{
	"GET /api/v1/admin/festivals/{id}",
	"POST /api/v1/staff/payments/{id}/refund",
	"DELETE /api/v1/staff/payments/{id}",
	"DELETE /api/v1/staff/bookings/{id}",
	"PUT /api/v1/staff/users/{id}",
	"DELETE /api/v1/staff/users/{id}",
	"GET /api/v1/swagger-ui.html",
	"GET /api/v1/v3/api-docs",
	"GET /swagger-ui.html",
	"GET /v3/api-docs",
}

var (
	javaAbstractClassRe = regexp.MustCompile(`\babstract\s+class\b`)
	javaPublicClassRe   = regexp.MustCompile(`\bpublic\s+class\s+\w+(?:\s+extends\s+(\w+))?`)
	javaReqMappingRe    = regexp.MustCompile(`@RequestMapping\s*\(([^)]*)\)`)
	javaReqMappingBare  = regexp.MustCompile(`@RequestMapping\b`)
	javaHTTPMappingRe   = regexp.MustCompile(`@(Get|Post|Put|Patch|Delete)Mapping(?:\s*\(([^)]*)\))?`)
	javaArrayPathRe     = regexp.MustCompile(`(?:^|,)\s*(?:(?:value|path)\s*=\s*)?\{`)
	javaLeadingPathRe   = regexp.MustCompile(`^\s*(?:(?:value|path)\s*=\s*)?"([^"]*)"`)
	javaNamedPathRe     = regexp.MustCompile(`(?:^|,)\s*(?:value|path)\s*=\s*"([^"]*)"`)
	multiSlashRe        = regexp.MustCompile(`/+`)
)

func stripJavaComments(src string) string {
	var b strings.Builder
	b.Grow(len(src))
	const (
		stateNormal = iota
		stateLineComment
		stateBlockComment
		stateString
		stateChar
	)
	state := stateNormal
	n := len(src)
	for i := 0; i < n; i++ {
		c := src[i]
		var next byte
		if i+1 < n {
			next = src[i+1]
		}
		switch state {
		case stateNormal:
			if c == '/' && next == '/' {
				state = stateLineComment
				i++
				continue
			}
			if c == '/' && next == '*' {
				state = stateBlockComment
				i++
				continue
			}
			if c == '"' {
				state = stateString
			} else if c == '\'' {
				state = stateChar
			}
			b.WriteByte(c)
		case stateLineComment:
			if c == '\n' {
				state = stateNormal
				b.WriteByte(c)
			}
		case stateBlockComment:
			if c == '*' && next == '/' {
				state = stateNormal
				i++
				continue
			}
			if c == '\n' {
				b.WriteByte(c)
			}
		case stateString:
			b.WriteByte(c)
			if c == '\\' && i+1 < n {
				i++
				b.WriteByte(src[i])
				continue
			}
			if c == '"' {
				state = stateNormal
			}
		case stateChar:
			b.WriteByte(c)
			if c == '\\' && i+1 < n {
				i++
				b.WriteByte(src[i])
				continue
			}
			if c == '\'' {
				state = stateNormal
			}
		}
	}
	return b.String()
}

func extractJavaMappingPath(args, file string) (string, error) {
	trimmed := strings.TrimSpace(args)
	if trimmed == "" {
		return "", nil
	}
	if javaArrayPathRe.MatchString(trimmed) {
		return "", fmt.Errorf("%s: unsupported array path annotation %q", file, trimmed)
	}
	if m := javaLeadingPathRe.FindStringSubmatch(trimmed); m != nil {
		return m[1], nil
	}
	if m := javaNamedPathRe.FindStringSubmatch(trimmed); m != nil {
		return m[1], nil
	}
	return "", fmt.Errorf("%s: could not extract single path literal from %q", file, trimmed)
}

func normalizeAPIRoute(base, sub string) string {
	full := multiSlashRe.ReplaceAllString(server.APIBasePath+base+sub, "/")
	if len(full) > 1 && strings.HasSuffix(full, "/") {
		full = strings.TrimSuffix(full, "/")
	}
	return full
}

func parseJavaControllerRoutes(controllerDir string) (routes []string, concreteControllers int, abstractFiles []string, err error) {
	info, err := os.Stat(controllerDir)
	if err != nil {
		return nil, 0, nil, fmt.Errorf("stat controller dir %q: %w", controllerDir, err)
	}
	if !info.IsDir() {
		return nil, 0, nil, fmt.Errorf("controller path %q is not a directory", controllerDir)
	}

	var files []string
	err = filepath.WalkDir(controllerDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), ".java") {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		return nil, 0, nil, fmt.Errorf("walk controller dir: %w", err)
	}
	sort.Slice(files, func(i, j int) bool {
		ri, _ := filepath.Rel(controllerDir, files[i])
		rj, _ := filepath.Rel(controllerDir, files[j])
		return filepath.ToSlash(ri) < filepath.ToSlash(rj)
	})

	seen := make(map[string]string)
	for _, fullPath := range files {
		relPath, _ := filepath.Rel(controllerDir, fullPath)
		rel := filepath.ToSlash(relPath)

		raw, readErr := os.ReadFile(fullPath)
		if readErr != nil {
			return nil, 0, nil, fmt.Errorf("read %s: %w", rel, readErr)
		}
		cleaned := stripJavaComments(string(raw))
		if javaAbstractClassRe.MatchString(cleaned) {
			abstractFiles = append(abstractFiles, rel)
			continue
		}

		classLoc := javaPublicClassRe.FindStringSubmatchIndex(cleaned)
		if classLoc == nil {
			return nil, 0, nil, fmt.Errorf("%s: public class declaration not found", rel)
		}
		concreteControllers++
		classHeader := cleaned[:classLoc[0]]
		classBody := cleaned[classLoc[1]:]

		base := ""
		if classLoc[2] >= 0 && classLoc[3] >= 0 {
			superName := cleaned[classLoc[2]:classLoc[3]]
			if superName == "BaseAdminController" {
				base = "/admin"
			}
		}

		if rm := javaReqMappingRe.FindStringSubmatch(classHeader); rm != nil {
			seg, segErr := extractJavaMappingPath(rm[1], rel)
			if segErr != nil {
				return nil, 0, nil, segErr
			}
			base += seg
		} else if javaReqMappingBare.MatchString(classHeader) {
			return nil, 0, nil, fmt.Errorf("%s: unsupported class-level @RequestMapping without literal path", rel)
		}
		if javaReqMappingBare.MatchString(classBody) {
			return nil, 0, nil, fmt.Errorf("%s: unsupported method-level @RequestMapping", rel)
		}

		matches := javaHTTPMappingRe.FindAllStringSubmatch(classBody, -1)
		for _, m := range matches {
			method := strings.ToUpper(m[1])
			sub, subErr := extractJavaMappingPath(m[2], rel)
			if subErr != nil {
				return nil, 0, nil, subErr
			}
			key := method + " " + normalizeAPIRoute(base, sub)
			if prev, dup := seen[key]; dup {
				return nil, 0, nil, fmt.Errorf("duplicate Java route %q in %s and %s", key, prev, rel)
			}
			seen[key] = rel
			routes = append(routes, key)
		}
	}

	sort.Strings(routes)
	sort.Strings(abstractFiles)
	return routes, concreteControllers, abstractFiles, nil
}

func diffRouteSets(a, b []string) (onlyInA, onlyInB []string) {
	setA := make(map[string]struct{}, len(a))
	for _, r := range a {
		setA[r] = struct{}{}
	}
	setB := make(map[string]struct{}, len(b))
	for _, r := range b {
		setB[r] = struct{}{}
	}
	for r := range setA {
		if _, ok := setB[r]; !ok {
			onlyInA = append(onlyInA, r)
		}
	}
	for r := range setB {
		if _, ok := setA[r]; !ok {
			onlyInB = append(onlyInB, r)
		}
	}
	sort.Strings(onlyInA)
	sort.Strings(onlyInB)
	return onlyInA, onlyInB
}

func collectProductionRoutes(t *testing.T) map[string]int {
	t.Helper()

	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	silent := slog.New(slog.NewTextHandler(io.Discard, nil))
	cfg := &config.Config{
		CORSAllowedOrigins: append([]string(nil), config.DefaultCORSAllowedOrigins...),
	}
	jwtSvc, err := security.NewJWTService(config.DevFallbackJWTSecret, 15*time.Minute, time.Hour)
	if err != nil {
		t.Fatalf("NewJWTService: %v", err)
	}
	cacheMgr := cache.NewManager()
	mailSvc := mail.NewService(cfg, silent)
	mailTemplates := mail.NewTemplateRenderer(cfg.MailFromName, cfg.MailSupportEmail)
	passwordEnc := security.NewBCryptEncoder(0)

	_, _, _, seatHub, registrars := buildRegistrars(db, cfg, silent, cacheMgr, mailSvc, mailTemplates, passwordEnc, jwtSvc)
	t.Cleanup(seatHub.Close)

	router := server.NewRouter(server.Dependencies{
		Config:     cfg,
		DB:         db,
		Cache:      cacheMgr,
		Mail:       mailSvc,
		JWT:        jwtSvc,
		UserLoader: staticUserLoader{},
		Logger:     silent,
		StartedAt:  time.Now(),
		Registrars: registrars,
	})

	counts := make(map[string]int)
	if err := chi.Walk(router.(chi.Routes), func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if !strings.HasPrefix(route, server.APIBasePath+"/") {
			t.Errorf("registered route %s %s outside %s/", method, route, server.APIBasePath)
		}
		if strings.Contains(route, "//") {
			t.Errorf("registered route %s %s contains duplicate slash", method, route)
		}
		if len(route) > 1 && strings.HasSuffix(route, "/") {
			t.Errorf("registered route %s %s has trailing slash", method, route)
		}
		counts[method+" "+route]++
		return nil
	}); err != nil {
		t.Fatalf("chi.Walk: %v", err)
	}
	return counts
}

func TestRouteParityAgainstJavaControllers(t *testing.T) {
	chiCounts := collectProductionRoutes(t)
	chiRoutes := make([]string, 0, len(chiCounts))
	for route, count := range chiCounts {
		if count != 1 {
			t.Errorf("route %q registered %d times, want 1", route, count)
		}
		chiRoutes = append(chiRoutes, route)
	}
	sort.Strings(chiRoutes)

	javaDir := filepath.Join("..", "..", "..", "backend-java", "src", "main", "java", "com", "ptit", "movie", "controller")
	javaRoutes := goldenJavaControllerRoutes
	if _, err := os.Stat(javaDir); err != nil {
		t.Logf("local legacy Java archive not present at %q; validating Go routes against golden 184+3+7 baseline", javaDir)
	} else {
		parsedRoutes, concreteCount, abstractFiles, err := parseJavaControllerRoutes(javaDir)
		if err != nil {
			t.Fatalf("parseJavaControllerRoutes: %v", err)
		}

		wantAbstracts := []string{"admin/BaseAdminController.java"}
		if !reflect.DeepEqual(abstractFiles, wantAbstracts) {
			t.Errorf("abstractFiles = %v, want %v", abstractFiles, wantAbstracts)
		}
		if concreteCount != 38 {
			t.Errorf("concreteControllers = %d, want 38", concreteCount)
		}
		if len(parsedRoutes) != 184 {
			t.Errorf("len(javaRoutes) = %d, want 184", len(parsedRoutes))
		}

		onlyJava, onlyGolden := diffRouteSets(parsedRoutes, goldenJavaControllerRoutes)
		if len(onlyJava) > 0 || len(onlyGolden) > 0 {
			t.Fatalf("Java vs golden drift:\n  onlyInJava=%v\n  onlyInGolden=%v", onlyJava, onlyGolden)
		}
		javaRoutes = parsedRoutes
	}

	expectedAll := make([]string, 0, len(javaRoutes)+len(goldenActuatorRoutes)+1)
	expectedAll = append(expectedAll, javaRoutes...)
	expectedAll = append(expectedAll, goldenActuatorRoutes...)
	// Explicit Go-only extension routes beyond the Spring Boot 3.4.5 oracle.
	goldenGoExtensionRoutes := []string{
		"GET /api/v1/banks",
		"GET /api/v1/refunds/{id}/proof-url",
		"GET /api/v1/staff/payments/sepay/check-status/{orderCode}",
		"POST /api/v1/admin/refunds/{id}/proof",
		"POST /api/v1/payments/confirm-free/{bookingId}",
		"POST /api/v1/staff/payments/sepay/create",
		"POST /api/v1/uploads/image",
		"PUT /api/v1/bookings/{id}/refund-request",
		"PUT /api/v1/combos/booking/{bookingId}",
	}
	expectedAll = append(expectedAll, goldenGoExtensionRoutes...)
	sort.Strings(expectedAll)

	if len(chiRoutes) != 196 {
		t.Errorf("len(chiRoutes) = %d, want 196", len(chiRoutes))
	}
	onlyExpected, onlyChi := diffRouteSets(expectedAll, chiRoutes)
	if len(onlyExpected) > 0 || len(onlyChi) > 0 {
		t.Fatalf("Expected (184+3+9) vs chi.Walk mismatch:\n  missingInGo=%v\n  extraInGo=%v", onlyExpected, onlyChi)
	}

	for _, forbidden := range forbiddenRoutes {
		if chiCounts[forbidden] != 0 {
			t.Errorf("forbidden route %q must not be registered (count=%d)", forbidden, chiCounts[forbidden])
		}
	}
}

func TestParseJavaControllerMappings(t *testing.T) {
	t.Run("valid inheritance comments and normalization", func(t *testing.T) {
		dir := t.TempDir()
		write := func(rel, content string) {
			t.Helper()
			full := filepath.Join(dir, filepath.FromSlash(rel))
			if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
				t.Fatalf("mkdir %s: %v", rel, err)
			}
			if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
				t.Fatalf("write %s: %v", rel, err)
			}
		}

		write("admin/BaseAdminController.java", `
@RequestMapping("/admin")
public abstract class BaseAdminController {}
`)
		write("admin/AdminSeatTypeController.java", `
// @GetMapping("/commented-out")
public class AdminSeatTypeController extends BaseAdminController {
    /* @DeleteMapping("/block-commented") */
    private static final String DOC = "http://example.com//keep";
    @GetMapping("/seat-types")
    public void list() {}
}
`)
		write("admin/AdminComboController.java", `
@RequestMapping(value = "/admin/combos", produces = "application/json")
public class AdminComboController {
    @GetMapping
    public void list() {}
    @PostMapping("/")
    public void create() {}
    @PatchMapping(produces = "application/json", value = "/{id}/stock")
    public void stock() {}
}
`)

		routes, count, abstracts, err := parseJavaControllerRoutes(dir)
		if err != nil {
			t.Fatalf("parseJavaControllerRoutes: %v", err)
		}
		if count != 2 {
			t.Errorf("concreteControllers = %d, want 2", count)
		}
		if !reflect.DeepEqual(abstracts, []string{"admin/BaseAdminController.java"}) {
			t.Errorf("abstracts = %v", abstracts)
		}
		want := []string{
			"GET /api/v1/admin/combos",
			"GET /api/v1/admin/seat-types",
			"PATCH /api/v1/admin/combos/{id}/stock",
			"POST /api/v1/admin/combos",
		}
		if !reflect.DeepEqual(routes, want) {
			t.Fatalf("routes = %v, want %v", routes, want)
		}
	})

	for _, tc := range []struct {
		name string
		src  string
	}{
		{
			name: "method level RequestMapping rejected",
			src: `
@RequestMapping("/items")
public class BadController {
    @RequestMapping("/list")
    public void list() {}
}
`,
		},
		{
			name: "array path rejected",
			src: `
@RequestMapping("/items")
public class BadArrayController {
    @GetMapping({"/a", "/b"})
    public void list() {}
}
`,
		},
		{
			name: "named array path rejected",
			src: `
@RequestMapping("/items")
public class BadNamedArrayController {
    @GetMapping(path = {"/a", "/b"})
    public void list() {}
}
`,
		},
		{
			name: "duplicate mapping rejected",
			src: `
@RequestMapping("/items")
public class DupController {
    @GetMapping("/{id}")
    public void one() {}
    @GetMapping("/{id}")
    public void two() {}
}
`,
		},
		{
			name: "unparseable annotation rejected",
			src: `
@RequestMapping("/items")
public class UnparseableController {
    @GetMapping(produces = "application/json")
    public void bad() {}
}
`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "SampleController.java"), []byte(tc.src), 0o644); err != nil {
				t.Fatalf("write: %v", err)
			}
			if _, _, _, err := parseJavaControllerRoutes(dir); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestRouteParityDiffDetectsMissingExtraAndDuplicates(t *testing.T) {
	a := []string{"GET /api/v1/a", "GET /api/v1/b", "POST /api/v1/c"}
	b := []string{"GET /api/v1/b", "POST /api/v1/c", "DELETE /api/v1/d"}

	onlyA, onlyB := diffRouteSets(a, b)
	if !reflect.DeepEqual(onlyA, []string{"GET /api/v1/a"}) {
		t.Errorf("onlyA = %v, want [GET /api/v1/a]", onlyA)
	}
	if !reflect.DeepEqual(onlyB, []string{"DELETE /api/v1/d"}) {
		t.Errorf("onlyB = %v, want [DELETE /api/v1/d]", onlyB)
	}
}
