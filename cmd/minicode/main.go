// MiniCode Go - A terminal AI coding assistant.
//
// Usage:
//
//	minicode                    # Interactive mode
//	minicode -p "your prompt"   # Single prompt mode
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/minicode/minicode-go/internal/cli"
)

func main() {
	prompt := flag.String("p", "", "Single prompt mode")
	flag.Parse()

	app, err := cli.NewApp()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	ctx := context.Background()

	if *prompt != "" {
		if err := app.RunSingle(ctx, *prompt); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if err := app.RunInteractive(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
