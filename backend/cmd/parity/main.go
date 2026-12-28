package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/big"
	"mime"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"
)

const (
	defaultIgnoreFields   = "timestamp,error_id,access_token,refresh_token,jti,started_at"
	defaultCompareHeaders = "Content-Type,Retry-After,Set-Cookie"
)

type headerList []string

func (h *headerList) String() string {
	return strings.Join(*h, ",")
}

func (h *headerList) Set(val string) error {
	*h = append(*h, val)
	return nil
}

// Suite defines a JSON file containing multiple parity test cases.
type Suite struct {
	Name  string      `json:"name"`
	Cases []SuiteCase `json:"cases"`
}

// SuiteCase describes one HTTP request pair to compare between baseA and baseB.
type SuiteCase struct {
	Name           string            `json:"name"`
	Method         string            `json:"method"`
	Path           string            `json:"path"`
	Headers        map[string]string `json:"headers"`
	Body           json.RawMessage   `json:"body"`
	IgnoreFields   []string          `json:"ignore_fields"`
	CompareHeaders []string          `json:"compare_headers"`
	ExpectedStatus int               `json:"expected_status"`
}

// CaseResult holds the outcome and diffs for a single parity comparison.
type CaseResult struct {
	Name    string
	StatusA int
	StatusB int
	Diffs   []string
	Err     error
}

// Matched reports whether the case passed without errors or diffs.
func (r CaseResult) Matched() bool {
	return r.Err == nil && len(r.Diffs) == 0
}

type config struct {
	baseA          string
	baseB          string
	method         string
	path           string
	headers        headerList
	body           string
	suitePath      string
	ignoreFields   []string
	compareHeaders []string
	timeout        time.Duration
}

func main() {
	os.Exit(runCLI(os.Args[1:], os.Stdout, os.Stderr))
}

func runCLI(args []string, stdout, stderr io.Writer) int {
	cfg, err := parseFlags(args, stderr)
	if err != nil {
		fmt.Fprintf(stderr, "argument error: %v\n", err)
		return 2
	}

	var cases []SuiteCase
	if cfg.suitePath != "" {
		suite, err := loadSuite(cfg.suitePath)
		if err != nil {
			fmt.Fprintf(stderr, "suite error: %v\n", err)
			return 2
		}
		cases = suite.Cases
	} else {
		hdrs, err := parseHeaderFlags(cfg.headers)
		if err != nil {
			fmt.Fprintf(stderr, "header error: %v\n", err)
			return 2
		}
		var rawBody json.RawMessage
		if cfg.body != "" {
			rawBody = json.RawMessage(cfg.body)
		}
		cases = []SuiteCase{{
			Name:    cfg.method + " " + cfg.path,
			Method:  cfg.method,
			Path:    cfg.path,
			Headers: hdrs,
			Body:    rawBody,
		}}
	}

	client := newHTTPClient(cfg.timeout)
	ctx := context.Background()

	passed := 0
	failed := 0
	for _, sc := range cases {
		res := executeCase(ctx, client, cfg.baseA, cfg.baseB, sc, cfg.ignoreFields, cfg.compareHeaders)
		if res.Matched() {
			passed++
			fmt.Fprintf(stdout, "[PASS] %s (status %d == %d)\n", res.Name, res.StatusA, res.StatusB)
			continue
		}
		failed++
		if res.Err != nil {
			fmt.Fprintf(stdout, "[FAIL] %s: %v\n", res.Name, res.Err)
			continue
		}
		fmt.Fprintf(stdout, "[FAIL] %s (%d diff(s)):\n", res.Name, len(res.Diffs))
		for _, d := range res.Diffs {
			fmt.Fprintf(stdout, "  - %s\n", d)
		}
	}

	fmt.Fprintf(stdout, "Summary: %d passed, %d failed\n", passed, failed)
	if failed > 0 {
		return 1
	}
	return 0
}

