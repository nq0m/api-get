// Package credentials resolves API credentials from the environment, falling
// back to the api-get user config file.
package credentials

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	// OpenRouterAPIKeyEnv holds the OpenRouter API key.
	OpenRouterAPIKeyEnv = "OPENROUTER_API_KEY"

	// OpenCodeGoAPIKeyEnv is api-get's own OpenCode Go variable.
	OpenCodeGoAPIKeyEnv = "OPENCODE_GO_API_KEY"
	// OpenCodeAPIKeyEnv is the variable OpenCode itself uses for Go, so an
	// existing environment works unchanged.
	OpenCodeAPIKeyEnv = "OPENCODE_API_KEY"

	// ConfigFile is the credential file name inside the api-get config dir.
	ConfigFile = "config.toml"
)

// Resolver resolves provider credentials. The zero value resolves against the
// process environment and the default config path; tests inject their own
// environment lookup and config file.
type Resolver struct {
	// Path is the config file to read. Empty means the default path.
	Path string
	// LookupEnv returns the environment value for a name. Nil means os.Getenv.
	LookupEnv func(string) string
}

// NewResolver returns a Resolver backed by the process environment and the
// default config file.
func NewResolver() *Resolver {
	return &Resolver{}
}

// DefaultConfigPath returns the credential config file path:
// os.UserConfigDir()/api-get/config.toml, which on Linux is
// ~/.config/api-get/config.toml.
func DefaultConfigPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("failed to locate the user config directory: %w", err)
	}
	return filepath.Join(dir, "api-get", ConfigFile), nil
}

// OpenRouterAPIKey returns the OpenRouter API key.
func (r *Resolver) OpenRouterAPIKey() (string, error) {
	return r.resolve("OpenRouter", []string{OpenRouterAPIKeyEnv}, "openrouter")
}

// OpenCodeGoAPIKey returns the OpenCode Go API key.
func (r *Resolver) OpenCodeGoAPIKey() (string, error) {
	return r.resolve("OpenCode Go",
		[]string{OpenCodeGoAPIKeyEnv, OpenCodeAPIKeyEnv}, "opencode-go")
}

// resolve returns the first non-empty environment value, falling back to
// api_key in the named config section. Environment values win over the file.
func (r *Resolver) resolve(provider string, envNames []string, section string) (string, error) {
	for _, name := range envNames {
		if value := strings.TrimSpace(r.lookupEnv(name)); value != "" {
			return value, nil
		}
	}

	path, err := r.configPath()
	if err != nil {
		return "", err
	}

	sections, err := readConfig(path)
	if err != nil {
		return "", err
	}

	if value := strings.TrimSpace(sections[section]["api_key"]); value != "" {
		return value, nil
	}

	return "", missingKeyError(provider, section, path, envNames...)
}

// MissingKeyError reports that provider has no credential in either source. It
// names the environment variables and config file to populate, and never a key
// value.
func (r *Resolver) MissingKeyError(provider, section string, envNames ...string) error {
	path, err := r.configPath()
	if err != nil {
		path = "the api-get config file"
	}
	return missingKeyError(provider, section, path, envNames...)
}

// missingKeyError builds the canonical "no credential" message.
func missingKeyError(provider, section, configPath string, envNames ...string) error {
	set := strings.Join(envNames, ", ")
	if len(envNames) > 1 {
		set = strings.Join(envNames[:len(envNames)-1], ", ") + " (or " + envNames[len(envNames)-1] + ")"
	}
	return fmt.Errorf("missing %s API key; set %s, or add api_key under [%s] in %s",
		provider, set, section, configPath)
}

// configPath reports the file to read for credentials.
func (r *Resolver) configPath() (string, error) {
	if r.Path != "" {
		return r.Path, nil
	}
	return DefaultConfigPath()
}

// lookupEnv reads one environment variable, defaulting to the process
// environment when no lookup function was injected.
func (r *Resolver) lookupEnv(name string) string {
	if r.LookupEnv != nil {
		return r.LookupEnv(name)
	}
	return os.Getenv(name)
}

// readConfig reads the credential file. A missing file is not an error: it
// simply means no file-backed credentials exist.
func readConfig(path string) (map[string]map[string]string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read credential config %s: %w", path, err)
	}

	sections, err := parseConfig(string(data))
	if err != nil {
		return nil, fmt.Errorf("invalid credential config %s: %w", path, err)
	}
	return sections, nil
}
