package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"api-get/internal/credentials"
)

// openCodeGoHTTPClient records the outgoing request and returns a canned response.
type openCodeGoHTTPClient struct {
	request *http.Request
	resp    *http.Response
	err     error
	calls   int
}

func (m *openCodeGoHTTPClient) Do(req *http.Request) (*http.Response, error) {
	m.calls++
	m.request = req
	if m.err != nil {
		return nil, m.err
	}
	return m.resp, nil
}

func (m *openCodeGoHTTPClient) Fetch(string) ([]byte, error) {
	panic("Fetch should not be called by opencode-go")
}

func openCodeGoTestResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

// openCodeGoFullBody mirrors the documented shape of the (undocumented)
// endpoint, including extra fields a tolerant decoder must ignore.
const openCodeGoFullBody = `{
	"usage": {
		"rolling": {"status": "ok", "percent": 19.5, "resetsAt": "2026-12-12T07:00:00Z", "limit": 12},
		"weekly":  {"status": "ok", "percent": 29.7, "resetsAt": "2026-12-16T00:00:00Z"},
		"monthly": {"status": "ok", "percent": 25, "resetsAt": "2026-12-31T00:00:00Z"}
	},
	"planType": "go_plus"
}`

func TestOpenCodeGo_RollingWindow_SendsAuthenticatedRequest(t *testing.T) {
	mock := &openCodeGoHTTPClient{resp: openCodeGoTestResponse(http.StatusOK, openCodeGoFullBody)}

	got, err := OpenCodeGo([]string{"--rolling5h"}, "test-go-key", mock)
	if err != nil {
		t.Fatalf("OpenCodeGo() error = %v", err)
	}
	if got != "19.5" {
		t.Fatalf("OpenCodeGo() = %q, want %q", got, "19.5")
	}
	if mock.calls != 1 || mock.request == nil {
		t.Fatalf("expected exactly one HTTP request, got %d", mock.calls)
	}
	if mock.request.Method != http.MethodGet {
		t.Errorf("request method = %q, want %q", mock.request.Method, http.MethodGet)
	}
	if mock.request.URL.String() != "https://opencode.ai/zen/go/v1/usage" {
		t.Errorf("request URL = %q, want the Go usage endpoint", mock.request.URL)
	}
	if strings.Contains(mock.request.URL.String(), "test-go-key") {
		t.Errorf("request URL contains the API key: %q", mock.request.URL)
	}
	if got := mock.request.Header.Get("Authorization"); got != "Bearer test-go-key" {
		t.Errorf("Authorization = %q, want Bearer token", got)
	}
	if got := mock.request.Header.Get("Accept"); got != "application/json" {
		t.Errorf("Accept = %q, want application/json", got)
	}
	if got := mock.request.Header.Get("User-Agent"); got != "api-get" {
		t.Errorf("User-Agent = %q, want api-get", got)
	}
}

func TestOpenCodeGo_SelectsRequestedWindow(t *testing.T) {
	for _, tc := range []struct {
		flag string
		want string
	}{
		{flag: "--rolling5h", want: "19.5"},
		{flag: "--weekly", want: "29.7"},
		{flag: "--monthly", want: "25"},
	} {
		t.Run(tc.flag, func(t *testing.T) {
			mock := &openCodeGoHTTPClient{resp: openCodeGoTestResponse(http.StatusOK, openCodeGoFullBody)}
			got, err := OpenCodeGo([]string{tc.flag}, "test-go-key", mock)
			if err != nil {
				t.Fatalf("OpenCodeGo() error = %v", err)
			}
			if got != tc.want {
				t.Errorf("OpenCodeGo(%s) = %q, want %q", tc.flag, got, tc.want)
			}
		})
	}
}

func TestOpenCodeGo_FieldReset_ReturnsResetTime(t *testing.T) {
	mock := &openCodeGoHTTPClient{resp: openCodeGoTestResponse(http.StatusOK, openCodeGoFullBody)}

	got, err := OpenCodeGo([]string{"--weekly", "--field", "reset"}, "test-go-key", mock)
	if err != nil {
		t.Fatalf("OpenCodeGo() error = %v", err)
	}
	if got != "2026-12-16T00:00:00Z" {
		t.Errorf("OpenCodeGo() = %q, want the weekly reset timestamp", got)
	}
}

