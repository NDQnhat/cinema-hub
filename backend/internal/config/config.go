package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	// DevFallbackJWTSecret mirrors application.properties line 42 for local dev/test ONLY.
	DevFallbackJWTSecret = "movie_booking_dev_secret_change_me_please_32_chars"
	MinJWTSecretBytes    = 32
)

// DefaultCORSAllowedOrigins matches SecurityConfig.java:58-67 verbatim.
var DefaultCORSAllowedOrigins = []string{
	"http://localhost:5173",
	"http://127.0.0.1:5173",
	"http://localhost:5174",
	"http://127.0.0.1:5174",
	"http://localhost:5175",
	"http://127.0.0.1:5175",
	"http://localhost:5176",
	"http://127.0.0.1:5176",
}

// Config holds all environment-backed configuration matching backend/.env.example,
// application.properties, and Go runtime controls.
type Config struct {
	// Runtime & Server
	AppEnv             string
	ServerPort         int
	CORSAllowedOrigins []string
	TrustProxyHeaders  bool
	TrustProxyHops     int
	SchedulerEnabled   bool
	MigrationsDir      string
	MigrationsEnabled  bool
	FlywayEnabled      bool

	// Database (MySQL 8)
	DBHost          string
	DBPort          int
	DBName          string
	DBUsername      string
	DBPassword      string
	DBDSN           string
	DBMaxOpenConns  int
	DBMaxIdleConns  int
	DBConnTimeoutMS int

	// Legacy Hibernate / Seeding compatibility keys
	DDLAuto           string
	SQLInitMode       string
	DataSeederEnabled bool

	// Security & JWT
	JWTSecret              string
	JWTExpirationMS        int64
	JWTRefreshExpirationMS int64
	CookieSecure           bool
	AuthRequireEmailOTP    bool
	GoogleClientID         string

	// Branded Email (STARTTLS SMTP)
	MailHost         string
	MailPort         int
	MailUserName     string
	MailAppPassword  string
	MailFromAddress  string
	MailFromName     string
	MailSupportEmail string

	// PayOS
	PayOSAPIURL        string
	PayOSClientID      string
	PayOSAPIKey        string
	PayOSChecksumKey   string
	PayOSReturnURL     string
	PayOSCancelURL     string
	PayOSExpireMinutes int

	// SePay & Payments
	SepayAPIURL          string
	SepayAPIKey          string
	SepayBankCode        string
	SepayAccountNo       string
	SepayAccountName     string
	PaymentWebhookSecret string
	PaymentMockEnabled   bool

	// Ticket QR
	TicketQRCheckinURL string

	// Cloudinary image uploads (optional)
	CloudinaryCloudName    string
	CloudinaryAPIKey       string
	CloudinaryAPISecret    string
	CloudinaryUploadFolder string
	CloudinaryUploadPreset string
}

// Load reads optional dotenv file envFile (default ".env" when empty), then
// populates Config from OS environment variables without overriding already-set
// OS variables. Secrets are never logged.
func Load(envFile string) (*Config, error) {
	path := envFile
	if path == "" {
		path = ".env"
	}
	if err := loadDotEnv(path); err != nil {
		return nil, fmt.Errorf("load dotenv %q: %w", path, err)
	}
	return LoadFromEnv()
}