func parseFlags(args []string, stderr io.Writer) (*config, error) {
	fs := flag.NewFlagSet("parity", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var (
		baseA          = fs.String("base-a", "", "Reference base URL (e.g. http://localhost:8080/api/v1)")
		baseB          = fs.String("base-b", "", "Candidate base URL (e.g. http://localhost:8081/api/v1)")
		method         = fs.String("method", http.MethodGet, "HTTP method for single request")
		path           = fs.String("path", "", "Request path relative to base URL")
		body           = fs.String("body", "", "Request body string for single request")
		suitePath      = fs.String("suite", "", "Optional path to JSON parity suite")
		ignoreFields   = fs.String("ignore-fields", defaultIgnoreFields, "Comma-separated JSON object keys to ignore")
		compareHeaders = fs.String("compare-headers", defaultCompareHeaders, "Comma-separated HTTP headers to compare")
		timeout        = fs.Duration("timeout", 10*time.Second, "Per-request HTTP timeout")
		headers        headerList
	)
	fs.Var(&headers, "header", "Repeatable request header 'Key: Value'")

	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	if strings.TrimSpace(*baseA) == "" || strings.TrimSpace(*baseB) == "" {
		return nil, errors.New("--base-a and --base-b are required")
	}
	if *suitePath == "" && strings.TrimSpace(*path) == "" {
		return nil, errors.New("either --suite or --path is required")
	}
	if *timeout <= 0 {
		return nil, errors.New("--timeout must be > 0")
	}

	return &config{
		baseA:          strings.TrimRight(strings.TrimSpace(*baseA), "/"),
		baseB:          strings.TrimRight(strings.TrimSpace(*baseB), "/"),
		method:         strings.ToUpper(strings.TrimSpace(*method)),
		path:           *path,
		headers:        headers,
		body:           *body,
		suitePath:      *suitePath,
		ignoreFields:   splitCSV(*ignoreFields),
		compareHeaders: splitCSV(*compareHeaders),
		timeout:        *timeout,
	}, nil
}

func loadSuite(path string) (*Suite, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read suite %q: %w", path, err)
	}
	var suite Suite
	if err := json.Unmarshal(data, &suite); err != nil {
		return nil, fmt.Errorf("parse suite %q: %w", path, err)
	}
	if len(suite.Cases) == 0 {
		return nil, fmt.Errorf("suite %q contains no cases", path)
	}
	for i := range suite.Cases {
		if suite.Cases[i].Method == "" {
			suite.Cases[i].Method = http.MethodGet
		} else {
			suite.Cases[i].Method = strings.ToUpper(suite.Cases[i].Method)
		}
		if suite.Cases[i].Name == "" {
			suite.Cases[i].Name = suite.Cases[i].Method + " " + suite.Cases[i].Path
		}
		if suite.Cases[i].Path == "" {
			return nil, fmt.Errorf("suite case %d (%s) missing path", i, suite.Cases[i].Name)
		}
	}
	return &suite, nil
}

func newHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout: timeout,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

func executeCase(
	ctx context.Context,
	client *http.Client,
	baseA, baseB string,
	sc SuiteCase,
	defaultIgnores []string,
	defaultHeaders []string,
) CaseResult {
	res := CaseResult{Name: sc.Name}
	if res.Name == "" {
		res.Name = sc.Method + " " + sc.Path
	}

	urlA := joinURL(baseA, sc.Path)
	urlB := joinURL(baseB, sc.Path)

	respA, bodyA, err := doRequest(ctx, client, sc.Method, urlA, sc.Headers, sc.Body)
	if err != nil {
		res.Err = fmt.Errorf("request A (%s): %w", urlA, err)
		return res
	}
	respB, bodyB, err := doRequest(ctx, client, sc.Method, urlB, sc.Headers, sc.Body)
	if err != nil {
		res.Err = fmt.Errorf("request B (%s): %w", urlB, err)
		return res
	}

	res.StatusA = respA.StatusCode
	res.StatusB = respB.StatusCode

	ignores := mergeIgnoreSet(defaultIgnores, sc.IgnoreFields)
	hdrs := defaultHeaders
	if len(sc.CompareHeaders) > 0 {
		hdrs = sc.CompareHeaders
	}

	res.Diffs = compareResponses(respA, bodyA, respB, bodyB, ignores, hdrs, sc.ExpectedStatus)
	return res
}