func TestOpenCodeGo_FieldStatus_ReturnsStatus(t *testing.T) {
	mock := &openCodeGoHTTPClient{resp: openCodeGoTestResponse(http.StatusOK, openCodeGoFullBody)}

	got, err := OpenCodeGo([]string{"--monthly", "--field", "status"}, "test-go-key", mock)
	if err != nil {
		t.Fatalf("OpenCodeGo() error = %v", err)
	}
	if got != "ok" {
		t.Errorf("OpenCodeGo() = %q, want %q", got, "ok")
	}
}

func TestOpenCodeGo_JSON_ReturnsAllWindows(t *testing.T) {
	mock := &openCodeGoHTTPClient{resp: openCodeGoTestResponse(http.StatusOK, openCodeGoFullBody)}

	got, err := OpenCodeGo([]string{"--json"}, "test-go-key", mock)
	if err != nil {
		t.Fatalf("OpenCodeGo() error = %v", err)
	}
	want := `{"usage":{"rolling":{"status":"ok","percent":19.5,"resetsAt":"2026-12-12T07:00:00Z"},` +
		`"weekly":{"status":"ok","percent":29.7,"resetsAt":"2026-12-16T00:00:00Z"},` +
		`"monthly":{"status":"ok","percent":25,"resetsAt":"2026-12-31T00:00:00Z"}}}`
	if got != want {
		t.Errorf("OpenCodeGo(--json) =\n%s\nwant\n%s", got, want)
	}
}

func TestOpenCodeGo_JSON_OmitsWindowsTheResponseOmits(t *testing.T) {
	mock := &openCodeGoHTTPClient{resp: openCodeGoTestResponse(http.StatusOK,
		`{"usage":{"weekly":{"percent":29.7}}}`)}

	got, err := OpenCodeGo([]string{"--json"}, "test-go-key", mock)
	if err != nil {
		t.Fatalf("OpenCodeGo() error = %v", err)
	}
	if want := `{"usage":{"weekly":{"percent":29.7}}}`; got != want {
		t.Errorf("OpenCodeGo(--json) = %q, want %q", got, want)
	}
}

func TestOpenCodeGo_MissingKey_DoesNotRequest(t *testing.T) {
	mock := &openCodeGoHTTPClient{}
	_, err := OpenCodeGo([]string{"--rolling5h"}, "   ", mock)
	if err == nil || !strings.Contains(err.Error(), "OPENCODE_GO_API_KEY") {
		t.Errorf("error = %v, want missing-key guidance", err)
	}
	if mock.calls != 0 {
		t.Errorf("expected no HTTP request without a key, got %d", mock.calls)
	}
}

func TestOpenCodeGo_RejectsInvalidFlagCombinations(t *testing.T) {
	for name, args := range map[string][]string{
		"none":             {},
		"two windows":      {"--weekly", "--monthly"},
		"all three":        {"--rolling5h", "--weekly", "--monthly"},
		"positional arg":   {"--weekly", "extra"},
		"json plus window": {"--json", "--weekly"},
		"json plus field":  {"--json", "--field", "reset"},
		"unknown field":    {"--weekly", "--field", "cookies"},
		"unknown flag":     {"--bogus"},
	} {
		t.Run(name, func(t *testing.T) {
			mock := &openCodeGoHTTPClient{}
			if _, err := OpenCodeGo(args, "test-go-key", mock); err == nil {
				t.Fatalf("OpenCodeGo(%v) expected a usage error", args)
			}
			if mock.calls != 0 {
				t.Errorf("OpenCodeGo(%v) requested the API before validating flags", args)
			}
		})
	}
}