// LoadFromEnv constructs Config purely from current OS environment variables.
func LoadFromEnv() (*Config, error) {
	var errs []error

	appEnv := strings.ToLower(strings.TrimSpace(getEnv("APP_ENV", "development")))
	serverPort := getEnvInt("SERVER_PORT", 8080, &errs)
	dbPort := getEnvInt("DB_PORT", 3306, &errs)
	dbMaxOpen := getEnvInt("DB_MAX_OPEN_CONNS", 10, &errs)
	dbMaxIdle := getEnvInt("DB_MAX_IDLE_CONNS", 5, &errs)
	dbConnTimeoutMS := getEnvInt("DB_CONN_TIMEOUT_MS", 30000, &errs)
	mailPort := getEnvInt("MAIL_PORT", 587, &errs)
	payosExpireMinutes := getEnvInt("PAYOS_EXPIRE_MINUTES", 10, &errs)

	jwtExpMS := getEnvInt64("JWT_EXPIRATION_MS", 900000, &errs)
	jwtRefreshExpMS := getEnvInt64("JWT_REFRESH_EXPIRATION_MS", 604800000, &errs)

	flywayEnabled := getEnvBool("FLYWAY_ENABLED", true, &errs)
	migrationsEnabled := flywayEnabled
	if raw, ok := os.LookupEnv("MIGRATIONS_ENABLED"); ok && strings.TrimSpace(raw) != "" {
		migrationsEnabled = parseBool("MIGRATIONS_ENABLED", raw, true, &errs)
	}

	trustProxy := getEnvBool("TRUST_PROXY_HEADERS", false, &errs)
	trustProxyHops := getEnvInt("TRUST_PROXY_HOPS", 1, &errs)
	schedulerEnabled := getEnvBool("SCHEDULER_ENABLED", true, &errs)
	dataSeederEnabled := getEnvBool("DATA_SEEDER_ENABLED", false, &errs)
	cookieSecure := getEnvBool("COOKIE_SECURE", false, &errs)
	authRequireOTP := getEnvBool("AUTH_REQUIRE_EMAIL_OTP", true, &errs)
	paymentMockEnabled := getEnvBool("PAYMENT_MOCK_ENABLED", false, &errs)

	corsOrigins := append([]string(nil), DefaultCORSAllowedOrigins...)
	if raw, ok := os.LookupEnv("CORS_ALLOWED_ORIGINS"); ok {
		parsed := splitCSV(raw)
		if len(parsed) > 0 {
			corsOrigins = parsed
		}
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" && isDevLikeEnv(appEnv) {
		jwtSecret = DevFallbackJWTSecret
	}

	cfg := &Config{
		AppEnv:             appEnv,
		ServerPort:         serverPort,
		CORSAllowedOrigins: corsOrigins,
		TrustProxyHeaders:  trustProxy,
		TrustProxyHops:     trustProxyHops,
		SchedulerEnabled:   schedulerEnabled,
		MigrationsDir:      getEnv("MIGRATIONS_DIR", "migrations"),
		MigrationsEnabled:  migrationsEnabled,
		FlywayEnabled:      flywayEnabled,

		DBHost:          getEnv("DB_HOST", "localhost"),
		DBPort:          dbPort,
		DBName:          getEnv("DB_NAME", "cinebooking_db"),
		DBUsername:      getEnv("DB_USERNAME", "root"),
		DBPassword:      os.Getenv("DB_PASSWORD"),
		DBDSN:           os.Getenv("DB_DSN"),
		DBMaxOpenConns:  dbMaxOpen,
		DBMaxIdleConns:  dbMaxIdle,
		DBConnTimeoutMS: dbConnTimeoutMS,

		DDLAuto:           getEnv("DDL_AUTO", "update"),
		SQLInitMode:       getEnv("SQL_INIT_MODE", "never"),
		DataSeederEnabled: dataSeederEnabled,

		JWTSecret:              jwtSecret,
		JWTExpirationMS:        jwtExpMS,
		JWTRefreshExpirationMS: jwtRefreshExpMS,
		CookieSecure:           cookieSecure,
		AuthRequireEmailOTP:    authRequireOTP,
		GoogleClientID:         os.Getenv("GOOGLE_CLIENT_ID"),

		MailHost:         getEnv("MAIL_HOST", "smtp.gmail.com"),
		MailPort:         mailPort,
		MailUserName:     os.Getenv("MAIL_USER_NAME"),
		MailAppPassword:  os.Getenv("MAIL_APP_PASSWORD"),
		MailFromAddress:  os.Getenv("MAIL_FROM_ADDRESS"),
		MailFromName:     getEnv("MAIL_FROM_NAME", "Cinema Hub"),
		MailSupportEmail: getEnv("MAIL_SUPPORT_EMAIL", "support@cinemahub.vn"),

		PayOSAPIURL:        getEnv("PAYOS_API_URL", "https://api-merchant.payos.vn"),
		PayOSClientID:      os.Getenv("PAYOS_CLIENT_ID"),
		PayOSAPIKey:        os.Getenv("PAYOS_API_KEY"),
		PayOSChecksumKey:   os.Getenv("PAYOS_CHECKSUM_KEY"),
		PayOSReturnURL:     getEnv("PAYOS_RETURN_URL", "http://localhost:5173/payment/result"),
		PayOSCancelURL:     getEnv("PAYOS_CANCEL_URL", "http://localhost:5173/payment/result"),
		PayOSExpireMinutes: payosExpireMinutes,

		SepayAPIURL:          getEnv("SEPAY_API_URL", "https://my.sepay.vn/userapi/transactions/list"),
		SepayAPIKey:          os.Getenv("SEPAY_API_KEY"),
		SepayBankCode:        getEnv("SEPAY_BANK_CODE", "970422"),
		SepayAccountNo:       os.Getenv("SEPAY_ACCOUNT_NO"),
		SepayAccountName:     os.Getenv("SEPAY_ACCOUNT_NAME"),
		PaymentWebhookSecret: os.Getenv("PAYMENT_WEBHOOK_SECRET"),
		PaymentMockEnabled:   paymentMockEnabled,

		TicketQRCheckinURL: getEnv("TICKET_QR_CHECKIN_URL", "http://localhost:8080/api/v1/staff/checkin"),

		CloudinaryCloudName:    strings.TrimSpace(os.Getenv("CLOUDINARY_CLOUD_NAME")),
		CloudinaryAPIKey:       strings.TrimSpace(os.Getenv("CLOUDINARY_API_KEY")),
		CloudinaryAPISecret:    strings.TrimSpace(os.Getenv("CLOUDINARY_API_SECRET")),
		CloudinaryUploadFolder: getEnv("CLOUDINARY_UPLOAD_FOLDER", "cinema-hub"),
		CloudinaryUploadPreset: strings.TrimSpace(os.Getenv("CLOUDINARY_UPLOAD_PRESET")),
	}

	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return cfg, nil
}

