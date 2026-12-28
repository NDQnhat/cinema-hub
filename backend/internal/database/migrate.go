package database

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"cinema-hub-backend-go/internal/config"
)

const createGoMigrationsTableSQL = `
CREATE TABLE IF NOT EXISTS ` + "`go_schema_migrations`" + ` (
  ` + "`version`" + ` varchar(32) NOT NULL,
  ` + "`filename`" + ` varchar(255) NOT NULL,
  ` + "`checksum_sha256`" + ` char(64) NOT NULL,
  ` + "`applied_at`" + ` timestamp(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (` + "`version`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;`

const selectAppliedMigrationsSQL = `SELECT version, checksum_sha256 FROM go_schema_migrations ORDER BY CAST(version AS UNSIGNED) ASC`

const insertAppliedMigrationSQL = `INSERT INTO go_schema_migrations (version, filename, checksum_sha256) VALUES (?, ?, ?)`

var migrationFilenameRe = regexp.MustCompile(`^V(\d+)__(.+)\.sql$`)

// Migration represents a single versioned SQL migration file.
type Migration struct {
	VersionNum int
	Version    string
	Filename   string
	Checksum   string
	SQL        string
}

// MigrationResult summarizes applied and skipped migrations.
type MigrationResult struct {
	Applied []string
	Skipped []string
}

type migrationRunnerConn interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// LoadMigrations reads, validates, checksums, and numerically sorts V<N>__<desc>.sql files from dir.
func LoadMigrations(dir string) ([]Migration, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read migrations dir %q: %w", dir, err)
	}

	seenVersions := make(map[int]string)
	migrations := make([]Migration, 0, len(entries))

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(strings.ToLower(name), ".sql") {
			continue
		}
		matches := migrationFilenameRe.FindStringSubmatch(name)
		if matches == nil {
			return nil, fmt.Errorf("invalid migration filename %q: expected V<number>__<description>.sql", name)
		}
		verNum, err := strconv.Atoi(matches[1])
		if err != nil {
			return nil, fmt.Errorf("invalid migration version in %q: %w", name, err)
		}
		if prev, dup := seenVersions[verNum]; dup {
			return nil, fmt.Errorf("duplicate migration version %d: %q and %q", verNum, prev, name)
		}
		seenVersions[verNum] = name

		fullPath := filepath.Join(dir, name)
		rawBytes, err := os.ReadFile(fullPath)
		if err != nil {
			return nil, fmt.Errorf("read migration file %q: %w", name, err)
		}
		sum := sha256.Sum256(rawBytes)
		migrations = append(migrations, Migration{
			VersionNum: verNum,
			Version:    matches[1],
			Filename:   name,
			Checksum:   hex.EncodeToString(sum[:]),
			SQL:        string(rawBytes),
		})
	}

	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].VersionNum < migrations[j].VersionNum
	})
	return migrations, nil
}

// RunMigrations opens a dedicated single-connection pool with multiStatements=true
// (isolated from the main API pool which keeps multiStatements=false) and runs all
// pending migrations on one pinned *sql.Conn so session variables and PREPARE/EXECUTE
// blocks inside V0, V2, and V4 execute safely.
func RunMigrations(ctx context.Context, cfg *config.Config, dir string) (*MigrationResult, error) {
	migrations, err := LoadMigrations(dir)
	if err != nil {
		return nil, err
	}

	dsn, err := BuildDSN(cfg, true)
	if err != nil {
		return nil, err
	}

	migDB, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("open migration db handle: %w", err)
	}
	defer migDB.Close()

	migDB.SetMaxOpenConns(1)
	migDB.SetMaxIdleConns(1)

	conn, err := migDB.Conn(ctx)
	if err != nil {
		return nil, fmt.Errorf("acquire dedicated migration conn: %w", err)
	}
	defer conn.Close()

	var acquired sql.NullInt64
	if err := conn.QueryRowContext(ctx, `SELECT GET_LOCK('cinema_hub_migrations', 30)`).Scan(&acquired); err != nil {
		return nil, fmt.Errorf("acquire migration advisory lock: %w", err)
	}
	if !acquired.Valid || acquired.Int64 != 1 {
		return nil, fmt.Errorf("could not acquire migration advisory lock within 30s")
	}
	defer func() {
		releaseCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_, _ = conn.ExecContext(releaseCtx, `SELECT RELEASE_LOCK('cinema_hub_migrations')`)
	}()

	return RunMigrationsOnConn(ctx, conn, migrations)
}

// RunMigrationsOnConn applies pending migrations on an already-pinned connection
// and records applied versions in go_schema_migrations (separate from Flyway).
func RunMigrationsOnConn(ctx context.Context, conn migrationRunnerConn, migrations []Migration) (*MigrationResult, error) {
	if conn == nil {
		return nil, fmt.Errorf("migration connection is nil")
	}

	if _, err := conn.ExecContext(ctx, createGoMigrationsTableSQL); err != nil {
		return nil, fmt.Errorf("ensure go_schema_migrations table: %w", err)
	}

	applied := make(map[string]string)
	rows, err := conn.QueryContext(ctx, selectAppliedMigrationsSQL)
	if err != nil {
		return nil, fmt.Errorf("query applied migrations: %w", err)
	}
	for rows.Next() {
		var version, checksum string
		if err := rows.Scan(&version, &checksum); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("scan applied migration row: %w", err)
		}
		applied[version] = checksum
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, fmt.Errorf("iterate applied migration rows: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("close applied migration rows: %w", err)
	}

	result := &MigrationResult{
		Applied: make([]string, 0),
		Skipped: make([]string, 0),
	}

	for _, m := range migrations {
		if existingChecksum, ok := applied[m.Version]; ok {
			if !strings.EqualFold(existingChecksum, m.Checksum) {
				return nil, fmt.Errorf(
					"migration checksum mismatch for version %s (%s): db=%s file=%s",
					m.Version, m.Filename, existingChecksum, m.Checksum,
				)
			}
			result.Skipped = append(result.Skipped, m.Filename)
			continue
		}

		if strings.TrimSpace(m.SQL) == "" {
			return nil, fmt.Errorf("migration %s is empty", m.Filename)
		}

		if _, err := conn.ExecContext(ctx, m.SQL); err != nil {
			return result, fmt.Errorf("execute migration %s: %w", m.Filename, err)
		}

		if _, err := conn.ExecContext(ctx, insertAppliedMigrationSQL, m.Version, m.Filename, m.Checksum); err != nil {
			return result, fmt.Errorf("record migration %s: %w", m.Filename, err)
		}
		result.Applied = append(result.Applied, m.Filename)
	}

	return result, nil
}
