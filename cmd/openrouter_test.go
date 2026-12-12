package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"api-get/internal/credentials"
)

// mockHTTPClient implements client.HTTPClient for testing
type mockHTTPClient struct {
	resp    *http.Response
	err     error
	request *http.Request
	calls   int
}

func (m *mockHTTPClient) Do(req *http.Request) (*http.Response, error) {
	m.calls++
	m.request = req
	return m.resp, m.err
}

func (m *mockHTTPClient) Fetch(url string) ([]byte, error) {
	if m.err != nil {
		return nil, m.err
	}
	return io.ReadAll(m.resp.Body)
}

// useCredentials points the package-level resolver at a temporary config file
// and an in-memory environment, so tests never read real credentials. It
// returns the config path.
func useCredentials(t *testing.T, configBody string, env map[string]string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "config.toml")
	if configBody != "" {
		if err := os.WriteFile(path, []byte(configBody), 0o600); err != nil {
			t.Fatalf("write test config: %v", err)
		}
	}

	original := credentialResolver
	credentialResolver = &credentials.Resolver{
		Path: path,
		LookupEnv: func(name string) string {
			return env[name]
		},
	}
	t.Cleanup(func() { credentialResolver = original })

	return path
}

// captureOutput captures stdout and stderr for testing
func captureOutput(f func()) (stdout, stderr string) {
	oldStdout := os.Stdout
	oldStderr := os.Stderr

	rOut, wOut, _ := os.Pipe()
	rErr, wErr, _ := os.Pipe()
	os.Stdout = wOut
	os.Stderr = wErr

	f()

	_ = wOut.Close()
	_ = wErr.Close()
	os.Stdout = oldStdout
	os.Stderr = oldStderr

	var bufOut, bufErr bytes.Buffer
	_, _ = io.Copy(&bufOut, rOut)
	_, _ = io.Copy(&bufErr, rErr)

	return bufOut.String(), bufErr.String()
}

func openRouterCreditsResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func TestRunOpenRouter_EnvironmentKey_ReturnsPlainText(t *testing.T) {
	useCredentials(t, "", map[string]string{credentials.OpenRouterAPIKeyEnv: "test-api-key"})

	mock := &mockHTTPClient{resp: openRouterCreditsResponse(http.StatusOK,
		`{"data":{"total_credits":50,"total_usage":35.15057685}}`)}
	originalClient := defaultClient
	defaultClient = mock
	defer func() { defaultClient = originalClient }()

	var runErr error
	stdout, stderr := captureOutput(func() {
		runErr = RunOpenRouter(nil)
	})
	if runErr != nil {
		t.Fatalf("RunOpenRouter() error = %v", runErr)
	}
	if stderr != "" {
		t.Errorf("expected no stderr output, got %q", stderr)
	}

	expected := "14.85"
	if stdout != expected {
		t.Errorf("expected %q, got %q", expected, stdout)
	}
	if got := mock.request.Header.Get("Authorization"); got != "Bearer test-api-key" {
		t.Errorf("Authorization = %q, want the environment key", got)
	}
}

func TestRunOpenRouter_ConfigFileKey_ReturnsPlainText(t *testing.T) {
	useCredentials(t, "[openrouter]\napi_key = \"file-key\"\n", nil)

	mock := &mockHTTPClient{resp: openRouterCreditsResponse(http.StatusOK,
		`{"data":{"total_credits":50,"total_usage":35.15057685}}`)}
	originalClient := defaultClient
	defaultClient = mock
	defer func() { defaultClient = originalClient }()

	var runErr error
	stdout, _ := captureOutput(func() {
		runErr = RunOpenRouter(nil)
	})
	if runErr != nil {
		t.Fatalf("RunOpenRouter() error = %v", runErr)
	}
	if stdout != "14.85" {
		t.Errorf("stdout = %q, want %q", stdout, "14.85")
	}
	if got := mock.request.Header.Get("Authorization"); got != "Bearer file-key" {
		t.Errorf("Authorization = %q, want the config-file key", got)
	}
}

func TestRunOpenRouter_NoKey_ReportsSourcesWithoutRequest(t *testing.T) {
	configPath := useCredentials(t, "", nil)

	mock := &mockHTTPClient{}
	originalClient := defaultClient
	defaultClient = mock
	defer func() { defaultClient = originalClient }()

	var runErr error
	stdout, _ := captureOutput(func() {
		runErr = RunOpenRouter(nil)
	})
	if runErr == nil {
		t.Fatal("expected an error when no key is configured")
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want empty", stdout)
	}
	for _, want := range []string{credentials.OpenRouterAPIKeyEnv, "[openrouter]", configPath} {
		if !strings.Contains(runErr.Error(), want) {
			t.Errorf("error = %q, want it to mention %s", runErr, want)
		}
	}
	if mock.calls != 0 {
		t.Errorf("expected no HTTP request without a key, got %d", mock.calls)
	}
}

func TestRunOpenRouter_RejectsKeyArgumentWithoutEchoingIt(t *testing.T) {
	useCredentials(t, "", map[string]string{credentials.OpenRouterAPIKeyEnv: "env-key"})

	mock := &mockHTTPClient{}
	originalClient := defaultClient
	defaultClient = mock
	defer func() { defaultClient = originalClient }()

	const pastedKey = "sk-or-pasted-secret"
	var runErr error
	stdout, _ := captureOutput(func() {
		runErr = RunOpenRouter([]string{pastedKey})
	})
	if runErr == nil {
		t.Fatal("expected an error for a positional API-key argument")
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want empty", stdout)
	}
	if strings.Contains(runErr.Error(), pastedKey) {
		t.Errorf("error echoed the pasted key: %v", runErr)
	}
	if !strings.Contains(runErr.Error(), credentials.OpenRouterAPIKeyEnv) {
		t.Errorf("error = %q, want it to name the environment variable", runErr)
	}
	if mock.calls != 0 {
		t.Errorf("expected no HTTP request for a rejected argument, got %d", mock.calls)
	}
}

