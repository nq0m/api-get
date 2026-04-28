// Package client provides HTTP client abstractions for API commands.
package client

import (
	"io"
	"net/http"
	"time"
)

// HTTPClient defines the interface for HTTP operations.
// This allows for testability by injecting mock implementations.
type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
	Fetch(url string) ([]byte, error)
}

// DefaultClient is the default implementation of HTTPClient.
// It wraps http.Client with a 10-second timeout as required by CORE-03.
type DefaultClient struct {
	client *http.Client
}

// NewDefaultClient creates a new DefaultClient with a 10-second timeout.
func NewDefaultClient() *DefaultClient {
	return &DefaultClient{
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

// Do executes an HTTP request and returns the response.
func (c *DefaultClient) Do(req *http.Request) (*http.Response, error) {
	return c.client.Do(req)
}

// Fetch performs a GET request to the specified URL and returns the body bytes.
func (c *DefaultClient) Fetch(url string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return body, nil
}