func TestOpenCodeGo_Unauthorized_DoesNotLeakKeyOrBody(t *testing.T) {
	mock := &openCodeGoHTTPClient{resp: openCodeGoTestResponse(http.StatusUnauthorized,
		`{"type":"error","error":{"type":"AuthError","message":"private response detail"}}`)}

	_, err := OpenCodeGo([]string{"--weekly"}, "test-go-key", mock)
	if err == nil {
		t.Fatal("expected an error for HTTP 401")
	}
	message := err.Error()
	if !strings.Contains(message, "rejected") || !strings.Contains(message, "401") {
		t.Errorf("error = %v, want a rejected-key message mentioning 401", err)
	}
	if strings.Contains(message, "test-go-key") || strings.Contains(message, "private response detail") {
		t.Errorf("error leaked the key or the response body: %v", err)
	}
}

func TestOpenCodeGo_Forbidden_ReportsMissingSubscription(t *testing.T) {
	mock := &openCodeGoHTTPClient{resp: openCodeGoTestResponse(http.StatusForbidden,
		`{"type":"error","error":{"type":"EntitlementError"}}`)}

	_, err := OpenCodeGo([]string{"--weekly"}, "test-go-key", mock)
	if err == nil {
		t.Fatal("expected an error for HTTP 403")
	}
	if !strings.Contains(err.Error(), "subscription") || !strings.Contains(err.Error(), "403") {
		t.Errorf("error = %v, want a subscription message mentioning 403", err)
	}
	if strings.Contains(err.Error(), "test-go-key") {
		t.Errorf("error leaked the key: %v", err)
	}
}

func TestOpenCodeGo_UpstreamError_ReportsStatus(t *testing.T) {
	for _, status := range []int{http.StatusTooManyRequests, http.StatusInternalServerError, http.StatusBadGateway} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			mock := &openCodeGoHTTPClient{resp: openCodeGoTestResponse(status,
				`{"error":"private response detail"}`)}
			_, err := OpenCodeGo([]string{"--weekly"}, "test-go-key", mock)
			if err == nil {
				t.Fatalf("expected an error for HTTP %d", status)
			}
			if want := fmt.Sprintf("HTTP %d", status); !strings.Contains(err.Error(), want) {
				t.Errorf("error = %v, want it to mention %s", err, want)
			}
			if strings.Contains(err.Error(), "private response detail") {
				t.Errorf("error leaked the response body: %v", err)
			}
		})
	}
}

func TestOpenCodeGo_TransportError_IsReportedWithoutKey(t *testing.T) {
	for name, transportErr := range map[string]error{
		"connection refused": errors.New("dial tcp: connection refused"),
		"timeout":            context.DeadlineExceeded,
	} {
		t.Run(name, func(t *testing.T) {
			mock := &openCodeGoHTTPClient{err: transportErr}

			_, err := OpenCodeGo([]string{"--weekly"}, "test-go-key", mock)
			if err == nil {
				t.Fatal("expected an error for a transport failure")
			}
			if !strings.Contains(err.Error(), "failed to fetch") {
				t.Errorf("error = %v, want a fetch failure message", err)
			}
			if strings.Contains(err.Error(), "test-go-key") {
				t.Errorf("error leaked the key: %v", err)
			}
			if mock.calls != 1 {
				t.Errorf("calls = %d, want 1", mock.calls)
			}
		})
	}
}

func TestOpenCodeGo_EmptyResponse_ReturnsError(t *testing.T) {
	for name, mock := range map[string]*openCodeGoHTTPClient{
		"nil response": {resp: nil},
		"nil body":     {resp: &http.Response{StatusCode: http.StatusOK}},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := OpenCodeGo([]string{"--weekly"}, "test-go-key", mock); err == nil {
				t.Error("expected an error for an empty response")
			}
		})
	}
}

func TestOpenCodeGo_MalformedResponse_ReturnsError(t *testing.T) {
	for name, body := range map[string]string{
		"not json":            `not json`,
		"empty object":        `{}`,
		"empty usage":         `{"usage":{}}`,
		"usage is not object": `{"usage":"ok"}`,
		"percent is string":   `{"usage":{"weekly":{"percent":"12"}}}`,
		"negative percent":    `{"usage":{"weekly":{"percent":-1}}}`,
		"percent over 100":    `{"usage":{"weekly":{"percent":100.5}}}`,
	} {
		t.Run(name, func(t *testing.T) {
			mock := &openCodeGoHTTPClient{resp: openCodeGoTestResponse(http.StatusOK, body)}
			if _, err := OpenCodeGo([]string{"--weekly"}, "test-go-key", mock); err == nil {
				t.Errorf("OpenCodeGo() with body %q expected an error", body)
			}
		})
	}
}

