package main

import (
	"fmt"
	"os"

	"api-get/cmd"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: api-get <function> [options]")
		fmt.Fprintln(os.Stderr, "Available functions: openrouter")
		os.Exit(1)
	}

	function := os.Args[1]
	args := os.Args[2:]

	var result string
	var err error

	switch function {
	case "openrouter":
		result, err = cmd.OpenRouter(args, nil)
	case "help":
		fmt.Println("Usage: api-get <function> [options]")
		fmt.Println("Available functions:")
		fmt.Println("  openrouter <api-key>  - Get remaining OpenRouter credits")
		os.Exit(0)
	default:
		fmt.Fprintf(os.Stderr, "Unknown function: %s\n", function)
		fmt.Fprintln(os.Stderr, "Available functions: openrouter")
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(result)
}