func doRequest(
	ctx context.Context,
	client *http.Client,
	method, url string,
	headers map[string]string,
	body json.RawMessage,
) (*http.Response, []byte, error) {
	var bodyReader io.Reader
	if len(body) > 0 {
		bodyReader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return nil, nil, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, err
	}
	return resp, raw, nil
}

func compareResponses(
	respA *http.Response, bodyA []byte,
	respB *http.Response, bodyB []byte,
	ignoreFields map[string]struct{},
	compareHeaders []string,
	expectedStatus int,
) []string {
	var diffs []string

	if respA.StatusCode != respB.StatusCode {
		diffs = append(diffs, fmt.Sprintf("status mismatch: A=%d B=%d", respA.StatusCode, respB.StatusCode))
	}
	if expectedStatus > 0 && (respA.StatusCode != expectedStatus || respB.StatusCode != expectedStatus) {
		diffs = append(diffs, fmt.Sprintf("expected_status=%d mismatch: A=%d B=%d", expectedStatus, respA.StatusCode, respB.StatusCode))
	}

	for _, hdr := range compareHeaders {
		hdr = strings.TrimSpace(hdr)
		if hdr == "" {
			continue
		}
		diffs = append(diffs, compareHeader(hdr, respA.Header.Values(hdr), respB.Header.Values(hdr))...)
	}

	diffs = append(diffs, compareBodies(bodyA, bodyB, ignoreFields)...)
	return diffs
}

func compareHeader(name string, valsA, valsB []string) []string {
	lower := strings.ToLower(name)
	switch lower {
	case "content-type":
		normA := normalizeContentTypeHeaders(valsA)
		normB := normalizeContentTypeHeaders(valsB)
		if !stringSlicesEqual(normA, normB) {
			return []string{fmt.Sprintf("header %s mismatch: A=%v B=%v", name, normA, normB)}
		}
		return nil

	case "set-cookie":
		normA := normalizeSetCookieHeaders(valsA)
		normB := normalizeSetCookieHeaders(valsB)
		if !stringSlicesEqual(normA, normB) {
			return []string{fmt.Sprintf("header %s mismatch: A=%v B=%v", name, normA, normB)}
		}
		return nil

	default:
		normA := normalizePlainHeaders(valsA)
		normB := normalizePlainHeaders(valsB)
		if !stringSlicesEqual(normA, normB) {
			if isSensitiveHeader(lower) {
				return []string{fmt.Sprintf("header %s mismatch: A=[REDACTED:%d] B=[REDACTED:%d]", name, len(normA), len(normB))}
			}
			return []string{fmt.Sprintf("header %s mismatch: A=%v B=%v", name, normA, normB)}
		}
		return nil
	}
}

func normalizeContentTypeHeaders(vals []string) []string {
	out := make([]string, 0, len(vals))
	for _, raw := range vals {
		mediaType, params, err := mime.ParseMediaType(raw)
		if err != nil {
			out = append(out, strings.ToLower(strings.TrimSpace(raw)))
			continue
		}
		entry := strings.ToLower(mediaType)
		if cs, ok := params["charset"]; ok && strings.TrimSpace(cs) != "" {
			entry += "; charset=" + strings.ToLower(strings.TrimSpace(cs))
		}
		out = append(out, entry)
	}
	sort.Strings(out)
	return out
}