func TestOpenCodeGo_MissingRequestedWindow_ReturnsError(t *testing.T) {
	mock := &openCodeGoHTTPClient{resp: openCodeGoTestResponse(http.StatusOK,
		`{"usage":{"monthly":{"percent":25}}}`)}

	_, err := OpenCodeGo([]string{"--weekly"}, "test-go-key", mock)
	if err == nil || !strings.Contains(err.Error(), "weekly") {
		t.Errorf("error = %v, want a missing-weekly-window message", err)
	}
}

func TestOpenCodeGo_MissingRequestedField_ReturnsError(t *testing.T) {
	for name, tc := range map[string]struct {
		args []string
		body string
	}{
		"percent": {args: []string{"--weekly"}, body: `{"usage":{"weekly":{"status":"ok"}}}`},
		"reset":   {args: []string{"--weekly", "--field", "reset"}, body: `{"usage":{"weekly":{"percent":12}}}`},
		"status":  {args: []string{"--weekly", "--field", "status"}, body: `{"usage":{"weekly":{"percent":12,"resetsAt":"2026-12-16T00:00:00Z"}}}`},
	} {
		t.Run(name, func(t *testing.T) {
			mock := &openCodeGoHTTPClient{resp: openCodeGoTestResponse(http.StatusOK, tc.body)}
			if _, err := OpenCodeGo(tc.args, "test-go-key", mock); err == nil {
				t.Errorf("OpenCodeGo(%v) expected an error for a missing %s", tc.args, name)
			}
		})
	}
}

func TestOpenCodeGo_InvalidResetTime_ReturnsError(t *testing.T) {
	mock := &openCodeGoHTTPClient{resp: openCodeGoTestResponse(http.StatusOK,
		`{"usage":{"weekly":{"percent":12,"resetsAt":"tomorrow"}}}`)}

	_, err := OpenCodeGo([]string{"--weekly", "--field", "reset"}, "test-go-key", mock)
	if err == nil || !strings.Contains(err.Error(), "reset time") {
		t.Errorf("error = %v, want an invalid reset time message", err)
	}
}

func TestOpenCodeGo_OversizedResponse_ReturnsError(t *testing.T) {
	body := `{"usage":{"weekly":{"percent":1}}}` + strings.Repeat(" ", maxOpenCodeGoResponseBytes)
	mock := &openCodeGoHTTPClient{resp: openCodeGoTestResponse(http.StatusOK, body)}

	_, err := OpenCodeGo([]string{"--weekly"}, "test-go-key", mock)
	if err == nil || !strings.Contains(err.Error(), "too large") {
		t.Errorf("error = %v, want an oversized response error", err)
	}
}

