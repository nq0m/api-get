// Package cache provides file-based caching with TTL support.
package cache

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Cache provides file-based caching with TTL support.
type Cache struct {
	dir string
}

// NewCache creates a new Cache instance.
// It creates the cache directory under os.UserCacheDir()/api-get.
func NewCache() (*Cache, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get user cache dir: %w", err)
	}

	cacheDir := filepath.Join(dir, "api-get")
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create cache dir: %w", err)
	}

	return &Cache{dir: cacheDir}, nil
}

// Get retrieves data from cache.
// Returns error if cache file doesn't exist or is older than 3 hours (for HamQSL).
func (c *Cache) Get(key string) ([]byte, error) {
	cacheFile := filepath.Join(c.dir, key)

	info, err := os.Stat(cacheFile)
	if err != nil {
		return nil, fmt.Errorf("cache miss: %w", err)
	}

	// Check if cache is older than 3 hours (HamQSL TTL per CORE-05)
	if time.Since(info.ModTime()) > 3*time.Hour {
		return nil, fmt.Errorf("cache expired")
	}

	data, err := os.ReadFile(cacheFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read cache: %w", err)
	}

	return data, nil
}

// Put stores data in cache.
func (c *Cache) Put(key string, data []byte) error {
	cacheFile := filepath.Join(c.dir, key)
	return os.WriteFile(cacheFile, data, 0644)
}

// ShouldCache returns true if the API should be cached.
// Returns false for "openrouter" (on-demand refresh), true for "hamqsl" (3h TTL).
func ShouldCache(api string) bool {
	return api != "openrouter"
}
