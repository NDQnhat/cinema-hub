package httpx

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestApiResponsePreservesZeroValuesAndOmitsNull(t *testing.T) {
	resp := NewSuccess(0, "ok")
	raw, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	s := string(raw)
	if !strings.Contains(s, `"data":0`) || !strings.Contains(s, `"success":true`) || !strings.Contains(s, `"message":"ok"`) {
		t.Errorf("unexpected JSON: %s", s)
	}

	respFalse := NewSuccess(false, "")
	rawFalse, _ := json.Marshal(respFalse)
	sf := string(rawFalse)
	if !strings.Contains(sf, `"data":false`) || strings.Contains(sf, `"message"`) {
		t.Errorf("unexpected false/empty JSON: %s", sf)
	}

	errResp := NewErrorAPI("boom")
	rawErr, _ := json.Marshal(errResp)
	se := string(rawErr)
	if !strings.Contains(se, `"success":false`) || strings.Contains(se, `"data"`) {
		t.Errorf("unexpected error ApiResponse JSON: %s", se)
	}
}

func TestPageResponseNeverOmitsZeroOrFalseAndEmptySlice(t *testing.T) {
	p := NewPageResponse[string](nil, 0, 0, 0)
	raw, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	s := string(raw)
	for _, want := range []string{
		`"content":[]`,
		`"page_no":0`,
		`"page_size":0`,
		`"total_elements":0`,
		`"total_pages":0`,
		`"last":true`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("PageResponse JSON %s missing %s", s, want)
		}
	}

	p2 := NewPageResponse([]string{"a"}, 0, 10, 25)
	if p2.TotalPages != 3 || p2.Last {
		t.Errorf("unexpected paging math: totalPages=%d last=%v", p2.TotalPages, p2.Last)
	}
	raw2, _ := json.Marshal(p2)
	if !strings.Contains(string(raw2), `"last":false`) {
		t.Errorf("expected explicit last:false in %s", string(raw2))
	}
}
