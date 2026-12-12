package cmd

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"api-get/internal/client"
)

const (
	// openCodeGoUsageURL is the quota-summary endpoint the OpenCode console
	// itself uses. It is not part of the public Go documentation, so the URL and
	// the response shape are deliberately confined to this file; additive
	// upstream fields are ignored by the decoder.
	openCodeGoUsageURL = "https://opencode.ai/zen/go/v1/usage"

	// maxOpenCodeGoResponseBytes bounds how much of the response is read.
	maxOpenCodeGoResponseBytes = 1 << 20

	// openCodeGoAPIKeyEnv is this tool's own variable; openCodeAPIKeyEnv is the
	// one OpenCode uses for Go, so an existing environment works unchanged.
	openCodeGoAPIKeyEnv = "OPENCODE_GO_API_KEY"
	openCodeAPIKeyEnv   = "OPENCODE_API_KEY"

	openCodeGoFieldPercent = "percent"
	openCodeGoFieldReset   = "reset"
	openCodeGoFieldStatus  = "status"
)

// OpenCodeGo returns one account-wide OpenCode Go quota value as a bare string.
// Exactly one window (--rolling5h, --weekly, --monthly) must be selected, or
// --json for the whole summary. --field picks percent (default), reset, or
// status for the selected window. apiKey is never included in an error.
func OpenCodeGo(args []string, apiKey string, c client.HTTPClient) (string, error) {
	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		return "", fmt.Errorf("missing OpenCode Go API key; set %s (or %s)", openCodeGoAPIKeyEnv, openCodeAPIKeyEnv)
	}

	fs := flag.NewFlagSet("opencode-go", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	rolling5h := fs.Bool("rolling5h", false, "Show rolling 5-hour usage percentage")
	weekly := fs.Bool("weekly", false, "Show weekly usage percentage")
	monthly := fs.Bool("monthly", false, "Show monthly usage percentage")
	fullJSON := fs.Bool("json", false, "Print all usage windows as JSON")
	field := fs.String("field", openCodeGoFieldPercent, "Value to print for the selected window: percent, reset, or status")
	if err := fs.Parse(args); err != nil {
		return "", fmt.Errorf("invalid opencode-go arguments: %v", err)
	}
	if fs.NArg() != 0 {
		return "", errors.New("unexpected opencode-go positional argument; choose a window flag (--rolling5h, --weekly, --monthly) or --json")
	}

	switch *field {
	case openCodeGoFieldPercent, openCodeGoFieldReset, openCodeGoFieldStatus:
	default:
		return "", fmt.Errorf("invalid --field %q; choose percent, reset, or status", *field)
	}

	var selected string
	selectedCount := 0
	for _, choice := range []struct {
		name string
		set  bool
	}{
		{name: "rolling", set: *rolling5h},
		{name: "weekly", set: *weekly},
		{name: "monthly", set: *monthly},
	} {
		if choice.set {
			selected = choice.name
			selectedCount++
		}
	}

	if *fullJSON {
		if selectedCount != 0 {
			return "", errors.New("--json cannot be combined with a window flag")
		}
		if *field != openCodeGoFieldPercent {
			return "", errors.New("--json cannot be combined with --field")
		}
	} else if selectedCount != 1 {
		return "", errors.New("exactly one usage window required (--rolling5h, --weekly, or --monthly), or --json for all windows")
	}

	usage, err := fetchOpenCodeGoUsage(apiKey, c)
	if err != nil {
		return "", err
	}

	if *fullJSON {
		out, err := json.Marshal(openCodeGoUsageEnvelope{Usage: usage})
		if err != nil {
			return "", errors.New("failed to encode opencode-go usage summary")
		}
		return string(out), nil
	}

	return formatOpenCodeGoWindow(selected, usage.window(selected), *field)
}

// RunOpenCodeGo resolves the Go API key from the environment and prints the
// selected value without a trailing newline, matching the display contract.
func RunOpenCodeGo(args []string) error {
	output, err := OpenCodeGo(args, resolveOpenCodeGoAPIKey(), defaultClient)
	if err != nil {
		return err
	}
	fmt.Print(strings.TrimRight(output, "\r\n"))
	return nil
}

// resolveOpenCodeGoAPIKey reads the first non-empty Go key from the
// environment. It intentionally does not read ~/.local/share/opencode/auth.json:
// OpenCode v2 no longer updates that file, and the stale key it holds is
// rejected by the usage endpoint.
func resolveOpenCodeGoAPIKey() string {
	for _, name := range []string{openCodeGoAPIKeyEnv, openCodeAPIKeyEnv} {
		if value := strings.TrimSpace(os.Getenv(name)); value != "" {
			return value
		}
	}
	return ""
}