// Validate checks bounds and fail-closed security invariants.
func (c *Config) Validate() error {
	if c == nil {
		return errors.New("config is nil")
	}
	var errs []error
	if c.ServerPort < 1 || c.ServerPort > 65535 {
		errs = append(errs, fmt.Errorf("SERVER_PORT must be between 1 and 65535, got %d", c.ServerPort))
	}
	if c.DBPort < 1 || c.DBPort > 65535 {
		errs = append(errs, fmt.Errorf("DB_PORT must be between 1 and 65535, got %d", c.DBPort))
	}
	if c.MailPort < 1 || c.MailPort > 65535 {
		errs = append(errs, fmt.Errorf("MAIL_PORT must be between 1 and 65535, got %d", c.MailPort))
	}
	if c.DBMaxOpenConns < 1 {
		errs = append(errs, fmt.Errorf("DB_MAX_OPEN_CONNS must be >= 1, got %d", c.DBMaxOpenConns))
	}
	if c.DBMaxIdleConns < 0 || c.DBMaxIdleConns > c.DBMaxOpenConns {
		errs = append(errs, fmt.Errorf("DB_MAX_IDLE_CONNS must be between 0 and DB_MAX_OPEN_CONNS (%d), got %d", c.DBMaxOpenConns, c.DBMaxIdleConns))
	}
	if c.DBConnTimeoutMS <= 0 {
		errs = append(errs, fmt.Errorf("DB_CONN_TIMEOUT_MS must be > 0, got %d", c.DBConnTimeoutMS))
	}
	if c.JWTExpirationMS <= 0 {
		errs = append(errs, fmt.Errorf("JWT_EXPIRATION_MS must be > 0, got %d", c.JWTExpirationMS))
	}
	if c.JWTRefreshExpirationMS <= 0 {
		errs = append(errs, fmt.Errorf("JWT_REFRESH_EXPIRATION_MS must be > 0, got %d", c.JWTRefreshExpirationMS))
	}
	if strings.TrimSpace(c.JWTSecret) == "" || len([]byte(c.JWTSecret)) < MinJWTSecretBytes {
		errs = append(errs, fmt.Errorf("JWT_SECRET must be non-blank and at least %d bytes", MinJWTSecretBytes))
	}
	if c.PayOSExpireMinutes <= 0 {
		errs = append(errs, fmt.Errorf("PAYOS_EXPIRE_MINUTES must be > 0, got %d", c.PayOSExpireMinutes))
	}
	if c.TrustProxyHops < 0 {
		errs = append(errs, fmt.Errorf("TRUST_PROXY_HOPS must be >= 0, got %d", c.TrustProxyHops))
	}
	if c.IsProduction() {
		if c.JWTSecret == DevFallbackJWTSecret {
			errs = append(errs, errors.New("JWT_SECRET must not use the dev fallback secret in production"))
		}
		if !c.CookieSecure {
			errs = append(errs, errors.New("COOKIE_SECURE must be true in production"))
		}
		if c.PaymentMockEnabled {
			errs = append(errs, errors.New("PAYMENT_MOCK_ENABLED must be false in production"))
		}
	}
	return errors.Join(errs...)
}

// IsProduction returns true when APP_ENV indicates production.
func (c *Config) IsProduction() bool {
	return c != nil && (c.AppEnv == "production" || c.AppEnv == "prod")
}

// CloudinaryConfigured reports whether signed or unsigned-preset Cloudinary uploads are configured.
func (c *Config) CloudinaryConfigured() bool {
	if c == nil || strings.TrimSpace(c.CloudinaryCloudName) == "" {
		return false
	}
	hasSigned := strings.TrimSpace(c.CloudinaryAPIKey) != "" && strings.TrimSpace(c.CloudinaryAPISecret) != ""
	hasUnsigned := strings.TrimSpace(c.CloudinaryUploadPreset) != ""
	return hasSigned || hasUnsigned
}

// DBConnTimeout returns DBConnTimeoutMS as a time.Duration.
func (c *Config) DBConnTimeout() time.Duration {
	return time.Duration(c.DBConnTimeoutMS) * time.Millisecond
}

