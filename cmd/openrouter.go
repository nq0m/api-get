package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const defaultTimeout = 10 * time.Second

type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

var defaultClient HTTPClient = &http.Client{Timeout: defaultTimeout}

func OpenRouter(args []string, client HTTPClient) (string, error) {
	if len(args) < 1 {
		return "", fmt.Errorf("usage: api-get openrouter <api-key>")
	}

	apiKey := args[0]

	req, err := http.NewRequest("GET", "https://openrouter.ai/api/v1/key", nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+apiKey)

	if client == nil {
		client = defaultClient
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	var result keyResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	if result.Data.LimitRemaining == nil {
		return "", fmt.Errorf("no credit limit information available")
	}

	return fmt.Sprintf("%.2f USD", *result.Data.LimitRemaining), nil
}

type keyResponse struct {
	Data keyData `json:"data"`
}

type keyData struct {
	LimitRemaining *float64 `json:"limit_remaining"`
}
