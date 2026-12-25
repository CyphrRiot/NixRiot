package main

import (
	"fmt"
	"os"

	"nixriot/commands"
)

// Injected at build time via Nix ldflags:
//
//	-X main.version=$(VERSION)
var version = "dev"

func main() {
	registry := commands.NewRegistry()
	commands.RegisterAll(registry)

	if len(os.Args) >= 2 {
		cmdName := os.Args[1]
		if cmdName == "--version" {
			fmt.Println("nixriot", version)
			os.Exit(0)
		}
		var args []string
		if len(os.Args) > 2 {
			args = os.Args[2:]
		}
		code := registry.Dispatch(cmdName, args)
		if code >= 0 {
			os.Exit(code)
		}
	}

	fmt.Fprint(os.Stderr, registry.Usage(version))
	os.Exit(1)
}
