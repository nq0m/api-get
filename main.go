package main

import (
	"fmt"
	"os"

	"api-get/cmd"
	"api-get/internal/cache"
	"api-get/internal/client"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: api-get <function> [options]")
		fmt.Fprintln(os.Stderr, "Available functions: openrouter, hamqsl")
		os.Exit(1)
	}

	function := os.Args[1]
	args := os.Args[2:]

	// Create shared dependencies
	httpClient := client.NewDefaultClient()
	cache, _ := cache.NewCache()

	switch function {
	case "openrouter":
		cmd.RunOpenRouter(args)
	case "hamqsl":
		hamqslCmd := cmd.NewHamQSLCommand(httpClient, cache)
		hamqslCmd.Run(args)
	case "help":
		fmt.Println("Usage: api-get <function> [options]")
		fmt.Println("Available functions:")
		fmt.Println("  openrouter <api-key>  - Get remaining OpenRouter credits")
		fmt.Println("  hamqsl [flags]        - Get HamQSL solar data (--sfi, --kindex, --aindex)")
		os.Exit(0)
	default:
		fmt.Fprintf(os.Stderr, "Unknown function: %s\n", function)
		fmt.Fprintln(os.Stderr, "Available functions: openrouter, hamqsl")
		os.Exit(1)
	}
}
