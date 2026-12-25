package main

import (
	"fmt"
	"os"

	"github.com/dipak/torem/internal/cli"
	"github.com/dipak/torem/internal/mcp"
	"github.com/dipak/torem/internal/store"
	"github.com/dipak/torem/internal/tui"
)

func main() {
	s, err := store.New("")
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to initialize store: %v\n", err)
		os.Exit(1)
	}

	args := os.Args[1:]
	if len(args) == 0 {
		if err := s.SeedIfEmpty(); err != nil {
			fmt.Fprintf(os.Stderr, "failed to seed workspace: %v\n", err)
			os.Exit(1)
		}
		if err := tui.Run(s); err != nil {
			fmt.Fprintf(os.Stderr, "tui error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if args[0] == "mcp" {
		srv := mcp.NewServer(s)
		if err := srv.ServeStdio(); err != nil {
			fmt.Fprintf(os.Stderr, "mcp server error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if args[0] == "tui" {
		if err := s.SeedIfEmpty(); err != nil {
			fmt.Fprintf(os.Stderr, "failed to seed workspace: %v\n", err)
			os.Exit(1)
		}
		if err := tui.Run(s); err != nil {
			fmt.Fprintf(os.Stderr, "tui error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	os.Exit(cli.Run(s, args))
}