// JWTExpiration returns JWTExpirationMS as a time.Duration.
func (c *Config) JWTExpiration() time.Duration {
	return time.Duration(c.JWTExpirationMS) * time.Millisecond
}

// JWTRefreshExpiration returns JWTRefreshExpirationMS as a time.Duration.
func (c *Config) JWTRefreshExpiration() time.Duration {
	return time.Duration(c.JWTRefreshExpirationMS) * time.Millisecond
}

// ResolveMailFrom matches EmailService.java:90-92.
func (c *Config) ResolveMailFrom() string {
	if strings.TrimSpace(c.MailFromAddress) != "" {
		return strings.TrimSpace(c.MailFromAddress)
	}
	return strings.TrimSpace(c.MailUserName)
}

func isDevLikeEnv(env string) bool {
	switch env {
	case "", "development", "dev", "test", "local":
		return true
	default:
		return false
	}
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		if val == "" {
			return fallback
		}
		return val
	}
	return fallback
}

func getEnvInt(key string, fallback int, errs *[]error) int {
	raw, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(raw) == "" {
		return fallback
	}
	v, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		*errs = append(*errs, fmt.Errorf("invalid integer for %s: %w", key, err))
		return fallback
	}
	return v
}

func getEnvInt64(key string, fallback int64, errs *[]error) int64 {
	raw, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(raw) == "" {
		return fallback
	}
	v, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil {
		*errs = append(*errs, fmt.Errorf("invalid integer for %s: %w", key, err))
		return fallback
	}
	return v
}

func getEnvBool(key string, fallback bool, errs *[]error) bool {
	raw, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(raw) == "" {
		return fallback
	}
	return parseBool(key, raw, fallback, errs)
}

func parseBool(key, raw string, fallback bool, errs *[]error) bool {
	v, err := strconv.ParseBool(strings.TrimSpace(raw))
	if err != nil {
		*errs = append(*errs, fmt.Errorf("invalid boolean for %s: %w", key, err))
		return fallback
	}
	return v
}

func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func loadDotEnv(path string) error {
	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if lineNo == 1 {
			line = strings.TrimPrefix(line, "\uFEFF")
		}
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "export ") {
			line = strings.TrimSpace(strings.TrimPrefix(line, "export "))
		}
		idx := strings.IndexByte(line, '=')
		if idx <= 0 {
			return fmt.Errorf("line %d: expected KEY=VALUE", lineNo)
		}
		key := strings.TrimSpace(line[:idx])
		if key == "" {
			return fmt.Errorf("line %d: empty key", lineNo)
		}
		rawVal := strings.TrimSpace(line[idx+1:])
		val, err := parseDotEnvValue(rawVal)
		if err != nil {
			return fmt.Errorf("line %d (%s): %w", lineNo, key, err)
		}
		// Never override already-set OS environment variables.
		if _, exists := os.LookupEnv(key); !exists {
			if err := os.Setenv(key, val); err != nil {
				return fmt.Errorf("line %d (%s): setenv failed: %w", lineNo, key, err)
			}
		}
	}
	return scanner.Err()
}

func parseDotEnvValue(raw string) (string, error) {
	if raw == "" {
		return "", nil
	}
	if strings.HasPrefix(raw, `"`) {
		var b strings.Builder
		escaped := false
		for i := 1; i < len(raw); i++ {
			ch := raw[i]
			if escaped {
				switch ch {
				case 'n':
					b.WriteByte('\n')
				case 'r':
					b.WriteByte('\r')
				case 't':
					b.WriteByte('\t')
				case '\\', '"':
					b.WriteByte(ch)
				default:
					b.WriteByte('\\')
					b.WriteByte(ch)
				}
				escaped = false
				continue
			}
			if ch == '\\' {
				escaped = true
				continue
			}
			if ch == '"' {
				rest := strings.TrimSpace(raw[i+1:])
				if rest != "" && !strings.HasPrefix(rest, "#") {
					return "", errors.New("unexpected trailing characters after closing quote")
				}
				return b.String(), nil
			}
			b.WriteByte(ch)
		}
		return "", errors.New("unterminated double-quoted value")
	}
	if strings.HasPrefix(raw, `'`) {
		end := strings.IndexByte(raw[1:], '\'')
		if end < 0 {
			return "", errors.New("unterminated single-quoted value")
		}
		val := raw[1 : 1+end]
		rest := strings.TrimSpace(raw[2+end:])
		if rest != "" && !strings.HasPrefix(rest, "#") {
			return "", errors.New("unexpected trailing characters after closing quote")
		}
		return val, nil
	}
	// Strip unquoted inline comment preceded by whitespace.
	for i := 1; i < len(raw); i++ {
		if raw[i] == '#' && (raw[i-1] == ' ' || raw[i-1] == '\t') {
			return strings.TrimSpace(raw[:i]), nil
		}
	}
	return raw, nil
}
