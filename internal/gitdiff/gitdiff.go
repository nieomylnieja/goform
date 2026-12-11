// Package gitdiff identifies Go source lines changed since a Git merge base.
package gitdiff

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
)

// Range is an inclusive range of source line numbers.
type Range struct {
	Start, End int
}

// Lines maps absolute file paths to changed lines in the working tree.
type Lines map[string][]Range

// Since compares the merge base of HEAD and ref with the working tree.
// Untracked Go files that Git does not ignore count as entirely changed.
func Since(ref string) (Lines, error) {
	if ref == "" {
		return nil, errors.New("-since requires a nonempty Git ref")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	root, err := git(ctx, "", "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, err
	}
	dir := strings.TrimSuffix(string(root), "\n")
	commit, err := git(ctx, dir, "rev-parse", "--verify", "--end-of-options", ref+"^{commit}")
	if err != nil {
		return nil, err
	}
	base, err := git(ctx, dir, "merge-base", "HEAD", strings.TrimSpace(string(commit)))
	if err != nil {
		return nil, fmt.Errorf("find merge base of HEAD and %q: %w", ref, err)
	}
	patch, err := git(
		ctx,
		dir,
		"-c",
		"core.quotePath=true",
		"diff",
		"--no-ext-diff",
		"--no-textconv",
		"--no-color",
		"--no-relative",
		"--text",
		"--find-renames",
		"--unified=0",
		"--inter-hunk-context=0",
		"--src-prefix=a/",
		"--dst-prefix=b/",
		strings.TrimSpace(string(base)),
		"--",
		"*.go",
	)
	if err != nil {
		return nil, err
	}
	lines, err := parsePatch(dir, patch)
	if err != nil {
		return nil, err
	}
	for path := range lines {
		info, err := os.Lstat(path)
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			delete(lines, path)
		}
	}
	untracked, err := git(ctx, dir, "ls-files", "--others", "--exclude-standard", "-z", "--", "*.go")
	if err != nil {
		return nil, err
	}
	for name := range bytes.SplitSeq(untracked, []byte{0}) {
		if len(name) == 0 {
			continue
		}
		path := filepath.Join(dir, string(name))
		info, err := os.Lstat(path)
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			continue
		}
		lines[path] = []Range{{Start: 1, End: math.MaxInt}}
	}
	return lines, nil
}

// Contains reports whether a physical source position is on a changed line.
// The path must be absolute and must not reflect //line directives.
func (l Lines) Contains(path string, line int) bool {
	path, err := SourcePath(path)
	if err != nil {
		return false
	}
	for _, r := range l[path] {
		if r.Start <= line && line <= r.End {
			return true
		}
	}
	return false
}

// SourcePath resolves directory symlinks but keeps a symlink file distinct from its target.
func SourcePath(path string) (string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	dir, err := filepath.EvalSymlinks(filepath.Dir(absolute))
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, filepath.Base(absolute)), nil
}

func git(ctx context.Context, dir string, args ...string) ([]byte, error) {
	// #nosec G204 -- The executable is fixed and callers construct Git arguments without a shell.
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	// This variable overrides -U on the command line and could select unchanged context.
	cmd.Env = append(os.Environ(), "GIT_DIFF_OPTS=--unified=0")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return output, nil
}

func parsePatch(dir string, patch []byte) (Lines, error) {
	lines := make(Lines)
	var path string
	var inHunk bool
	for raw := range bytes.SplitSeq(patch, []byte{'\n'}) {
		line := string(raw)
		switch {
		case strings.HasPrefix(line, "diff --git "):
			path, inHunk = "", false
		case !inHunk && strings.HasPrefix(line, "+++ "):
			name := strings.TrimSuffix(strings.TrimPrefix(line, "+++ "), "\t")
			if strings.HasPrefix(name, `"`) {
				var err error
				name, err = strconv.Unquote(name)
				if err != nil {
					return nil, fmt.Errorf("parse Git path: %w", err)
				}
			}
			if name != "/dev/null" {
				path = filepath.Join(dir, strings.TrimPrefix(name, "b/"))
			}
		case strings.HasPrefix(line, "@@ "):
			inHunk = true
			if path == "" {
				continue
			}
			r, err := hunkRange(line)
			if err != nil {
				return nil, err
			}
			if r.End >= r.Start {
				lines[path] = append(lines[path], r)
			}
		}
	}
	return lines, nil
}

func hunkRange(line string) (Range, error) {
	fields := strings.Fields(line)
	if len(fields) < 4 {
		return Range{}, fmt.Errorf("invalid Git hunk: %s", line)
	}
	startText, countText, hasCount := strings.Cut(strings.TrimPrefix(fields[2], "+"), ",")
	start, err := strconv.Atoi(startText)
	if err != nil {
		return Range{}, fmt.Errorf("parse Git hunk: %w", err)
	}
	count := 1
	if hasCount {
		count, err = strconv.Atoi(countText)
		if err != nil {
			return Range{}, fmt.Errorf("parse Git hunk: %w", err)
		}
	}
	return Range{Start: start, End: start + count - 1}, nil
}