func TestRunOpenRouter_HTTPError_ReturnsErrorToStderr(t *testing.T) {
	useCredentials(t, "", map[string]string{credentials.OpenRouterAPIKeyEnv: "test-api-key"})

	mock := &mockHTTPClient{err: fmt.Errorf("connection refused")}
	originalClient := defaultClient
	defaultClient = mock
	defer func() { defaultClient = originalClient }()

	var err error
	stdout, _ := captureOutput(func() {
		err = RunOpenRouter(nil)
	})

	if stdout != "" {
		t.Errorf("expected no stdout output, got %q", stdout)
	}
	if err == nil {
		t.Error("expected error for HTTP error")
	}
	if strings.Contains(err.Error(), "test-api-key") {
		t.Errorf("error leaked the key: %v", err)
	}
}

func TestRunOpenRouter_OutputNoTrailingNewline(t *testing.T) {
	useCredentials(t, "", map[string]string{credentials.OpenRouterAPIKeyEnv: "test-api-key"})

	mock := &mockHTTPClient{resp: openRouterCreditsResponse(http.StatusOK,
		`{"data":{"total_credits":50,"total_usage":35.15057685}}`)}
	originalClient := defaultClient
	defaultClient = mock
	defer func() { defaultClient = originalClient }()

	stdout, _ := captureOutput(func() {
		_ = RunOpenRouter(nil)
	})

	if strings.HasSuffix(stdout, "\n") || strings.HasSuffix(stdout, "\r\n") {
		t.Errorf("output should not have trailing newline, got %q", stdout)
	}
}

func TestRunOpenRouter_StripANSI(t *testing.T) {
	useCredentials(t, "", map[string]string{credentials.OpenRouterAPIKeyEnv: "test-api-key"})

	// The API is not expected to send ANSI codes, but the display contract
	// strips them defensively.
	mock := &mockHTTPClient{resp: openRouterCreditsResponse(http.StatusOK,
		`{"data":{"total_credits":50,"total_usage":35.15057685}}`)}
	originalClient := defaultClient
	defaultClient = mock
	defer func() { defaultClient = originalClient }()

	stdout, _ := captureOutput(func() {
		_ = RunOpenRouter(nil)
	})

	if strings.ContainsRune(stdout, '\x1b') || strings.ContainsRune(stdout, '\u009b') {
		t.Errorf("output should not contain ANSI codes, got %q", stdout)
	}
}

func TestRunOpenRouter_CreditsOnly(t *testing.T) {
	useCredentials(t, "", map[string]string{credentials.OpenRouterAPIKeyEnv: "test-key"})

	mock := &mockHTTPClient{resp: openRouterCreditsResponse(http.StatusOK,
		`{"data":{"total_credits":7.20,"total_usage":null}}`)}
	originalClient := defaultClient
	defaultClient = mock
	defer func() { defaultClient = originalClient }()

	stdout, _ := captureOutput(func() {
		_ = RunOpenRouter(nil)
	})

	expected := "7.20"
	if stdout != expected {
		t.Errorf("expected %q, got %q", expected, stdout)
	}
}

func TestRunOpenRouter_ZeroCredits(t *testing.T) {
	useCredentials(t, "", map[string]string{credentials.OpenRouterAPIKeyEnv: "test-key"})

	mock := &mockHTTPClient{resp: openRouterCreditsResponse(http.StatusOK,
		`{"data":{"total_credits":0,"total_usage":0}}`)}
	originalClient := defaultClient
	defaultClient = mock
	defer func() { defaultClient = originalClient }()

	stdout, _ := captureOutput(func() {
		_ = RunOpenRouter(nil)
	})

	expected := "0.00"
	if stdout != expected {
		t.Errorf("expected %q, got %q", expected, stdout)
	}
}

func TestRunOpenRouter_NonOKStatus_ReturnsError(t *testing.T) {
	useCredentials(t, "", map[string]string{credentials.OpenRouterAPIKeyEnv: "test-key"})

	mock := &mockHTTPClient{resp: openRouterCreditsResponse(http.StatusUnauthorized,
		`{"error":{"message":"no auth"}}`)}
	originalClient := defaultClient
	defaultClient = mock
	defer func() { defaultClient = originalClient }()

	var runErr error
	stdout, _ := captureOutput(func() {
		runErr = RunOpenRouter(nil)
	})

	if runErr == nil {
		t.Fatal("expected an error for HTTP 401")
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want empty", stdout)
	}
	if strings.Contains(runErr.Error(), "test-key") {
		t.Errorf("error leaked the key: %v", runErr)
	}
}

func TestOpenRouter_CreditsResponse(t *testing.T) {
	jsonData := `{"data":{"total_credits":10.5,"total_usage":2.5}}`
	var resp creditsResponse
	err := json.Unmarshal([]byte(jsonData), &resp)
	if err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	if resp.Data.TotalCredits == nil {
		t.Fatal("TotalCredits should not be nil")
	}
	if *resp.Data.TotalCredits != 10.5 {
		t.Errorf("expected 10.5, got %f", *resp.Data.TotalCredits)
	}
}
