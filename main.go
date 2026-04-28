package main

import (
	"fmt"
	"os"

	"api-get/cmd"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: api-get <function> [options]")
		fmt.Fprintln(os.Stderr, "Available functions: openrouter, hamqsl")
		os.Exit(1)
	}

	function := os.Args[1]
	args := os.Args[2:]

	switch function {
	case "openrouter":
		cmd.RunOpenRouter(args)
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
