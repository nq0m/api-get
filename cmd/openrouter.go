package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"api-get/internal/client"
	"api-get/internal/credentials"
)

var (
	defaultClient client.HTTPClient = client.NewDefaultClient()
	ansiRegex                       = regexp.MustCompile(`\x1b\[[0-9;]*m`)

	// credentialResolver resolves provider API keys from the environment and
	// the user config file. Tests replace it with a temporary file and an
	// in-memory environment.
	credentialResolver = credentials.NewResolver()
)

// OpenRouter returns the remaining OpenRouter credit balance as a bare string.
// The key is supplied by the caller, never as a command-line argument, and is
// never included in an error.
func OpenRouter(apiKey string, c client.HTTPClient) (string, error) {
	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		return "", credentialResolver.MissingKeyError("OpenRouter", "openrouter",
			credentials.OpenRouterAPIKeyEnv)
	}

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
	defer func() { _ = resp.Body.Close() }()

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

// RunOpenRouter resolves the key from the environment or the api-get config
// file and prints the value to stdout per CORE-01. Errors are returned for the
// caller to send to stderr (CORE-02).
func RunOpenRouter(args []string) error {
	if err := validateOpenRouterArgs(args); err != nil {
		return err
	}

	apiKey, err := credentialResolver.OpenRouterAPIKey()
	if err != nil {
		return err
	}

	output, err := OpenRouter(apiKey, nil)
	if err != nil {
		return err
	}

	// Strip ANSI codes per T-01-04
	output = ansiRegex.ReplaceAllString(output, "")

	// Strip trailing newlines per CORE-01
	output = strings.TrimRight(output, "\n\r")

	// Print to stdout without newline per CORE-01
	fmt.Print(output)
	return nil
}

// validateOpenRouterArgs rejects positional arguments. A key typed on the
// command line would be visible in the process list, so it is refused without
// echoing the value back.
func validateOpenRouterArgs(args []string) error {
	if len(args) == 0 {
		return nil
	}
	return fmt.Errorf("openrouter takes no arguments; the API key is read from %s or the api-get config file",
		credentials.OpenRouterAPIKeyEnv)
}

type creditsResponse struct {
	Data creditsData `json:"data"`
}

type creditsData struct {
	TotalCredits *float64 `json:"total_credits"`
	TotalUsage   *float64 `json:"total_usage"`
}
