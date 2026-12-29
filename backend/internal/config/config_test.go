package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func clearRelevantEnv(t *testing.T) {
	t.Helper()
	keys := []string{
		"APP_ENV", "SERVER_PORT", "CORS_ALLOWED_ORIGINS", "TRUST_PROXY_HEADERS",
		"SCHEDULER_ENABLED", "MIGRATIONS_DIR", "MIGRATIONS_ENABLED", "FLYWAY_ENABLED",
		"DB_HOST", "DB_PORT", "DB_NAME", "DB_USERNAME", "DB_PASSWORD", "DB_DSN",
		"DB_MAX_OPEN_CONNS", "DB_MAX_IDLE_CONNS", "DB_CONN_TIMEOUT_MS",
		"DDL_AUTO", "SQL_INIT_MODE", "DATA_SEEDER_ENABLED",
		"JWT_SECRET", "JWT_EXPIRATION_MS", "JWT_REFRESH_EXPIRATION_MS",
		"COOKIE_SECURE", "AUTH_REQUIRE_EMAIL_OTP", "GOOGLE_CLIENT_ID",
		"MAIL_HOST", "MAIL_PORT", "MAIL_USER_NAME", "MAIL_APP_PASSWORD",
		"MAIL_FROM_ADDRESS", "MAIL_FROM_NAME", "MAIL_SUPPORT_EMAIL",
		"PAYOS_API_URL", "PAYOS_CLIENT_ID", "PAYOS_API_KEY", "PAYOS_CHECKSUM_KEY",
		"PAYOS_RETURN_URL", "PAYOS_CANCEL_URL", "PAYOS_EXPIRE_MINUTES",
		"SEPAY_API_URL", "SEPAY_API_KEY", "SEPAY_BANK_CODE", "SEPAY_ACCOUNT_NO",
		"SEPAY_ACCOUNT_NAME", "PAYMENT_WEBHOOK_SECRET", "PAYMENT_MOCK_ENABLED",
		"TICKET_QR_CHECKIN_URL",
	}
	for _, k := range keys {
		prev, existed := os.LookupEnv(k)
		_ = os.Unsetenv(k)
		t.Cleanup(func() {
			if existed {
				_ = os.Setenv(k, prev)
			} else {
				_ = os.Unsetenv(k)
			}
		})
	}
}

func TestLoadDefaults(t *testing.T) {
	clearRelevantEnv(t)

	cfg, err := Load(filepath.Join(t.TempDir(), "nonexistent.env"))
	if err != nil {
		t.Fatalf("Load returned unexpected error: %v", err)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate failed on defaults: %v", err)
	}

	if cfg.ServerPort != 8080 {
		t.Errorf("ServerPort = %d, want 8080", cfg.ServerPort)
	}
	if cfg.DBHost != "localhost" || cfg.DBPort != 3306 || cfg.DBName != "cinebooking_db" || cfg.DBUsername != "root" {
		t.Errorf("unexpected DB defaults: %+v", cfg)
	}
	if cfg.DBMaxOpenConns != 10 || cfg.DBMaxIdleConns != 5 || cfg.DBConnTimeoutMS != 30000 {
		t.Errorf("unexpected pool defaults: open=%d idle=%d timeout=%d", cfg.DBMaxOpenConns, cfg.DBMaxIdleConns, cfg.DBConnTimeoutMS)
	}
	if !cfg.AuthRequireEmailOTP {
		t.Error("AUTH_REQUIRE_EMAIL_OTP must default to true (matching application.properties:45)")
	}
	if cfg.PayOSExpireMinutes != 10 {
		t.Errorf("PAYOS_EXPIRE_MINUTES = %d, want 10 (matching application.properties:61)", cfg.PayOSExpireMinutes)
	}
	if cfg.MailFromAddress != "" {
		t.Errorf("MAIL_FROM_ADDRESS = %q, want empty string fallback to MAIL_USER_NAME", cfg.MailFromAddress)
	}
	if cfg.MailHost != "smtp.gmail.com" || cfg.MailPort != 587 || cfg.MailFromName != "Cinema Hub" {
		t.Errorf("unexpected mail defaults: host=%s port=%d name=%s", cfg.MailHost, cfg.MailPort, cfg.MailFromName)
	}
	if cfg.TrustProxyHeaders {
		t.Error("TRUST_PROXY_HEADERS must default to false")
	}
	if !cfg.MigrationsEnabled || !cfg.FlywayEnabled || !cfg.SchedulerEnabled {
		t.Error("MigrationsEnabled, FlywayEnabled, and SchedulerEnabled must default to true")
	}
	if len(cfg.CORSAllowedOrigins) != 8 {
		t.Errorf("len(CORSAllowedOrigins) = %d, want 8", len(cfg.CORSAllowedOrigins))
	}
	if cfg.JWTSecret != DevFallbackJWTSecret {
		t.Errorf("expected dev fallback JWT secret in development env")
	}
}

