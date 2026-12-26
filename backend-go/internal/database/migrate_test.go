package database

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestLoadMigrationsOrdersNumericallyAndValidates(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"V10__ten.sql": "SELECT 10;",
		"V2__two.sql":  "SELECT 2;",
		"V0__base.sql": "SELECT 0;",
		"README.md":    "ignore non-sql",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	migs, err := LoadMigrations(dir)
	if err != nil {
		t.Fatalf("LoadMigrations failed: %v", err)
	}
	if len(migs) != 3 {
		t.Fatalf("got %d migrations, want 3", len(migs))
	}
	if migs[0].Version != "0" || migs[1].Version != "2" || migs[2].Version != "10" {
		t.Errorf("wrong numeric sort order: %s, %s, %s", migs[0].Version, migs[1].Version, migs[2].Version)
	}

	// Duplicate numeric version ("02" vs "2") must fail.
	if err := os.WriteFile(filepath.Join(dir, "V02__dup.sql"), []byte("SELECT 2;"), 0o600); err != nil {
		t.Fatalf("write dup: %v", err)
	}
	if _, err := LoadMigrations(dir); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("expected duplicate error, got %v", err)
	}

	// Invalid .sql filename must fail.
	badDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(badDir, "V1_single_underscore.sql"), []byte("SELECT 1;"), 0o600); err != nil {
		t.Fatalf("write bad: %v", err)
	}
	if _, err := LoadMigrations(badDir); err == nil {
		t.Fatal("expected invalid filename error")
	}
}

func TestRunMigrationsOnConnIdempotentAndChecksumFailClosed(t *testing.T) {
	migs := []Migration{
		{VersionNum: 0, Version: "0", Filename: "V0__base.sql", Checksum: "aaa", SQL: "CREATE TABLE t0 (id INT);"},
		{VersionNum: 1, Version: "1", Filename: "V1__next.sql", Checksum: "bbb", SQL: "CREATE TABLE t1 (id INT);"},
	}

	db2, mock2, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db2.Close()

	mock2.ExpectExec("CREATE TABLE IF NOT EXISTS `go_schema_migrations`").
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock2.ExpectQuery("SELECT version, checksum_sha256 FROM go_schema_migrations").
		WillReturnRows(sqlmock.NewRows([]string{"version", "checksum_sha256"}).AddRow("0", "AAA"))
	mock2.ExpectExec(`CREATE TABLE t1 \(id INT\);`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock2.ExpectExec("INSERT INTO go_schema_migrations").
		WithArgs("1", "V1__next.sql", "bbb").
		WillReturnResult(sqlmock.NewResult(1, 1))

	res, err := RunMigrationsOnConn(context.Background(), db2, migs)
	if err != nil {
		t.Fatalf("RunMigrationsOnConn error: %v", err)
	}
	if len(res.Skipped) != 1 || res.Skipped[0] != "V0__base.sql" {
		t.Errorf("Skipped = %v, want [V0__base.sql]", res.Skipped)
	}
	if len(res.Applied) != 1 || res.Applied[0] != "V1__next.sql" {
		t.Errorf("Applied = %v, want [V1__next.sql]", res.Applied)
	}
	if err := mock2.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}

	// Checksum drift must fail closed without executing pending migrations.
	db3, mock3, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db3.Close()

	mock3.ExpectExec("CREATE TABLE IF NOT EXISTS `go_schema_migrations`").
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock3.ExpectQuery("SELECT version, checksum_sha256 FROM go_schema_migrations").
		WillReturnRows(sqlmock.NewRows([]string{"version", "checksum_sha256"}).AddRow("0", "TAMPERED"))

	if _, err := RunMigrationsOnConn(context.Background(), db3, migs); err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("expected checksum mismatch error, got %v", err)
	}
	if err := mock3.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations on checksum test: %v", err)
	}

	// SQL failure must NOT insert row into go_schema_migrations.
	db4, mock4, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db4.Close()

	mock4.ExpectExec("CREATE TABLE IF NOT EXISTS `go_schema_migrations`").
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock4.ExpectQuery("SELECT version, checksum_sha256 FROM go_schema_migrations").
		WillReturnRows(sqlmock.NewRows([]string{"version", "checksum_sha256"}))
	mock4.ExpectExec(`CREATE TABLE t0 \(id INT\);`).
		WillReturnError(errors.New("syntax boom"))

	if _, err := RunMigrationsOnConn(context.Background(), db4, migs); err == nil {
		t.Fatal("expected execution error")
	}
	if err := mock4.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations on sql error test: %v", err)
	}
}
