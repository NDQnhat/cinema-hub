package domain

import (
	"database/sql"
	"testing"
)

func strPtr(s string) *string { return &s }

func TestGenderConverter(t *testing.T) {
	if out, err := GenderToDB(nil); err != nil || out != nil {
		t.Fatalf("GenderToDB(nil) = %v, %v", out, err)
	}
	if out, err := GenderFromDB(nil); err != nil || out != nil {
		t.Fatalf("GenderFromDB(nil) = %v, %v", out, err)
	}
	if out, err := GenderFromNullString(sql.NullString{Valid: false}); err != nil || out != nil {
		t.Fatalf("GenderFromNullString(invalid) = %v, %v", out, err)
	}

	g := GenderFemale
	dbVal, err := GenderToDB(&g)
	if err != nil || dbVal == nil || *dbVal != "female" {
		t.Fatalf("GenderToDB(FEMALE) = %v, %v", dbVal, err)
	}

	got, err := GenderFromDB(strPtr("MaLe"))
	if err != nil || got == nil || *got != GenderMale {
		t.Fatalf("GenderFromDB(MaLe) = %v, %v", got, err)
	}

	if _, err := GenderFromDB(strPtr("invalid")); err == nil {
		t.Fatal("expected error for invalid gender value")
	}
	bad := Gender("INVALID")
	if _, err := GenderToDB(&bad); err == nil {
		t.Fatal("expected error for invalid Gender enum")
	}
}

func TestHallTypeConverter(t *testing.T) {
	if out, err := HallTypeToDB(nil); err != nil || out != nil {
		t.Fatalf("HallTypeToDB(nil) = %v, %v", out, err)
	}
	if out, err := HallTypeFromDB(nil); err != nil || out != nil {
		t.Fatalf("HallTypeFromDB(nil) = %v, %v", out, err)
	}

	h := HallTypeTwoD
	dbVal, err := HallTypeToDB(&h)
	if err != nil || dbVal == nil || *dbVal != "2D" {
		t.Fatalf("HallTypeToDB(TWO_D) = %v, %v", dbVal, err)
	}

	// Accepts dbValue (trimmed, case-insensitive) AND enum name alias.
	for _, tc := range []struct {
		raw  string
		want HallType
	}{
		{" 2d ", HallTypeTwoD},
		{"TWO_D", HallTypeTwoD},
		{"3D", HallTypeThreeD},
		{"three_d", HallTypeThreeD},
		{"4dx", HallTypeFourDX},
		{"FOUR_DX", HallTypeFourDX},
		{"imax", HallTypeIMAX},
		{"gold_class", HallTypeGoldClass},
	} {
		got, err := HallTypeFromDB(strPtr(tc.raw))
		if err != nil || got == nil || *got != tc.want {
			t.Errorf("HallTypeFromDB(%q) = %v, %v; want %s", tc.raw, got, err, tc.want)
		}
	}

	if _, err := HallTypeFromDB(strPtr("8DX")); err == nil {
		t.Fatal("expected error for unknown hall type")
	}
}
