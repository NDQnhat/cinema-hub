package domain

import (
	"database/sql"
	"fmt"
	"strings"
)

// GenderToDB mirrors GenderConverter.convertToDatabaseColumn.
func GenderToDB(g *Gender) (*string, error) {
	if g == nil {
		return nil, nil
	}
	v, err := g.DBValue()
	if err != nil {
		return nil, err
	}
	return &v, nil
}

// GenderFromDB mirrors Gender.fromDbValue (GenderConverter.convertToEntityAttribute):
// nil -> nil, case-insensitive match against "male"/"female"/"other", invalid returns error.
func GenderFromDB(dbData *string) (*Gender, error) {
	if dbData == nil {
		return nil, nil
	}
	raw := *dbData
	for _, g := range GenderValues() {
		dbVal, _ := g.DBValue()
		if strings.EqualFold(dbVal, raw) {
			res := g
			return &res, nil
		}
	}
	return nil, fmt.Errorf("unknown gender value: %s", raw)
}

// GenderFromNullString converts a sql.NullString into *Gender via GenderFromDB.
func GenderFromNullString(ns sql.NullString) (*Gender, error) {
	if !ns.Valid {
		return nil, nil
	}
	v := ns.String
	return GenderFromDB(&v)
}

// HallTypeToDB mirrors HallTypeConverter.convertToDatabaseColumn.
func HallTypeToDB(h *HallType) (*string, error) {
	if h == nil {
		return nil, nil
	}
	v, err := h.DBValue()
	if err != nil {
		return nil, err
	}
	return &v, nil
}

// HallTypeFromDB mirrors HallType.fromDbValue (HallTypeConverter.convertToEntityAttribute):
// nil -> nil, trims whitespace, matches either dbValue ("2D", "3D", ...) or enum name
// ("TWO_D", "THREE_D", ...) case-insensitively, invalid returns error.
func HallTypeFromDB(dbData *string) (*HallType, error) {
	if dbData == nil {
		return nil, nil
	}
	normalized := strings.TrimSpace(*dbData)
	for _, h := range HallTypeValues() {
		dbVal, _ := h.DBValue()
		if strings.EqualFold(dbVal, normalized) || strings.EqualFold(string(h), normalized) {
			res := h
			return &res, nil
		}
	}
	return nil, fmt.Errorf("unknown hall type value: %s", *dbData)
}

// HallTypeFromNullString converts a sql.NullString into *HallType via HallTypeFromDB.
func HallTypeFromNullString(ns sql.NullString) (*HallType, error) {
	if !ns.Valid {
		return nil, nil
	}
	v := ns.String
	return HallTypeFromDB(&v)
}
