package security

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestSQLUserLoader(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	loader := NewSQLUserLoader(db)

	// Multi-role active user.
	rows := sqlmock.NewRows([]string{"id", "email", "full_name", "is_active", "slug", "name"}).
		AddRow(1, "admin@cinema.vn", "Admin", 1, "admin", "Admin Role").
		AddRow(1, "admin@cinema.vn", "Admin", 1, "", "STAFF").
		AddRow(1, "admin@cinema.vn", "Admin", 1, "ROLE_ADMIN", "Duplicate Admin")
	mock.ExpectQuery("SELECT u.id, u.email, u.full_name, COALESCE").
		WithArgs("admin@cinema.vn").
		WillReturnRows(rows)

	p, err := loader.LoadByEmail(context.Background(), "admin@cinema.vn")
	if err != nil {
		t.Fatalf("LoadByEmail error: %v", err)
	}
	if p == nil || !p.Active || !reflect.DeepEqual(p.Roles, []string{"ROLE_ADMIN", "ROLE_STAFF"}) {
		t.Fatalf("unexpected principal: %+v", p)
	}

	// User with no roles (NULL slug/name) and inactive (is_active=0).
	rowsNoRole := sqlmock.NewRows([]string{"id", "email", "full_name", "is_active", "slug", "name"}).
		AddRow(2, "locked@cinema.vn", "Locked", 0, sql.NullString{}, sql.NullString{})
	mock.ExpectQuery("SELECT u.id, u.email, u.full_name, COALESCE").
		WithArgs("locked@cinema.vn").
		WillReturnRows(rowsNoRole)

	p2, err := loader.LoadByEmail(context.Background(), "locked@cinema.vn")
	if err != nil || p2 == nil || p2.Active || len(p2.Roles) != 0 {
		t.Fatalf("unexpected inactive user: %+v err=%v", p2, err)
	}

	// Not found returns (nil, nil).
	mock.ExpectQuery("SELECT u.id, u.email, u.full_name, COALESCE").
		WithArgs("nobody@cinema.vn").
		WillReturnRows(sqlmock.NewRows([]string{"id", "email", "full_name", "is_active", "slug", "name"}))

	p3, err := loader.LoadByEmail(context.Background(), "nobody@cinema.vn")
	if err != nil || p3 != nil {
		t.Fatalf("expected (nil, nil), got (%+v, %v)", p3, err)
	}

	// DB error propagated.
	mock.ExpectQuery("SELECT u.id, u.email, u.full_name, COALESCE").
		WithArgs("err@cinema.vn").
		WillReturnError(errors.New("db error"))
	if _, err := loader.LoadByEmail(context.Background(), "err@cinema.vn"); err == nil {
		t.Fatal("expected DB error")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}
