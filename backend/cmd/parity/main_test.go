package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParityCLIMatchWithIgnoredFieldsAndHeaderNormalization(t *testing.T) {
	srvA := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json;charset=utf-8")
		w.Header().Add("Set-Cookie", "refresh_token=token-AAA; Path=/api/v1/auth; HttpOnly; SameSite=Lax")
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"success":true,"data":{"count":10,"big":9007199254740993},"timestamp":"2026-01-01T00:00:00","error_id":"id-a","jti":"j1"}`))
	}))
	defer srvA.Close()

	srvB := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=UTF-8")
		w.Header().Add("Set-Cookie", "refresh_token=token-BBB; SameSite=lax; HttpOnly; Path=/api/v1/auth")
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"success":true,"data":{"count":10.0,"big":9007199254740993},"timestamp":"2026-12-26T12:00:00","error_id":"id-b","jti":"j2"}`))
	}))
	defer srvB.Close()

	var stdout, stderr bytes.Buffer
	code := runCLI([]string{
		"--base-a", srvA.URL,
		"--base-b", srvB.URL,
		"--path", "/test",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d; stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
}

func TestParityDetectsStatusHeaderNullArrayPrecisionAndRedactsCookie(t *testing.T) {
	srvA := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=UTF-8")
		w.Header().Add("Set-Cookie", "refresh_token=secret-value-A; HttpOnly; Secure")
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"x":null,"arr":[1,2],"big":9007199254740993}`))
	}))
	defer srvA.Close()

	srvB := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=UTF-8")
		w.Header().Add("Set-Cookie", "refresh_token=secret-value-B; HttpOnly")
		w.Header().Set("Retry-After", "30")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"arr":[1,3],"big":9007199254740992}`))
	}))
	defer srvB.Close()

	var stdout, stderr bytes.Buffer
	code := runCLI([]string{
		"--base-a", srvA.URL,
		"--base-b", srvB.URL,
		"--path", "/diff",
	}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit 1, got %d", code)
	}
	out := stdout.String()
	for _, want := range []string{
		"status mismatch: A=200 B=400",
		"header Content-Type mismatch",
		"header Set-Cookie mismatch",
		"header Retry-After mismatch",
		"$.x: present in A (null), missing in B",
		"$.arr[1]: number mismatch A=2 B=3",
		"$.big: number mismatch A=9007199254740993 B=9007199254740992",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("diff output missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "secret-value-A") || strings.Contains(out, "secret-value-B") {
		t.Fatalf("Set-Cookie token leaked into diff output:\n%s", out)
	}
}

func TestParitySuiteJSONAndNonJSONAndInvalidArgs(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/plain" {
			w.Header().Set("Content-Type", "text/plain")
			_, _ = w.Write([]byte("hello world"))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"UP"}`))
	}))
	defer srv.Close()

	suiteFile := filepath.Join(t.TempDir(), "suite.json")
	suiteJSON := `{"name":"smoke","cases":[{"name":"health","method":"GET","path":"/health","expected_status":200},{"name":"plain","method":"GET","path":"/plain"}]}`
	if err := os.WriteFile(suiteFile, []byte(suiteJSON), 0o600); err != nil {
		t.Fatalf("write suite: %v", err)
	}

	var stdout, stderr bytes.Buffer
	if code := runCLI([]string{"--base-a", srv.URL, "--base-b", srv.URL, "--suite", suiteFile}, &stdout, &stderr); code != 0 {
		t.Fatalf("suite expected exit 0, got %d; out=%s err=%s", code, stdout.String(), stderr.String())
	}

	// Invalid args -> exit 2.
	if code := runCLI([]string{"--base-a", srv.URL}, &stdout, &stderr); code != 2 {
		t.Fatalf("missing flags expected exit 2, got %d", code)
	}
}

func TestParitySetCookieMaxAgeAndDomainComparison(t *testing.T) {
	// Max-Age=604800 vs omitted (session cookie) must mismatch, while dynamic Expires and cookie values stay ignored.
	t.Run("max_age_vs_session_mismatch", func(t *testing.T) {
		diffs := compareHeader(
			"Set-Cookie",
			[]string{"refreshToken=tok-a; Path=/api/v1/auth; Max-Age=604800; Expires=Thu, 01 Jan 2099 00:00:00 GMT; HttpOnly; SameSite=Lax"},
			[]string{"refreshToken=tok-b; Path=/api/v1/auth; HttpOnly; SameSite=Lax"},
		)
		if len(diffs) != 1 || !strings.Contains(diffs[0], "max-age=604800") {
			t.Fatalf("expected max-age mismatch, got %v", diffs)
		}
	})

	t.Run("max_age_zero_vs_missing_mismatch", func(t *testing.T) {
		diffs := compareHeader(
			"Set-Cookie",
			[]string{"refreshToken=; Path=/api/v1/auth; Max-Age=0; Expires=Thu, 01 Jan 1970 00:00:00 GMT; HttpOnly; SameSite=Lax"},
			[]string{"refreshToken=; Path=/api/v1/auth; HttpOnly; SameSite=Lax"},
		)
		if len(diffs) != 1 || !strings.Contains(diffs[0], "max-age=0") {
			t.Fatalf("expected max-age=0 mismatch, got %v", diffs)
		}
	})

	t.Run("domain_mismatch_and_case_insensitive_match", func(t *testing.T) {
		diffs := compareHeader(
			"Set-Cookie",
			[]string{"refreshToken=aaa; Path=/api/v1/auth; Domain=example.com; Max-Age=604800; HttpOnly"},
			[]string{"refreshToken=bbb; Path=/api/v1/auth; Domain=other.com; Max-Age=604800; HttpOnly"},
		)
		if len(diffs) != 1 || !strings.Contains(diffs[0], "domain=example.com") {
			t.Fatalf("expected domain mismatch, got %v", diffs)
		}

		same := compareHeader(
			"Set-Cookie",
			[]string{"refreshToken=aaa; Path=/api/v1/auth; Domain=Example.COM; Max-Age=604800; Expires=Mon, 01 Jan 2029 00:00:00 GMT; HttpOnly; SameSite=Lax"},
			[]string{"refreshToken=bbb; SameSite=lax; HttpOnly; Max-Age=604800; Expires=Tue, 02 Jan 2030 00:00:00 GMT; Domain=example.com; Path=/api/v1/auth"},
		)
		if len(same) != 0 {
			t.Fatalf("expected identical normalized cookies, got %v", same)
		}
	})
}