func TestRunOpenCodeGo_DedicatedEnvKeyWinsAndPrintsBareValue(t *testing.T) {
	useCredentials(t, "[opencode-go]\napi_key = \"file-go-key\"\n", map[string]string{
		credentials.OpenCodeGoAPIKeyEnv: "dedicated-go-key",
		credentials.OpenCodeAPIKeyEnv:   "shared-opencode-key",
	})

	mock := &openCodeGoHTTPClient{resp: openCodeGoTestResponse(http.StatusOK,
		`{"usage":{"monthly":{"percent":25,"resetsAt":"2026-12-31T00:00:00Z"}}}`)}
	original := defaultClient
	defaultClient = mock
	defer func() { defaultClient = original }()

	var runErr error
	stdout, stderr := captureOutput(func() {
		runErr = RunOpenCodeGo([]string{"--monthly"})
	})
	if runErr != nil {
		t.Fatalf("RunOpenCodeGo() error = %v", runErr)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
	if stdout != "25" {
		t.Errorf("stdout = %q, want %q", stdout, "25")
	}
	if strings.ContainsAny(stdout, "\r\n") {
		t.Errorf("stdout contains a newline: %q", stdout)
	}
	if got := mock.request.Header.Get("Authorization"); got != "Bearer dedicated-go-key" {
		t.Errorf("Authorization = %q, want the dedicated OpenCode Go key", got)
	}
}

func TestRunOpenCodeGo_FallsBackToOpenCodeAPIKey(t *testing.T) {
	useCredentials(t, "[opencode-go]\napi_key = \"file-go-key\"\n", map[string]string{
		credentials.OpenCodeGoAPIKeyEnv: "",
		credentials.OpenCodeAPIKeyEnv:   "shared-opencode-key",
	})

	mock := &openCodeGoHTTPClient{resp: openCodeGoTestResponse(http.StatusOK,
		`{"usage":{"weekly":{"percent":29.7}}}`)}
	original := defaultClient
	defaultClient = mock
	defer func() { defaultClient = original }()

	var runErr error
	stdout, _ := captureOutput(func() {
		runErr = RunOpenCodeGo([]string{"--weekly"})
	})
	if runErr != nil {
		t.Fatalf("RunOpenCodeGo() error = %v", runErr)
	}
	if stdout != "29.7" {
		t.Errorf("stdout = %q, want %q", stdout, "29.7")
	}
	if got := mock.request.Header.Get("Authorization"); got != "Bearer shared-opencode-key" {
		t.Errorf("Authorization = %q, want the OPENCODE_API_KEY fallback", got)
	}
}

func TestRunOpenCodeGo_ConfigFileKeyIsUsed(t *testing.T) {
	useCredentials(t, "# OpenCode Go quota key\n[opencode-go]\napi_key = \"file-go-key\"\n", nil)

	mock := &openCodeGoHTTPClient{resp: openCodeGoTestResponse(http.StatusOK,
		`{"usage":{"weekly":{"percent":29.7}}}`)}
	original := defaultClient
	defaultClient = mock
	defer func() { defaultClient = original }()

	var runErr error
	stdout, _ := captureOutput(func() {
		runErr = RunOpenCodeGo([]string{"--weekly"})
	})
	if runErr != nil {
		t.Fatalf("RunOpenCodeGo() error = %v", runErr)
	}
	if stdout != "29.7" {
		t.Errorf("stdout = %q, want %q", stdout, "29.7")
	}
	if got := mock.request.Header.Get("Authorization"); got != "Bearer file-go-key" {
		t.Errorf("Authorization = %q, want the config-file key", got)
	}
}

func TestRunOpenCodeGo_MissingKey_ReportsSourcesAndConfigPath(t *testing.T) {
	configPath := useCredentials(t, "", map[string]string{
		credentials.OpenCodeGoAPIKeyEnv: "",
		credentials.OpenCodeAPIKeyEnv:   "",
	})

	mock := &openCodeGoHTTPClient{}
	original := defaultClient
	defaultClient = mock
	defer func() { defaultClient = original }()

	err := RunOpenCodeGo([]string{"--weekly"})
	if err == nil {
		t.Fatal("expected an error without a key")
	}
	for _, want := range []string{
		credentials.OpenCodeGoAPIKeyEnv,
		credentials.OpenCodeAPIKeyEnv,
		"[opencode-go]",
		configPath,
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error = %v, want it to mention %s", err, want)
		}
	}
	if mock.calls != 0 {
		t.Errorf("expected no HTTP request without a key, got %d", mock.calls)
	}
}

func TestRunOpenCodeGo_ErrorPropagatesWithoutOutput(t *testing.T) {
	useCredentials(t, "", map[string]string{credentials.OpenCodeGoAPIKeyEnv: "env-go-key"})

	mock := &openCodeGoHTTPClient{resp: openCodeGoTestResponse(http.StatusForbidden, `{"error":{"type":"EntitlementError"}}`)}
	original := defaultClient
	defaultClient = mock
	defer func() { defaultClient = original }()

	var runErr error
	stdout, stderr := captureOutput(func() {
		runErr = RunOpenCodeGo([]string{"--weekly"})
	})
	if runErr == nil {
		t.Fatal("expected an error for HTTP 403")
	}
	if stdout != "" || stderr != "" {
		t.Errorf("stdout = %q, stderr = %q, want both empty", stdout, stderr)
	}
}