// fetchOpenCodeGoUsage requests and shapes the quota summary.
func fetchOpenCodeGoUsage(apiKey string, c client.HTTPClient) (*openCodeGoUsage, error) {
	if c == nil {
		c = defaultClient
	}
	if c == nil {
		c = client.NewDefaultClient()
	}

	req, err := http.NewRequest(http.MethodGet, openCodeGoUsageURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create opencode-go request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "api-get")

	resp, err := c.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch opencode-go usage: %w", err)
	}
	if resp == nil {
		return nil, errors.New("opencode-go usage request returned no response")
	}
	if resp.Body == nil {
		return nil, errors.New("opencode-go usage response had no body")
	}
	defer func() { _ = resp.Body.Close() }()

	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized:
		return nil, fmt.Errorf("opencode-go API key was rejected (HTTP 401); check %s or %s", openCodeGoAPIKeyEnv, openCodeAPIKeyEnv)
	case http.StatusForbidden:
		return nil, errors.New("this API key has no OpenCode Go subscription (HTTP 403)")
	default:
		return nil, fmt.Errorf("opencode-go usage endpoint returned HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxOpenCodeGoResponseBytes+1))
	if err != nil {
		return nil, errors.New("failed to read opencode-go usage response")
	}
	if len(body) > maxOpenCodeGoResponseBytes {
		return nil, errors.New("opencode-go usage response was too large")
	}

	var envelope openCodeGoUsageEnvelope
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, errors.New("opencode-go usage response was not valid JSON")
	}
	if envelope.Usage == nil {
		return nil, errors.New("opencode-go usage response did not match the expected shape")
	}
	if envelope.Usage.Rolling == nil && envelope.Usage.Weekly == nil && envelope.Usage.Monthly == nil {
		return nil, errors.New("opencode-go usage response contained no usage windows")
	}
	for _, name := range []string{"rolling", "weekly", "monthly"} {
		if err := envelope.Usage.window(name).validatePercent(name); err != nil {
			return nil, err
		}
	}

	return envelope.Usage, nil
}

// formatOpenCodeGoWindow renders one requested field of one window.
func formatOpenCodeGoWindow(name string, window *openCodeGoWindow, field string) (string, error) {
	if window == nil {
		return "", fmt.Errorf("opencode-go usage response is missing the %s window", name)
	}

	switch field {
	case openCodeGoFieldPercent:
		if window.Percent == nil {
			return "", fmt.Errorf("opencode-go %s window reported no percent", name)
		}
		if err := window.validatePercent(name); err != nil {
			return "", err
		}
		return strconv.FormatFloat(*window.Percent, 'f', -1, 64), nil
	case openCodeGoFieldReset:
		if window.ResetsAt == nil || strings.TrimSpace(*window.ResetsAt) == "" {
			return "", fmt.Errorf("opencode-go %s window reported no reset time", name)
		}
		if _, err := time.Parse(time.RFC3339, strings.TrimSpace(*window.ResetsAt)); err != nil {
			return "", fmt.Errorf("opencode-go %s window reported an invalid reset time", name)
		}
		return strings.TrimSpace(*window.ResetsAt), nil
	case openCodeGoFieldStatus:
		if window.Status == nil || strings.TrimSpace(*window.Status) == "" {
			return "", fmt.Errorf("opencode-go %s window reported no status", name)
		}
		return strings.TrimSpace(*window.Status), nil
	default:
		return "", fmt.Errorf("invalid field %q", field)
	}
}

// openCodeGoUsageEnvelope is the top-level response shape: {"usage": {...}}.
type openCodeGoUsageEnvelope struct {
	Usage *openCodeGoUsage `json:"usage"`
}

// openCodeGoUsage holds the three quota windows. Unknown fields from the
// (undocumented) endpoint are ignored rather than rejected.
type openCodeGoUsage struct {
	Rolling *openCodeGoWindow `json:"rolling,omitempty"`
	Weekly  *openCodeGoWindow `json:"weekly,omitempty"`
	Monthly *openCodeGoWindow `json:"monthly,omitempty"`
}

// openCodeGoWindow is one quota window. Every field is optional upstream, so
// absence is reported for the specific field that was requested.
type openCodeGoWindow struct {
	Status   *string  `json:"status,omitempty"`
	Percent  *float64 `json:"percent,omitempty"`
	ResetsAt *string  `json:"resetsAt,omitempty"`
}

func (u *openCodeGoUsage) window(name string) *openCodeGoWindow {
	if u == nil {
		return nil
	}
	switch name {
	case "rolling":
		return u.Rolling
	case "weekly":
		return u.Weekly
	case "monthly":
		return u.Monthly
	default:
		return nil
	}
}

// validatePercent rejects values the display layer cannot trust.
func (w *openCodeGoWindow) validatePercent(name string) error {
	if w == nil || w.Percent == nil {
		return nil
	}
	percent := *w.Percent
	if math.IsNaN(percent) || math.IsInf(percent, 0) || percent < 0 || percent > 100 {
		return fmt.Errorf("opencode-go %s window reported an invalid percent", name)
	}
	return nil
}
