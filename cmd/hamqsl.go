// Package cmd provides CLI commands for api-get.
package cmd

import (
	"encoding/xml"
	"errors"
	"flag"
	"fmt"
	"strings"

	"api-get/internal/cache"
	"api-get/internal/client"
)

// cacheStore is the subset of *cache.Cache used by HamQSLCommand.
type cacheStore interface {
	Get(key string) ([]byte, error)
	Put(key string, data []byte) error
}

// HamQSLCommand handles the hamqsl subcommand.
type HamQSLCommand struct {
	client client.HTTPClient
	cache  cacheStore
}

// NewHamQSLCommand creates a new HamQSLCommand. cache may be nil to disable caching.
func NewHamQSLCommand(c client.HTTPClient, cache cacheStore) *HamQSLCommand {
	return &HamQSLCommand{
		client: c,
		cache:  cache,
	}
}

// Run executes the hamqsl command with the given args and prints the selected
// value to stdout (no trailing newline). Errors are returned, not printed.
func (h *HamQSLCommand) Run(args []string) error {
	fs := flag.NewFlagSet("hamqsl", flag.ContinueOnError)
	sfi := fs.Bool("sfi", false, "Show SFI (solar flux index)")
	kindex := fs.Bool("kindex", false, "Show K-index")
	aindex := fs.Bool("aindex", false, "Show A-index")

	// Capture flag package output so it never reaches stdout
	var flagErr strings.Builder
	fs.SetOutput(&flagErr)

	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("%s", strings.TrimSpace(flagErr.String()))
	}

	// Check that exactly one flag is provided
	flagsSet := 0
	var selectedMetric string
	if *sfi {
		flagsSet++
		selectedMetric = "sfi"
	}
	if *kindex {
		flagsSet++
		selectedMetric = "kindex"
	}
	if *aindex {
		flagsSet++
		selectedMetric = "aindex"
	}

	if flagsSet != 1 {
		return errors.New("exactly one flag required (--sfi, --kindex, or --aindex)")
	}

	// Fetch solar data
	solarData, err := h.fetchSolarData()
	if err != nil {
		return err
	}

	out, err := formatMetric(solarData, selectedMetric)
	if err != nil {
		return err
	}
	fmt.Print(out)
	return nil
}

// fetchSolarData fetches and parses HamQSL solar data.
func (h *HamQSLCommand) fetchSolarData() (*SolarData, error) {
	// Try cache first if caching is enabled
	if cache.ShouldCache("hamqsl") && h.cache != nil {
		cached, err := h.cache.Get("hamqsl.xml")
		if err == nil {
			return parseSolarData(cached)
		}
	}

	// Fetch from API
	url := "https://www.hamqsl.com/solarxml.php"
	data, err := h.client.Fetch(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch solar data: %w", err)
	}

	// Save to cache
	if cache.ShouldCache("hamqsl") && h.cache != nil {
		_ = h.cache.Put("hamqsl.xml", data)
	}

	return parseSolarData(data)
}

// SolarData represents the parsed HamQSL XML data.
type SolarData struct {
	SFI    string `xml:"solardata>solarflux"`
	KIndex string `xml:"solardata>kindex"`
	AIndex string `xml:"solardata>aindex"`
}

// parseSolarData parses XML data into SolarData struct.
func parseSolarData(data []byte) (*SolarData, error) {
	var solarData SolarData
	if err := xml.Unmarshal(data, &solarData); err != nil {
		return nil, fmt.Errorf("failed to parse XML: %w", err)
	}
	return &solarData, nil
}

// formatMetric returns the selected metric with fixed-width formatting.
func formatMetric(data *SolarData, metric string) (string, error) {
	var value string
	var width int
	switch metric {
	case "sfi":
		value, width = data.SFI, 3
	case "kindex":
		value, width = data.KIndex, 1
	case "aindex":
		value, width = data.AIndex, 3
	default:
		return "", errors.New("unknown metric")
	}
	value = strings.TrimSpace(value)
	if value == "" {
		value = "0"
	}
	return fmt.Sprintf("%*s", width, value), nil
}
