package database

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"net"
	"strconv"
	"time"

	"cinema-hub-backend-go/internal/config"

	"github.com/go-sql-driver/mysql"
)

// BuildDSN constructs a MySQL driver DSN from cfg, explicitly enforcing
// multiStatements regardless of what an override DB_DSN may contain.
// API pools MUST pass multiStatements=false; only the isolated migration
// runner may pass multiStatements=true.
func BuildDSN(cfg *config.Config, multiStatements bool) (string, error) {
	if cfg == nil {
		return "", fmt.Errorf("database config is nil")
	}

	var mc *mysql.Config
	if cfg.DBDSN != "" {
		parsed, err := mysql.ParseDSN(cfg.DBDSN)
		if err != nil {
			// Do not include raw DSN in error to avoid leaking credentials.
			return "", fmt.Errorf("parse DB_DSN: invalid DSN format")
		}
		mc = parsed
	} else {
		mc = mysql.NewConfig()
		mc.User = cfg.DBUsername
		mc.Passwd = cfg.DBPassword
		mc.Net = "tcp"
		mc.Addr = net.JoinHostPort(cfg.DBHost, strconv.Itoa(cfg.DBPort))
		mc.DBName = cfg.DBName
	}

	if mc.Params == nil {
		mc.Params = make(map[string]string)
	}
	// Strip JDBC-only option if carried over from Java configuration.
	delete(mc.Params, "createDatabaseIfNotExist")
	delete(mc.Params, "charset")
	if err := mc.Apply(mysql.Charset("utf8mb4", mc.Collation)); err != nil {
		return "", fmt.Errorf("apply mysql charset: %w", err)
	}
	mc.ParseTime = true
	mc.Loc = AppLocation()
	mc.Timeout = cfg.DBConnTimeout()
	if multiStatements {
		mc.ReadTimeout = 120 * time.Second
		mc.WriteTimeout = 120 * time.Second
	} else {
		mc.ReadTimeout = 30 * time.Second
		mc.WriteTimeout = 30 * time.Second
	}
	mc.MultiStatements = multiStatements

	return mc.FormatDSN(), nil
}

// AppLocation returns the canonical Asia/Ho_Chi_Minh timezone (falling back to fixed UTC+7
// when OS tzdata is unavailable, such as minimal Windows environments).
func AppLocation() *time.Location {
	if loc, err := time.LoadLocation("Asia/Ho_Chi_Minh"); err == nil {
		return loc
	}
	return time.FixedZone("ICT", 7*3600)
}

// Open initializes the primary pooled *sql.DB with multiStatements=false.
func Open(ctx context.Context, cfg *config.Config) (*sql.DB, error) {
	dsn, err := BuildDSN(cfg, false)
	if err != nil {
		return nil, err
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("open mysql pool: %w", err)
	}

	db.SetMaxOpenConns(cfg.DBMaxOpenConns)
	db.SetMaxIdleConns(cfg.DBMaxIdleConns)
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, cfg.DBConnTimeout())
	defer cancel()

	if err := db.PingContext(pingCtx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping mysql (%s:%d/%s): %w", cfg.DBHost, cfg.DBPort, cfg.DBName, err)
	}

	return db, nil
}

// BitBool scans MySQL BIT(1) columns ([]byte{0}/[]byte{1}), booleans, and ints cleanly.
type BitBool bool

// Scan implements sql.Scanner.
func (b *BitBool) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		*b = false
		return nil
	case bool:
		*b = BitBool(v)
		return nil
	case []byte:
		if len(v) == 0 {
			*b = false
			return nil
		}
		if len(v) == 1 && (v[0] == 0 || v[0] == 1) {
			*b = BitBool(v[0] == 1)
			return nil
		}
		parsed, err := strconv.ParseBool(string(v))
		if err != nil {
			// Treat any non-zero bit pattern byte slice as true for BIT(1) compatibility.
			var nonZero bool
			for _, by := range v {
				if by != 0 {
					nonZero = true
					break
				}
			}
			*b = BitBool(nonZero)
			return nil
		}
		*b = BitBool(parsed)
		return nil
	case int64:
		*b = BitBool(v != 0)
		return nil
	case uint64:
		*b = BitBool(v != 0)
		return nil
	case string:
		if v == "" || v == "0" || v == "\x00" {
			*b = false
			return nil
		}
		if v == "1" || v == "\x01" {
			*b = true
			return nil
		}
		parsed, err := strconv.ParseBool(v)
		if err != nil {
			return fmt.Errorf("cannot scan %q into BitBool: %w", v, err)
		}
		*b = BitBool(parsed)
		return nil
	default:
		return fmt.Errorf("cannot scan %T into BitBool", src)
	}
}

// Value implements driver.Valuer writing BIT(1)-compatible single byte values.
func (b BitBool) Value() (driver.Value, error) {
	if b {
		return []byte{1}, nil
	}
	return []byte{0}, nil
}

// Bool returns the underlying Go bool.
func (b BitBool) Bool() bool {
	return bool(b)
}
