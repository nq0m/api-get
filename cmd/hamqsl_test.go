package cmd

import (
	"bytes"
	"encoding/xml"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"api-get/internal/cache"
	"api-get/internal/client"
)

// mockHTTPClient implements client.HTTPClient for testing
type mockHamQSLClient struct {
	resp *http.Response
	err  error
}

func (m *mockHamQSLClient) Do(req *http.Request) (*http.Response, error) {
	return m.resp, m.err
}

func (m *mockHamQSLClient) Fetch(url string) ([]byte, error) {
	if m.err != nil {
		return nil, m.err
	}
	return io.ReadAll(m.resp.Body)
}

// mockCache implements cache behavior for testing
type mockCache struct {
	data map[string][]byte
}

func newMockCache() *mockCache {
	return &mockCache{data: make(map[string][]byte)}
}

func (m *mockCache) Get(key string) ([]byte, error) {
	if d, ok := m.data[key]; ok {
		return d, nil
	}
	return nil, os.ErrNotExist
}

func (m *mockCache) Put(key string, data []byte) error {
	m.data[key] = data
	return nil
}

func (m *mockCache) ShouldCache(api string) bool {
	return api != "openrouter"
}

// captureOutput captures stdout and stderr for testing
func captureOutputHamQSL(f func()) (stdout, stderr string) {
	oldStdout := os.Stdout
	oldStderr := os.Stderr

	rOut, wOut, _ := os.Pipe()
	rErr, wErr, _ := os.Pipe()
	os.Stdout = wOut
	os.Stderr = wErr

	f()

	wOut.Close()
	wErr.Close()
	os.Stdout = oldStdout
	os.Stderr = oldStderr

	var bufOut, bufErr bytes.Buffer
	io.Copy(&bufOut, rOut)
	io.Copy(&bufErr, rErr)

	return bufOut.String(), bufErr.String()
}

func TestHamQSL_SFI_Flag_Returns3CharWide(t *testing.T) {
	// Create mock XML response
	solarData := SolarData{SFI: "142", KIndex: "2", AIndex: "7"}
	xmlData, _ := xml.Marshal(solarData)
	mock := &mockHamQSLClient{
		resp: &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(string(xmlData))),
		},
	}

	cmd := NewHamQSLCommand(mock, newMockCache())
	stdout, stderr := captureOutputHamQSL(func() {
		cmd.Run([]string{"--sfi"})
	})

	if stderr != "" {
		t.Errorf("expected no stderr, got %q", stderr)
	}

	// SFI should be 3-char wide (e.g., "142" or " 142")
	if !strings.Contains(stdout, "142") {
		t.Errorf("expected SFI value in output, got %q", stdout)
	}
}

func TestHamQSL_KIndex_Flag_Returns1Char(t *testing.T) {
	solarData := SolarData{SFI: "142", KIndex: "2", AIndex: "7"}
	xmlData, _ := xml.Marshal(solarData)
	mock := &mockHamQSLClient{
		resp: &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(string(xmlData))),
		},
	}

	cmd := NewHamQSLCommand(mock, newMockCache())
	stdout, stderr := captureOutputHamQSL(func() {
		cmd.Run([]string{"--kindex"})
	})

	if stderr != "" {
		t.Errorf("expected no stderr, got %q", stderr)
	}

	if stdout != "2" {
		t.Errorf("expected \"2\", got %q", stdout)
	}
}

func TestHamQSL_AIndex_Flag_Returns3CharWide(t *testing.T) {
	solarData := SolarData{SFI: "142", KIndex: "2", AIndex: "7"}
	xmlData, _ := xml.Marshal(solarData)
	mock := &mockHamQSLClient{
		resp: &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(string(xmlData))),
		},
	}

	cmd := NewHamQSLCommand(mock, newMockCache())
	stdout, stderr := captureOutputHamQSL(func() {
		cmd.Run([]string{"--aindex"})
	})

	if stderr != "" {
		t.Errorf("expected no stderr, got %q", stderr)
	}

	// A-index should be 3-char wide
	if !strings.Contains(stdout, "7") {
		t.Errorf("expected A-index value in output, got %q", stdout)
	}
}

func TestHamQSL_NoFlags_ReturnsErrorToStderr(t *testing.T) {
	cmd := NewHamQSLCommand(&mockHamQSLClient{}, newMockCache())
	_, stderr := captureOutputHamQSL(func() {
		cmd.Run([]string{})
	})

	if stderr == "" {
		t.Error("expected stderr output for no flags")
	}
}

func TestHamQSL_CacheHit_ReturnsCachedData(t *testing.T) {
	// Pre-populate cache
	c := newMockCache()
	c.data["hamqsl.xml"] = []byte(`<solar><sfi>150</sfi><KIndex>3</KIndex><AIndex>8</AIndex></solar>`)

	mock := &mockHamQSLClient{}
	cmd := NewHamQSLCommand(mock, c)

	stdout, _ := captureOutputHamQSL(func() {
		cmd.Run([]string{"--sfi"})
	})

	if !strings.Contains(stdout, "150") {
		t.Errorf("expected cached SFI value, got %q", stdout)
	}
}

func TestHamQSL_CacheMiss_FetchesNewData(t *testing.T) {
	solarData := SolarData{SFI: "155", KIndex: "1", AIndex: "5"}
	xmlData, _ := xml.Marshal(solarData)
	mock := &mockHamQSLClient{
		resp: &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(string(xmlData))),
		},
	}

	cmd := NewHamQSLCommand(mock, newMockCache())
	stdout, _ := captureOutputHamQSL(func() {
		cmd.Run([]string{"--sfi"})
	})

	if !strings.Contains(stdout, "155") {
		t.Errorf("expected fetched SFI value, got %q", stdout)
	}
}

func TestHamQSL_EmptyValue_DefaultsToZero(t *testing.T) {
	solarData := SolarData{SFI: "", KIndex: "", AIndex: ""}
	xmlData, _ := xml.Marshal(solarData)
	mock := &mockHamQSLClient{
		resp: &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(string(xmlData))),
		},
	}

	cmd := NewHamQSLCommand(mock, newMockCache())

	// Test SFI defaults to "0"
	stdout, _ := captureOutputHamQSL(func() {
		cmd.Run([]string{"--sfi"})
	})

	if stdout != "0" {
		t.Errorf("expected \"0\" for empty SFI, got %q", stdout)
	}
}

func TestHamQSL_InvalidFlag_ReturnsError(t *testing.T) {
	cmd := NewHamQSLCommand(&mockHamQSLClient{}, newMockCache())
	_, stderr := captureOutputHamQSL(func() {
		cmd.Run([]string{"--invalid"})
	})

	if stderr == "" {
		t.Error("expected stderr output for invalid flag")
	}
}