func normalizeSetCookieHeaders(vals []string) []string {
	out := make([]string, 0, len(vals))
	for _, raw := range vals {
		parts := strings.Split(raw, ";")
		if len(parts) == 0 {
			continue
		}
		// Extract cookie name ONLY (redact random token value!).
		nameVal := strings.TrimSpace(parts[0])
		cookieName := nameVal
		if eq := strings.IndexByte(nameVal, '='); eq >= 0 {
			cookieName = strings.TrimSpace(nameVal[:eq])
		}
		attrs := make([]string, 0, len(parts)-1)
		for _, attr := range parts[1:] {
			trimmed := strings.TrimSpace(attr)
			if trimmed == "" {
				continue
			}
			kv := strings.SplitN(trimmed, "=", 2)
			key := strings.ToLower(strings.TrimSpace(kv[0]))
			switch key {
			case "httponly", "secure":
				attrs = append(attrs, key)
			case "path", "samesite", "domain", "max-age":
				val := ""
				if len(kv) == 2 {
					val = strings.TrimSpace(kv[1])
					if key == "samesite" || key == "domain" {
						val = strings.ToLower(val)
					}
				}
				attrs = append(attrs, key+"="+val)
			}
		}
		sort.Strings(attrs)
		sig := cookieName + "=<REDACTED>"
		if len(attrs) > 0 {
			sig += "; " + strings.Join(attrs, "; ")
		}
		out = append(out, sig)
	}
	sort.Strings(out)
	return out
}

func normalizePlainHeaders(vals []string) []string {
	out := make([]string, 0, len(vals))
	for _, v := range vals {
		out = append(out, strings.TrimSpace(v))
	}
	sort.Strings(out)
	return out
}

func isSensitiveHeader(lower string) bool {
	return lower == "authorization" || lower == "cookie" || lower == "set-cookie" || lower == "proxy-authorization"
}

func compareBodies(bodyA, bodyB []byte, ignoreFields map[string]struct{}) []string {
	trimA := bytes.TrimSpace(bodyA)
	trimB := bytes.TrimSpace(bodyB)
	if len(trimA) == 0 && len(trimB) == 0 {
		return nil
	}

	valA, okA := parseJSONWithNumbers(trimA)
	valB, okB := parseJSONWithNumbers(trimB)
	if okA && okB {
		var diffs []string
		diffJSON("$", valA, valB, ignoreFields, &diffs)
		return diffs
	}

	strA := string(trimA)
	strB := string(trimB)
	if strA != strB {
		return []string{fmt.Sprintf("body mismatch (non-JSON): A=%q B=%q", truncate(strA, 200), truncate(strB, 200))}
	}
	return nil
}

func parseJSONWithNumbers(raw []byte) (any, bool) {
	if len(raw) == 0 {
		return nil, false
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var val any
	if err := dec.Decode(&val); err != nil {
		return nil, false
	}
	var trailing any
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		return nil, false
	}
	return val, true
}

