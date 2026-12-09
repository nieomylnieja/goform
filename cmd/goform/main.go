// Command goform provides tools for Go source files.
package main

import (
	"fmt"
	"os"

	"github.com/nieomylnieja/goform/internal/format"
	"github.com/nieomylnieja/goform/internal/lint"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	const usage = "Usage: goform <command>\n\nCommands:\n" +
		"  fmt   Format Go source files\n" +
		"  lint  Check Go packages\n"
	if len(args) == 0 {
		fmt.Fprint(os.Stderr, usage)
		return 2
	}
	switch args[0] {
	case "fmt":
		return format.RunCommand(args[1:])
	case "lint":
		lint.RunCommand(args[1:])
		return 0
	case "-h", "--help":
		if _, err := fmt.Fprint(os.Stdout, usage); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	default:
		fmt.Fprintf(os.Stderr, "goform: unknown command %q\n", args[0])
		fmt.Fprint(os.Stderr, usage)
		return 2
	}
}
