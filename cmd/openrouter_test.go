package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

type mockClient struct {
	resp *http.Response
	err  error
}

func (m *mockClient) Do(req *http.Request) (*http.Response, error) {
	return m.resp, m.err
}

func TestOpenRouter_MissingAPIKey(t *testing.T) {
	result, err := OpenRouter([]string{}, nil)
	if err == nil {
		t.Error("expected error for missing API key")
	}
	if result != "" {
		t.Errorf("expected empty result, got %q", result)
	}
}

func TestOpenRouter_Success(t *testing.T) {
	respBody := `{"data":{"limit_remaining":5.50}}`
	mock := &mockClient{
		resp: &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(respBody)),
		},
	}

	result, err := OpenRouter([]string{"test-api-key"}, mock)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	expected := "5.50 USD"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestOpenRouter_APIError(t *testing.T) {
	mock := &mockClient{
		resp: &http.Response{
			StatusCode: http.StatusUnauthorized,
			Body:       io.NopCloser(strings.NewReader("")),
		},
	}

	_, err := OpenRouter([]string{"invalid-key"}, mock)
	if err == nil {
		t.Error("expected error for API error response")
	}
}

func TestOpenRouter_InvalidJSON(t *testing.T) {
	mock := &mockClient{
		resp: &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader("invalid json")),
		},
	}

	_, err := OpenRouter([]string{"test-key"}, mock)
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestOpenRouter_NilLimit(t *testing.T) {
	respBody := `{"data":{}}`
	mock := &mockClient{
		resp: &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(respBody)),
		},
	}

	_, err := OpenRouter([]string{"test-key"}, mock)
	if err == nil {
		t.Error("expected error for nil limit")
	}
}

func TestOpenRouter_HTTPError(t *testing.T) {
	mock := &mockClient{
		err: fmt.Errorf("connection refused"),
	}

	_, err := OpenRouter([]string{"test-key"}, mock)
	if err == nil {
		t.Error("expected error for HTTP error")
	}
}

func TestOpenRouter_ZeroCredits(t *testing.T) {
	respBody := `{"data":{"limit_remaining":0}}`
	mock := &mockClient{
		resp: &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(respBody)),
		},
	}

	result, err := OpenRouter([]string{"test-key"}, mock)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	expected := "0.00 USD"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestOpenRouter_LargeCredits(t *testing.T) {
	respBody := `{"data":{"limit_remaining":1234.56}}`
	mock := &mockClient{
		resp: &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(respBody)),
		},
	}

	result, err := OpenRouter([]string{"test-key"}, mock)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	expected := "1234.56 USD"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestKeyResponseUnmarshal(t *testing.T) {
	jsonData := `{"data":{"limit_remaining":10.5}}`
	var resp keyResponse
	err := json.Unmarshal([]byte(jsonData), &resp)
	if err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	if resp.Data.LimitRemaining == nil {
		t.Fatal("LimitRemaining should not be nil")
	}
	if *resp.Data.LimitRemaining != 10.5 {
		t.Errorf("expected 10.5, got %f", *resp.Data.LimitRemaining)
	}
}
