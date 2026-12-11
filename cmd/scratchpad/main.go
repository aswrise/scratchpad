package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/wangshi/scratchpad/internal/app"
	"github.com/wangshi/scratchpad/internal/cli"
	"github.com/wangshi/scratchpad/internal/store"
)

func main() {
	dir, args := parseGlobalDir(os.Args[1:])

	s, err := store.Open(dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "scratchpad: %v\n", err)
		os.Exit(1)
	}

	if len(args) == 0 {
		if err := app.Run(s); err != nil {
			fmt.Fprintf(os.Stderr, "scratchpad: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if err := cli.Run(s, args); err != nil {
		fmt.Fprintf(os.Stderr, "scratchpad: %v\n", err)
		os.Exit(1)
	}
}

func parseGlobalDir(args []string) (string, []string) {
	var dir string
	var rest []string
	for i := 0; i < len(args); i++ {
		if args[i] == "--dir" && i+1 < len(args) {
			dir = args[i+1]
			i++
			continue
		}
		if strings.HasPrefix(args[i], "--dir=") {
			dir = strings.TrimPrefix(args[i], "--dir=")
			continue
		}
		rest = append(rest, args[i])
	}
	return dir, rest
}
