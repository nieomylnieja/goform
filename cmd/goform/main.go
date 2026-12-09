// Command goform provides tools for Go source files.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/nieomylnieja/goform/internal/format"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	const usage = "Usage: goform <command>\n\nCommands:\n  fmt  Format Go source files\n"
	if len(args) == 0 {
		fmt.Fprint(os.Stderr, usage)
		return 2
	}
	switch args[0] {
	case "fmt":
		return runFormat(args[1:])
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

func runFormat(args []string) int {
	flags := flag.NewFlagSet("goform fmt", flag.ContinueOnError)
	flags.Usage = func() {
		_, _ = fmt.Fprint(
			flags.Output(),
			"Usage: goform fmt [path]\n"+
				"Format Go source from a file, directory tree, or standard input and write to standard output.\n",
		)
	}
	if err := flags.Parse(args); errors.Is(err, flag.ErrHelp) {
		return 0
	} else if err != nil {
		return 2
	}
	if flags.NArg() > 1 {
		flags.Usage()
		return 2
	}
	if err := formatPath(flags.Arg(0)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

func formatPath(name string) error {
	if name == "" || name == "-" {
		return formatInput(name)
	}

	var formatErrs []error
	walkErr := filepath.WalkDir(name, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		if path != name {
			if strings.HasPrefix(entry.Name(), ".") || filepath.Ext(entry.Name()) != ".go" {
				return nil
			}
			info, err := os.Stat(path)
			if err != nil {
				formatErrs = append(formatErrs, err)
				return nil
			}
			if !info.Mode().IsRegular() {
				return nil
			}
		}
		if err := formatInput(path); err != nil {
			formatErrs = append(formatErrs, err)
		}
		return nil
	})
	return errors.Join(append(formatErrs, walkErr)...)
}

func formatInput(name string) error {
	var src []byte
	var err error
	if name == "" || name == "-" {
		name = "<stdin>"
		src, err = io.ReadAll(os.Stdin)
	} else {
		// #nosec G304 -- The caller supplies the path to the input file.
		src, err = os.ReadFile(name)
	}
	if err != nil {
		return err
	}
	formatted, err := format.Format(src)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	_, err = os.Stdout.Write(formatted)
	return err
}
