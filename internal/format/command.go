package format

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/nieomylnieja/goform/internal/exclude"
	"github.com/nieomylnieja/goform/internal/gitdiff"
)

// RunCommand runs the fmt subcommand and returns its exit code.
func RunCommand(args []string) int {
	flags := flag.NewFlagSet("goform fmt", flag.ContinueOnError)
	write := flags.Bool("w", false, "write formatted source back to the source files")
	var excluded exclude.Patterns
	flags.Func("exclude", "exclude files matching path `regexp` (repeatable)", excluded.Add)
	var changed gitdiff.Lines
	flags.Func("since", "format only lines changed since the merge base of HEAD and Git ref", func(ref string) error {
		var err error
		changed, err = gitdiff.Since(ref)
		return err
	})
	flags.Usage = func() {
		_, _ = fmt.Fprint(
			flags.Output(),
			"Usage: goform fmt [path]\n"+
				"       goform fmt -w path\n"+
				"Format Go source from a file, directory tree, or standard input. Print the result by default.\n",
		)
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); errors.Is(err, flag.ErrHelp) {
		return 0
	} else if err != nil {
		return 2
	}
	name, ok := validateFormatArgs(flags, *write)
	if !ok {
		return 2
	}
	if changed != nil && (name == "" || name == "-") {
		_, _ = fmt.Fprintln(flags.Output(), "goform fmt: -since requires a path")
		return 2
	}
	if err := formatPath(name, *write, changed, excluded); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

func validateFormatArgs(flags *flag.FlagSet, write bool) (name string, ok bool) {
	if flags.NArg() > 1 {
		flags.Usage()
		return "", false
	}
	name = flags.Arg(0)
	if write && (name == "" || name == "-") {
		_, _ = fmt.Fprintln(flags.Output(), "goform fmt: -w requires a path")
		return "", false
	}
	return name, true
}

func formatPath(name string, write bool, changed gitdiff.Lines, excluded exclude.Patterns) error {
	if name == "" || name == "-" {
		return formatInput(name, write, nil)
	}

	var formatErrs []error
	walkErr := filepath.WalkDir(name, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		skip, err := excluded.Match(path)
		if err != nil {
			return err
		}
		if skip {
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
		if err := formatInput(path, write, changed); err != nil {
			formatErrs = append(formatErrs, err)
		}
		return nil
	})
	return errors.Join(append(formatErrs, walkErr)...)
}

func formatInput(name string, write bool, changed gitdiff.Lines) error {
	var ranges []gitdiff.Range
	if changed != nil {
		absolute, err := gitdiff.SourcePath(name)
		if err != nil {
			return err
		}
		ranges = changed[absolute]
		if len(ranges) == 0 {
			return nil
		}
	}
	if write {
		info, err := os.Stat(name)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%s: -w requires a regular file", name)
		}
	}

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
	formatted, err := formatLines(src, ranges)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if !write {
		_, err = os.Stdout.Write(formatted)
		return err
	}
	if bytes.Equal(src, formatted) {
		return nil
	}
	return rewriteFile(name, src, formatted)
}

func rewriteFile(path string, original, formatted []byte) (err error) {
	// Write through the existing file to preserve its hard links and permissions.
	// #nosec G304 -- The caller supplies the path to the file to format.
	file, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	var backupPath string
	var restoreErr error
	defer func() {
		closeErr := file.Close()
		err = errors.Join(err, closeErr)
		if backupPath == "" {
			return
		}
		if restoreErr != nil || closeErr != nil {
			err = fmt.Errorf("%w (original saved in %s)", err, backupPath)
			return
		}
		err = errors.Join(err, os.Remove(backupPath))
	}()

	current, err := io.ReadAll(file)
	if err != nil {
		return err
	}
	if !bytes.Equal(current, original) {
		return fmt.Errorf("%s changed during formatting", path)
	}

	backup, err := os.CreateTemp("", "goform-backup-*")
	if err != nil {
		return err
	}
	_, err = backup.Write(original)
	if err := errors.Join(err, backup.Close()); err != nil {
		return errors.Join(err, os.Remove(backup.Name()))
	}
	backupPath = backup.Name()

	err = writeSource(file, formatted)
	if err != nil {
		restoreErr = writeSource(file, original)
	}
	return errors.Join(err, restoreErr)
}

func writeSource(file *os.File, source []byte) error {
	if _, err := file.WriteAt(source, 0); err != nil {
		return err
	}
	if err := file.Truncate(int64(len(source))); err != nil {
		return err
	}
	return file.Sync()
}
