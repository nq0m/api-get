package cmd

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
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

// captureOutput captures stdout and stderr for testing
func captureOutputHamQSL(f func()) (stdout, stderr string) {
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
	var err error
	stdout, stderr := captureOutputHamQSL(func() {
		err = cmd.Run([]string{"--sfi"})
	})

	if err != nil || stderr != "" {
		t.Errorf("unexpected error %v / stderr %q", err, stderr)
	}
	if stdout != "142" {
		t.Errorf("expected \"142\", got %q", stdout)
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
	var err error
	stdout, stderr := captureOutputHamQSL(func() {
		err = cmd.Run([]string{"--kindex"})
	})

	if err != nil || stderr != "" {
		t.Errorf("unexpected error %v / stderr %q", err, stderr)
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
	var err error
	stdout, stderr := captureOutputHamQSL(func() {
		err = cmd.Run([]string{"--aindex"})
	})

	if err != nil || stderr != "" {
		t.Errorf("unexpected error %v / stderr %q", err, stderr)
	}
	if stdout != "  7" {
		t.Errorf("expected \"  7\", got %q", stdout)
	}
}

func TestHamQSL_NoFlags_ReturnsErrorToStderr(t *testing.T) {
	cmd := NewHamQSLCommand(&mockHamQSLClient{}, newMockCache())
	var err error
	stdout, _ := captureOutputHamQSL(func() {
		err = cmd.Run([]string{})
	})

	if err == nil {
		t.Error("expected error for no flags")
	}
	if stdout != "" {
		t.Errorf("expected empty stdout, got %q", stdout)
	}
}

func TestHamQSL_CacheHit_ReturnsCachedData(t *testing.T) {
	// Pre-populate cache
	c := newMockCache()
	c.data["hamqsl.xml"] = []byte(`<solar><solardata><solarflux>150</solarflux><aindex> 8</aindex><kindex> 3</kindex></solardata></solar>`)

	mock := &mockHamQSLClient{}
	cmd := NewHamQSLCommand(mock, c)

	var err error
	stdout, _ := captureOutputHamQSL(func() {
		err = cmd.Run([]string{"--sfi"})
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if stdout != "150" {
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

	c := newMockCache()
	cmd := NewHamQSLCommand(mock, c)
	var err error
	stdout, _ := captureOutputHamQSL(func() {
		err = cmd.Run([]string{"--sfi"})
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if stdout != "155" {
		t.Errorf("expected fetched SFI value, got %q", stdout)
	}
	if _, ok := c.data["hamqsl.xml"]; !ok {
		t.Error("expected fetched data to be cached")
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

	// Test SFI defaults to "0", padded to width 3
	var err error
	stdout, _ := captureOutputHamQSL(func() {
		err = cmd.Run([]string{"--sfi"})
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if stdout != "  0" {
		t.Errorf("expected \"  0\" for empty SFI, got %q", stdout)
	}
}

func TestHamQSL_InvalidFlag_ReturnsError(t *testing.T) {
	cmd := NewHamQSLCommand(&mockHamQSLClient{}, newMockCache())
	var err error
	stdout, _ := captureOutputHamQSL(func() {
		err = cmd.Run([]string{"--invalid"})
	})

	if err == nil {
		t.Error("expected error for invalid flag")
	}
	if stdout != "" {
		t.Errorf("expected empty stdout, got %q", stdout)
	}
}

func TestHamQSL_FetchError_ReturnsError(t *testing.T) {
	cmd := NewHamQSLCommand(&mockHamQSLClient{err: errors.New("boom")}, newMockCache())
	var err error
	stdout, _ := captureOutputHamQSL(func() {
		err = cmd.Run([]string{"--sfi"})
	})

	if err == nil {
		t.Error("expected error when fetch fails")
	}
	if stdout != "" {
		t.Errorf("expected empty stdout, got %q", stdout)
	}
}

func TestHamQSL_RealFeedFormat_TrimsPaddedValues(t *testing.T) {
	feed := `<?xml version="1.0" encoding="UTF-8" ?><solar><solardata><solarflux>95</solarflux><aindex> 4</aindex><kindex> 0</kindex></solardata></solar>`
	want := map[string]string{"--sfi": " 95", "--aindex": "  4", "--kindex": "0"}
	for flag, exp := range want {
		c := newMockCache()
		c.data["hamqsl.xml"] = []byte(feed)
		cmd := NewHamQSLCommand(&mockHamQSLClient{}, c)
		var err error
		stdout, _ := captureOutputHamQSL(func() { err = cmd.Run([]string{flag}) })
		if err != nil || stdout != exp {
			t.Errorf("%s: expected %q, got %q (err %v)", flag, exp, stdout, err)
		}
	}
}
