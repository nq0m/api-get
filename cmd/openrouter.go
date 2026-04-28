package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"api-get/internal/client"
)

var (
	defaultClient client.HTTPClient = client.NewDefaultClient()
	ansiRegex                       = regexp.MustCompile(`\x1b\[[0-9;]*m`)
)

func OpenRouter(args []string, c client.HTTPClient) (string, error) {
	if len(args) < 1 {
		return "", fmt.Errorf("usage: api-get openrouter <api-key>")
	}

	apiKey := args[0]

	req, err := http.NewRequest("GET", "https://openrouter.ai/api/v1/credits", nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+apiKey)

	if c == nil {
		c = defaultClient
	}

	resp, err := c.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	var result creditsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	var remaining float64
	if result.Data.TotalCredits != nil && result.Data.TotalUsage != nil {
		remaining = *result.Data.TotalCredits - *result.Data.TotalUsage
	} else if result.Data.TotalCredits != nil {
		remaining = *result.Data.TotalCredits
	} else {
		remaining = 0
	}

	if remaining < 0 {
		remaining = 0
	}

	return fmt.Sprintf("%.2f", remaining), nil
}

// RunOpenRouter executes the openrouter command and prints output directly.
// This function handles stdout/stderr output per CORE-01 and CORE-02.
func RunOpenRouter(args []string) {
	output, err := OpenRouter(args, nil)
	if err != nil {
		fmt.Fprint(os.Stderr, err.Error())
		os.Exit(1)
	}

	// Strip ANSI codes per T-01-04
	output = ansiRegex.ReplaceAllString(output, "")

	// Strip trailing newlines per CORE-01
	output = strings.TrimRight(output, "\n\r")

	// Print to stdout without newline per CORE-01
	fmt.Print(output)
}

type creditsResponse struct {
	Data creditsData `json:"data"`
}

type creditsData struct {
	TotalCredits *float64 `json:"total_credits"`
	TotalUsage   *float64 `json:"total_usage"`
}