func diffJSON(path string, a, b any, ignoreFields map[string]struct{}, diffs *[]string) {
	if a == nil && b == nil {
		return
	}
	if a == nil || b == nil {
		*diffs = append(*diffs, fmt.Sprintf("%s: A=%s B=%s", path, formatJSONVal(a), formatJSONVal(b)))
		return
	}

	switch va := a.(type) {
	case map[string]any:
		vb, ok := b.(map[string]any)
		if !ok {
			*diffs = append(*diffs, fmt.Sprintf("%s: type mismatch A=object B=%T", path, b))
			return
		}
		keySet := make(map[string]struct{}, len(va)+len(vb))
		for k := range va {
			if _, ignored := ignoreFields[k]; !ignored {
				keySet[k] = struct{}{}
			}
		}
		for k := range vb {
			if _, ignored := ignoreFields[k]; !ignored {
				keySet[k] = struct{}{}
			}
		}
		keys := make([]string, 0, len(keySet))
		for k := range keySet {
			keys = append(keys, k)
		}
		sort.Strings(keys)

		for _, k := range keys {
			childPath := path + "." + k
			childA, hasA := va[k]
			childB, hasB := vb[k]
			if hasA && !hasB {
				*diffs = append(*diffs, fmt.Sprintf("%s: present in A (%s), missing in B", childPath, formatJSONVal(childA)))
				continue
			}
			if !hasA && hasB {
				*diffs = append(*diffs, fmt.Sprintf("%s: missing in A, present in B (%s)", childPath, formatJSONVal(childB)))
				continue
			}
			diffJSON(childPath, childA, childB, ignoreFields, diffs)
		}

	case []any:
		vb, ok := b.([]any)
		if !ok {
			*diffs = append(*diffs, fmt.Sprintf("%s: type mismatch A=array B=%T", path, b))
			return
		}
		if len(va) != len(vb) {
			*diffs = append(*diffs, fmt.Sprintf("%s: array length mismatch A=%d B=%d", path, len(va), len(vb)))
		}
		minLen := len(va)
		if len(vb) < minLen {
			minLen = len(vb)
		}
		for i := range minLen {
			diffJSON(fmt.Sprintf("%s[%d]", path, i), va[i], vb[i], ignoreFields, diffs)
		}

	case json.Number:
		vb, ok := b.(json.Number)
		if !ok {
			*diffs = append(*diffs, fmt.Sprintf("%s: type mismatch A=number B=%T", path, b))
			return
		}
		if !numbersEqual(va, vb) {
			*diffs = append(*diffs, fmt.Sprintf("%s: number mismatch A=%s B=%s", path, va.String(), vb.String()))
		}

	case string:
		vb, ok := b.(string)
		if !ok {
			*diffs = append(*diffs, fmt.Sprintf("%s: type mismatch A=string B=%T", path, b))
			return
		}
		if va != vb {
			*diffs = append(*diffs, fmt.Sprintf("%s: string mismatch A=%q B=%q", path, va, vb))
		}

	case bool:
		vb, ok := b.(bool)
		if !ok {
			*diffs = append(*diffs, fmt.Sprintf("%s: type mismatch A=bool B=%T", path, b))
			return
		}
		if va != vb {
			*diffs = append(*diffs, fmt.Sprintf("%s: bool mismatch A=%t B=%t", path, va, vb))
		}

	default:
		if fmt.Sprintf("%v", a) != fmt.Sprintf("%v", b) {
			*diffs = append(*diffs, fmt.Sprintf("%s: value mismatch A=%v B=%v", path, a, b))
		}
	}
}

func numbersEqual(a, b json.Number) bool {
	if a.String() == b.String() {
		return true
	}
	ra, okA := new(big.Rat).SetString(a.String())
	rb, okB := new(big.Rat).SetString(b.String())
	if !okA || !okB {
		return false
	}
	return ra.Cmp(rb) == 0
}

func formatJSONVal(v any) string {
	if v == nil {
		return "null"
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprintf("%v", v)
	}
	return truncate(string(raw), 120)
}

func parseHeaderFlags(items []string) (map[string]string, error) {
	out := make(map[string]string, len(items))
	for _, item := range items {
		k, v, ok := strings.Cut(item, ":")
		if !ok || strings.TrimSpace(k) == "" {
			return nil, fmt.Errorf("invalid header %q: expected 'Key: Value'", item)
		}
		out[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	return out, nil
}

func mergeIgnoreSet(defaults, extras []string) map[string]struct{} {
	set := make(map[string]struct{}, len(defaults)+len(extras))
	for _, k := range defaults {
		if trimmed := strings.TrimSpace(k); trimmed != "" {
			set[trimmed] = struct{}{}
		}
	}
	for _, k := range extras {
		if trimmed := strings.TrimSpace(k); trimmed != "" {
			set[trimmed] = struct{}{}
		}
	}
	return set
}

func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func joinURL(base, path string) string {
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return path
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return strings.TrimRight(base, "/") + path
}

func stringSlicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
