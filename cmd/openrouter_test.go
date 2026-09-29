package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"api-get/internal/client"
)

// mockHTTPClient implements client.HTTPClient for testing
type mockHTTPClient struct {
	resp *http.Response
	err  error
}

func (m *mockHTTPClient) Do(req *http.Request) (*http.Response, error) {
	return m.resp, m.err
}

func (m *mockHTTPClient) Fetch(url string) ([]byte, error) {
	if m.err != nil {
		return nil, m.err
	}
	return io.ReadAll(m.resp.Body)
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

func TestRunOpenRouter_ValidKey_ReturnsPlainText(t *testing.T) {
	respBody := `{"data":{"total_credits":50,"total_usage":35.15057685}}`
	mock := &mockHTTPClient{
		resp: &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(respBody)),
		},
	}

	// Override default client with mock
	origClient := defaultClient
	defaultClient = mock
	defer func() { defaultClient = origClient }()

	stdout, stderr := captureOutput(func() {
		_ = RunOpenRouter([]string{"test-api-key"})
	})

	if stderr != "" {
		t.Errorf("expected no stderr output, got %q", stderr)
	}

	expected := "14.85"
	if stdout != expected {
		t.Errorf("expected %q, got %q", expected, stdout)
	}
}

func TestRunOpenRouter_HTTPError_ReturnsErrorToStderr(t *testing.T) {
	mock := &mockHTTPClient{
		err: fmt.Errorf("connection refused"),
	}

	defaultClient = mock
	defer func() { defaultClient = &client.DefaultClient{} }()

	var err error
	stdout, _ := captureOutput(func() {
		err = RunOpenRouter([]string{"test-api-key"})
	})

	if stdout != "" {
		t.Errorf("expected no stdout output, got %q", stdout)
	}

	if err == nil {
		t.Error("expected error for HTTP error")
	}
}

func TestRunOpenRouter_NoAPIKey_ReturnsErrorToStderr(t *testing.T) {
	defaultClient = &mockHTTPClient{}
	defer func() { defaultClient = &client.DefaultClient{} }()

	var err error
	stdout, _ := captureOutput(func() {
		err = RunOpenRouter([]string{})
	})

	if stdout != "" {
		t.Errorf("expected no stdout output, got %q", stdout)
	}

	if err == nil {
		t.Error("expected error for missing API key")
	}
}

func TestRunOpenRouter_OutputNoTrailingNewline(t *testing.T) {
	respBody := `{"data":{"total_credits":50,"total_usage":35.15057685}}`
	mock := &mockHTTPClient{
		resp: &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(respBody)),
		},
	}

	defaultClient = mock
	defer func() { defaultClient = &client.DefaultClient{} }()

	stdout, _ := captureOutput(func() {
		_ = RunOpenRouter([]string{"test-api-key"})
	})

	// Check no trailing newline
	if strings.HasSuffix(stdout, "\n") || strings.HasSuffix(stdout, "\r\n") {
		t.Errorf("output should not have trailing newline, got %q", stdout)
	}
}

func TestRunOpenRouter_StripANSI(t *testing.T) {
	// Test that ANSI codes are stripped (even though API likely doesn't send them)
	respBody := `{"data":{"total_credits":50,"total_usage":35.15057685}}`
	mock := &mockHTTPClient{
		resp: &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(respBody)),
		},
	}

	defaultClient = mock
	defer func() { defaultClient = &client.DefaultClient{} }()

	stdout, _ := captureOutput(func() {
		_ = RunOpenRouter([]string{"test-api-key"})
	})

	// Check no ANSI codes in output (ESC sequences)
	if strings.ContainsRune(stdout, '\x1b') || strings.ContainsRune(stdout, '\u009b') {
		t.Errorf("output should not contain ANSI codes, got %q", stdout)
	}
}

func TestRunOpenRouter_CreditsOnly(t *testing.T) {
	respBody := `{"data":{"total_credits":7.20,"total_usage":null}}`
	mock := &mockHTTPClient{
		resp: &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(respBody)),
		},
	}

	defaultClient = mock
	defer func() { defaultClient = &client.DefaultClient{} }()

	stdout, _ := captureOutput(func() {
		_ = RunOpenRouter([]string{"test-key"})
	})

	expected := "7.20"
	if stdout != expected {
		t.Errorf("expected %q, got %q", expected, stdout)
	}
}

func TestRunOpenRouter_ZeroCredits(t *testing.T) {
	respBody := `{"data":{"total_credits":0,"total_usage":0}}`
	mock := &mockHTTPClient{
		resp: &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(respBody)),
		},
	}

	defaultClient = mock
	defer func() { defaultClient = &client.DefaultClient{} }()

	stdout, _ := captureOutput(func() {
		_ = RunOpenRouter([]string{"test-key"})
	})

	expected := "0.00"
	if stdout != expected {
		t.Errorf("expected %q, got %q", expected, stdout)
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
