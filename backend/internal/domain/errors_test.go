package domain

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestErrorsAsMatchingAndSoftDeleteJSON(t *testing.T) {
	id := int64(42)
	preview := NewSoftDeletePreviewResponse("ROOM", &id, "Room 1", 0, 0, nil, nil)
	if preview.Blocked() {
		t.Fatal("empty showtimes and tickets should not be blocked")
	}

	raw, err := json.Marshal(preview)
	if err != nil {
		t.Fatalf("json.Marshal preview: %v", err)
	}
	s := string(raw)
	for _, want := range []string{
		`"target_type":"ROOM"`,
		`"target_id":42`,
		`"target_name":"Room 1"`,
		`"room_count":0`,
		`"seat_count":0`,
		`"showtimes":[]`,
		`"tickets":[]`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("preview JSON %s missing %s", s, want)
		}
	}

	wrapped := fmt.Errorf("wrap: %w", NewSoftDeleteBlockedException("blocked", preview))
	var sdb *SoftDeleteBlockedException
	if !errors.As(wrapped, &sdb) || sdb.Error() != "blocked" {
		t.Fatalf("errors.As failed for SoftDeleteBlockedException: %v", wrapped)
	}

	checks := []error{
		NewBusinessException("biz"),
		NewConflictException("conflict"),
		NewForbiddenException("forbidden"),
		NewResourceNotFoundException("missing"),
		NewTooManyRequestsException("rate"),
		NewUnauthorizedException("unauth"),
	}
	for _, e := range checks {
		if e.Error() == "" {
			t.Errorf("empty Error() for %T", e)
		}
	}

	var be *BusinessException
	if !errors.As(fmt.Errorf("ctx: %w", NewBusinessException("b")), &be) {
		t.Error("errors.As failed for BusinessException")
	}
	var ce *ConflictException
	if !errors.As(fmt.Errorf("ctx: %w", NewConflictException("c")), &ce) {
		t.Error("errors.As failed for ConflictException")
	}
	var fe *ForbiddenException
	if !errors.As(fmt.Errorf("ctx: %w", NewForbiddenException("f")), &fe) {
		t.Error("errors.As failed for ForbiddenException")
	}
	var ne *ResourceNotFoundException
	if !errors.As(fmt.Errorf("ctx: %w", NewResourceNotFoundException("n")), &ne) {
		t.Error("errors.As failed for ResourceNotFoundException")
	}
	var tm *TooManyRequestsException
	if !errors.As(fmt.Errorf("ctx: %w", NewTooManyRequestsException("t")), &tm) {
		t.Error("errors.As failed for TooManyRequestsException")
	}
	var ue *UnauthorizedException
	if !errors.As(fmt.Errorf("ctx: %w", NewUnauthorizedException("u")), &ue) {
		t.Error("errors.As failed for UnauthorizedException")
	}
}
