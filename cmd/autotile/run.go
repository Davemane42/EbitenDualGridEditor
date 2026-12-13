package main

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
)

const rootUsage = `Usage: autotile <command> [options]

Commands:
  generate   Generate a 4xN dual-grid sheet from a source tile and mask.
  convert    Convert source artwork using a version 1 quadrant layout.

Run "autotile <command> --help" for command options.
`

type usageError struct {
	message string
}

func (e *usageError) Error() string {
	return e.message
}

func usagef(format string, args ...any) error {
	return &usageError{message: fmt.Sprintf(format, args...)}
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, rootUsage)
		return 2
	}
	command := args[0]
	switch command {
	case "help", "-h", "--help":
		fmt.Fprint(stdout, rootUsage)
		return 0
	case "generate", "convert":
	default:
		fmt.Fprintf(stderr, "autotile: unknown command %q\n\n%s", command, rootUsage)
		return 2
	}

	var err error
	switch command {
	case "generate":
		err = runGenerate(args[1:], stdout)
	case "convert":
		err = runConvert(args[1:], stdout)
	}
	if err == nil {
		return 0
	}
	var ue *usageError
	if errors.As(err, &ue) {
		fmt.Fprintf(stderr, "autotile %s: %s\n", command, ue.message)
		return 2
	}
	fmt.Fprintf(stderr, "autotile %s: %v\n", command, err)
	return 1
}

func hasHelp(args []string) bool {
	for _, arg := range args {
		if arg == "-h" || arg == "--help" {
			return true
		}
	}
	return false
}

func validatePNGOutput(path string) error {
	extension := strings.ToLower(filepath.Ext(path))
	if extension != "" && extension != ".png" {
		return usagef("unsupported output extension %q; output must be .png", extension)
	}
	return nil
}
