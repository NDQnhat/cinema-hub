package database

import (
	"strings"
	"testing"

	"cinema-hub-backend-go/internal/config"

	"github.com/go-sql-driver/mysql"
)

func TestBuildDSNEnforcesMultiStatementsAndStripsJDBCParam(t *testing.T) {
	cfg := &config.Config{
		DBDSN:           "user:secret@tcp(127.0.0.1:3306)/cinema_test?multiStatements=true&createDatabaseIfNotExist=true",
		DBConnTimeoutMS: 30000,
	}

	apiDSN, err := BuildDSN(cfg, false)
	if err != nil {
		t.Fatalf("BuildDSN(false) error: %v", err)
	}
	mcAPI, err := mysql.ParseDSN(apiDSN)
	if err != nil {
		t.Fatalf("ParseDSN apiDSN error: %v", err)
	}
	if mcAPI.MultiStatements {
		t.Fatal("API DSN MUST force MultiStatements=false even if DB_DSN sets multiStatements=true")
	}
	if !mcAPI.ParseTime {
		t.Error("expected ParseTime=true")
	}
	if _, exists := mcAPI.Params["createDatabaseIfNotExist"]; exists {
		t.Error("expected JDBC param createDatabaseIfNotExist to be stripped")
	}
	if !strings.Contains(apiDSN, "charset=utf8mb4") {
		t.Errorf("apiDSN %q missing charset=utf8mb4", apiDSN)
	}

	migDSN, err := BuildDSN(cfg, true)
	if err != nil {
		t.Fatalf("BuildDSN(true) error: %v", err)
	}
	mcMig, err := mysql.ParseDSN(migDSN)
	if err != nil {
		t.Fatalf("ParseDSN migDSN error: %v", err)
	}
	if !mcMig.MultiStatements {
		t.Fatal("migration DSN MUST set MultiStatements=true")
	}
}

func TestBuildDSNInvalidDoesNotLeakSecret(t *testing.T) {
	cfg := &config.Config{DBDSN: "user:supersecretpassword@invalid-dsn-without-closing-paren("}
	_, err := BuildDSN(cfg, false)
	if err == nil {
		t.Fatal("expected error for malformed DB_DSN")
	}
	if strings.Contains(err.Error(), "supersecretpassword") {
		t.Fatalf("error leaked secret: %v", err)
	}
}

func TestBitBoolScanAndValue(t *testing.T) {
	cases := []struct {
		name    string
		in      any
		want    bool
		wantErr bool
	}{
		{"nil", nil, false, false},
		{"byte0", []byte{0}, false, false},
		{"byte1", []byte{1}, true, false},
		{"empty_bytes", []byte{}, false, false},
		{"bool_true", true, true, false},
		{"bool_false", false, false, false},
		{"int64_1", int64(1), true, false},
		{"int64_0", int64(0), false, false},
		{"string_1", "1", true, false},
		{"string_0", "0", false, false},
		{"unsupported", struct{}{}, false, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var b BitBool
			err := b.Scan(tc.in)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for %T", tc.in)
				}
				return
			}
			if err != nil {
				t.Fatalf("Scan(%v) failed: %v", tc.in, err)
			}
			if b.Bool() != tc.want {
				t.Errorf("got %v, want %v", b.Bool(), tc.want)
			}
		})
	}

	v1, _ := BitBool(true).Value()
	if bs, ok := v1.([]byte); !ok || len(bs) != 1 || bs[0] != 1 {
		t.Errorf("BitBool(true).Value() = %#v, want []byte{1}", v1)
	}
	v0, _ := BitBool(false).Value()
	if bs, ok := v0.([]byte); !ok || len(bs) != 1 || bs[0] != 0 {
		t.Errorf("BitBool(false).Value() = %#v, want []byte{0}", v0)
	}
}
