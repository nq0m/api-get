package main

import (
	"fmt"
	"os"

	"api-get/cmd"
	"api-get/internal/cache"
	"api-get/internal/client"
	"api-get/internal/credentials"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: api-get <function> [options]")
		fmt.Fprintln(os.Stderr, "Available functions: openrouter, hamqsl, opencode-go")
		fmt.Fprintln(os.Stderr, "Run 'api-get help' for credential configuration.")
		os.Exit(1)
	}

	function := os.Args[1]
	args := os.Args[2:]

	// Create shared dependencies
	httpClient := client.NewDefaultClient()
	fileCache, cacheErr := cache.NewCache()

	switch function {
	case "openrouter":
		if err := cmd.RunOpenRouter(args); err != nil {
			fmt.Fprintln(os.Stderr, "Error:", err)
			os.Exit(1)
		}
	case "hamqsl":
		// Pass an untyped nil (not a nil *Cache) so caching is skipped cleanly
		var store interface {
			Get(string) ([]byte, error)
			Put(string, []byte) error
		}
		if cacheErr == nil {
			store = fileCache
		}
		if err := cmd.NewHamQSLCommand(httpClient, store).Run(args); err != nil {
			fmt.Fprintln(os.Stderr, "Error:", err)
			os.Exit(1)
		}
	case "opencode-go":
		if err := cmd.RunOpenCodeGo(args); err != nil {
			fmt.Fprintln(os.Stderr, "Error:", err)
			os.Exit(1)
		}
	case "help":
		fmt.Println("Usage: api-get <function> [options]")
		fmt.Println("Available functions:")
		fmt.Println("  openrouter            - Get remaining OpenRouter credits")
		fmt.Println("  hamqsl [flags]        - Get HamQSL solar data (--sfi, --kindex, --aindex)")
		fmt.Println("  opencode-go [flags]   - Get OpenCode Go usage (--rolling5h, --weekly, --monthly, --json)")
		fmt.Println("                          window value: --field percent (default), reset, or status")
		fmt.Println("API keys are read from the environment first, then " + helpConfigPath() + ":")
		fmt.Println("  OPENROUTER_API_KEY    openrouter")
		fmt.Println("  OPENCODE_GO_API_KEY   opencode-go (falls back to OPENCODE_API_KEY)")
		fmt.Println("Keys are never accepted as command-line arguments.")
		os.Exit(0)
	default:
		fmt.Fprintf(os.Stderr, "Unknown function: %s\n", function)
		fmt.Fprintln(os.Stderr, "Available functions: openrouter, hamqsl, opencode-go")
		os.Exit(1)
	}
}

// helpConfigPath names the credential file in `api-get help`, falling back to
// the documented default when the user config directory cannot be resolved.
func helpConfigPath() string {
	path, err := credentials.DefaultConfigPath()
	if err != nil {
		return "~/.config/api-get/config.toml"
	}
	return path
}
