// Package cmd provides CLI commands for api-get.
package cmd

import (
	"encoding/xml"
	"flag"
	"fmt"
	"os"
	"strings"

	"api-get/internal/cache"
	"api-get/internal/client"
)

// HamQSLCommand handles the hamqsl subcommand.
type HamQSLCommand struct {
	client client.HTTPClient
	cache  *cache.Cache
}

// NewHamQSLCommand creates a new HamQSLCommand.
func NewHamQSLCommand(c client.HTTPClient, cache *cache.Cache) *HamQSLCommand {
	return &HamQSLCommand{
		client: c,
		cache:  cache,
	}
}

// Run executes the hamqsl command with the given args.
func (h *HamQSLCommand) Run(args []string) {
	fs := flag.NewFlagSet("hamqsl", flag.ContinueOnError)
	sfi := fs.Bool("sfi", false, "Show SFI (solar flux index)")
	kindex := fs.Bool("kindex", false, "Show K-index")
	aindex := fs.Bool("aindex", false, "Show A-index")

	// Override default error handling to use stderr
	var flagErr strings.Builder
	fs.SetOutput(&flagErr)

	if err := fs.Parse(args); err != nil {
		fmt.Fprint(os.Stderr, "Error: ", flagErr.String())
		os.Exit(1)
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
		fmt.Fprint(os.Stderr, "Error: exactly one flag required (--sfi, --kindex, or --aindex)\n")
		os.Exit(1)
	}

	// Fetch solar data
	solarData, err := h.fetchSolarData()
	if err != nil {
		fmt.Fprint(os.Stderr, "Error: ", err.Error())
		os.Exit(1)
	}

	// Output the selected metric
	h.outputMetric(solarData, selectedMetric)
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
	url := "http://www.hamqsl.com/solarxml.php"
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
	SFI    string `xml:"solardata>sfi"`
	KIndex string `xml:"solardata>KIndex"`
	AIndex string `xml:"solardata>AIndex"`
}

// parseSolarData parses XML data into SolarData struct.
func parseSolarData(data []byte) (*SolarData, error) {
	var solarData SolarData
	if err := xml.Unmarshal(data, &solarData); err != nil {
		return nil, fmt.Errorf("failed to parse XML: %w", err)
	}
	return &solarData, nil
}

// outputMetric prints the selected metric to stdout with fixed-width formatting.
func (h *HamQSLCommand) outputMetric(data *SolarData, metric string) {
	switch metric {
	case "sfi":
		value := data.SFI
		if value == "" {
			value = "0"
		}
		fmt.Print(fmt.Sprintf("%3s", value))
	case "kindex":
		value := data.KIndex
		if value == "" {
			value = "0"
		}
		fmt.Print(fmt.Sprintf("%1s", value))
	case "aindex":
		value := data.AIndex
		if value == "" {
			value = "0"
		}
		fmt.Print(fmt.Sprintf("%3s", value))
	default:
		fmt.Fprint(os.Stderr, "Error: unknown metric")
		os.Exit(1)
	}
}