func TestLoadDotEnvAndOSPrecedence(t *testing.T) {
	clearRelevantEnv(t)

	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")
	content := strings.Join([]string{
		"# comment line",
		"",
		"export SERVER_PORT=8081 # inline comment",
		`MAIL_FROM_NAME="Cinema # Hub"`,
		`MAIL_USER_NAME='sender@example.com'`,
		`MAIL_APP_PASSWORD="app-password"`,
		"FLYWAY_ENABLED=false",
		"JWT_SECRET=super_long_secret_value_for_testing_1234567890",
		"AUTH_REQUIRE_EMAIL_OTP=false",
		"CORS_ALLOWED_ORIGINS=http://a.local, http://b.local",
	}, "\n")
	if err := os.WriteFile(envPath, []byte(content), 0o600); err != nil {
		t.Fatalf("write temp .env: %v", err)
	}

	// OS env MUST take precedence over dotenv file.
	t.Setenv("SERVER_PORT", "9090")

	cfg, err := Load(envPath)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg.ServerPort != 9090 {
		t.Errorf("ServerPort = %d, want 9090 from OS env", cfg.ServerPort)
	}
	if cfg.MailFromName != "Cinema # Hub" {
		t.Errorf("MailFromName = %q, want quoted hash preserved", cfg.MailFromName)
	}
	if cfg.ResolveMailFrom() != "sender@example.com" {
		t.Errorf("ResolveMailFrom() = %q, want sender@example.com", cfg.ResolveMailFrom())
	}
	if cfg.FlywayEnabled || cfg.MigrationsEnabled {
		t.Error("expected MigrationsEnabled to inherit FLYWAY_ENABLED=false")
	}
	if cfg.AuthRequireEmailOTP {
		t.Error("expected AUTH_REQUIRE_EMAIL_OTP=false")
	}
	if len(cfg.CORSAllowedOrigins) != 2 || cfg.CORSAllowedOrigins[0] != "http://a.local" || cfg.CORSAllowedOrigins[1] != "http://b.local" {
		t.Errorf("unexpected CORSAllowedOrigins: %v", cfg.CORSAllowedOrigins)
	}
}

func TestValidateRejectsShortSecretInProduction(t *testing.T) {
	clearRelevantEnv(t)
	t.Setenv("APP_ENV", "production")

	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("LoadFromEnv error: %v", err)
	}
	if !cfg.IsProduction() {
		t.Fatal("expected IsProduction() == true")
	}
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected Validate() to fail in production when JWT_SECRET is empty")
	}

	t.Setenv("JWT_SECRET", "too-short")
	cfg, err = LoadFromEnv()
	if err != nil {
		t.Fatalf("LoadFromEnv error: %v", err)
	}
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected Validate() to fail when JWT_SECRET < 32 bytes")
	}

	// Short explicit secret in dev must also fail Validate (never silently replaced).
	t.Setenv("APP_ENV", "development")
	cfg, err = LoadFromEnv()
	if err != nil {
		t.Fatalf("LoadFromEnv error: %v", err)
	}
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected Validate() to fail in dev when JWT_SECRET is explicitly short")
	}

	// M-3: whitespace-only secret >= 32 bytes must fail Validate().
	t.Setenv("JWT_SECRET", strings.Repeat(" ", 40))
	cfg, err = LoadFromEnv()
	if err != nil {
		t.Fatalf("LoadFromEnv error: %v", err)
	}
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected Validate() to fail when JWT_SECRET is whitespace-only")
	}
}

func TestValidateProductionSafetyInvariants(t *testing.T) {
	clearRelevantEnv(t)
	t.Setenv("APP_ENV", " production ")
	t.Setenv("JWT_SECRET", "prod_super_secret_value_longer_than_32_bytes_ok!")
	t.Setenv("COOKIE_SECURE", "false")
	t.Setenv("PAYMENT_MOCK_ENABLED", "true")

	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("LoadFromEnv error: %v", err)
	}
	if !cfg.IsProduction() {
		t.Fatal("expected trimmed APP_ENV ' production ' to be treated as production")
	}
	err = cfg.Validate()
	if err == nil {
		t.Fatal("expected production safety validation failure")
	}
	if !strings.Contains(err.Error(), "COOKIE_SECURE") || !strings.Contains(err.Error(), "PAYMENT_MOCK_ENABLED") {
		t.Fatalf("unexpected error: %v", err)
	}

	t.Setenv("COOKIE_SECURE", "true")
	t.Setenv("PAYMENT_MOCK_ENABLED", "false")
	t.Setenv("JWT_SECRET", DevFallbackJWTSecret)
	cfg, err = LoadFromEnv()
	if err != nil {
		t.Fatalf("LoadFromEnv error: %v", err)
	}
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "dev fallback") {
		t.Fatalf("expected dev fallback rejection in production, got %v", err)
	}

	t.Setenv("JWT_SECRET", "prod_super_secret_value_longer_than_32_bytes_ok!")
	cfg, err = LoadFromEnv()
	if err != nil {
		t.Fatalf("LoadFromEnv error: %v", err)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected valid production config to pass, got %v", err)
	}
}

func TestValidateRejectsInvalidBounds(t *testing.T) {
	clearRelevantEnv(t)
	t.Setenv("SERVER_PORT", "70000")
	t.Setenv("DB_MAX_OPEN_CONNS", "2")
	t.Setenv("DB_MAX_IDLE_CONNS", "5")
	t.Setenv("JWT_EXPIRATION_MS", "0")
	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("LoadFromEnv error: %v", err)
	}
	err = cfg.Validate()
	if err == nil {
		t.Fatal("expected Validate error")
	}
	msg := err.Error()
	for _, want := range []string{"SERVER_PORT", "DB_MAX_IDLE_CONNS", "JWT_EXPIRATION_MS"} {
		if !strings.Contains(msg, want) {
			t.Errorf("Validate error %q missing %q", msg, want)
		}
	}
}
