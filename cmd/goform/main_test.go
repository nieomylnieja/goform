package main_test

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestFormatCommand(t *testing.T) {
	bin := buildGoform(t)

	const input = "package example\n\n" +
		"func formatSettings(contextName string, accountName string, organizationName string, " +
		"deploymentName string, sourceName string) {}\n"
	const formatted = `package example

func formatSettings(
	contextName string,
	accountName string,
	organizationName string,
	deploymentName string,
	sourceName string,
) {}
`
	const invalid = "package example\nfunc broken(\n"

	for _, tt := range []struct {
		name       string
		flags      []string
		input      string
		wantFile   string
		wantStdout string
		wantExit   int
		hardLink   bool
	}{
		{name: "print file", input: input, wantFile: input, wantStdout: formatted},
		{name: "write file", flags: []string{"-w"}, input: input, wantFile: formatted},
		{name: "write through hard link", flags: []string{"-w"}, input: input, wantFile: formatted, hardLink: true},
		{name: "preserve invalid file", flags: []string{"-w"}, input: invalid, wantFile: invalid, wantExit: 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			file, path := testSourceFile(t, tt.input, tt.hardLink)
			args := append([]string{"fmt"}, tt.flags...)
			stdout, stderr := runGoform(t, bin, "", nil, tt.wantExit, append(args, path)...)
			if tt.wantExit != 0 && !strings.Contains(stderr, file) {
				t.Errorf("stderr = %q, want an error for %s", stderr, file)
			}
			if stdout != tt.wantStdout {
				t.Errorf("stdout = %q, want %q", stdout, tt.wantStdout)
			}
			checkSourceFile(t, file, tt.wantFile)
		})
	}

	t.Run("write requires a path", func(t *testing.T) {
		for _, args := range [][]string{{"fmt", "-w"}, {"fmt", "-w", "-"}} {
			stdout, stderr := runGoform(t, bin, "", strings.NewReader(input), 2, args...)
			if stderr != "goform fmt: -w requires a path\n" {
				t.Errorf("goform %v: stderr = %q, want a path error", args, stderr)
			}
			if stdout != "" {
				t.Errorf("goform %v: stdout = %q, want empty output", args, stdout)
			}
		}
	})

	t.Run("directory", func(t *testing.T) {
		testFormatDirectory(t, bin, input, formatted)
	})
}

func testFormatDirectory(t *testing.T, bin, input, formatted string) {
	t.Helper()

	const invalid = "not Go source"
	nestedInput := strings.Replace(input, "package example", "package nested", 1)
	nestedFormatted := strings.Replace(formatted, "package example", "package nested", 1)
	for _, tt := range []struct {
		name       string
		args       []string
		wantFiles  [2]string
		wantStdout string
	}{
		{
			name:       "print",
			args:       []string{"fmt", "."},
			wantFiles:  [2]string{input, nestedInput},
			wantStdout: formatted + nestedFormatted,
		},
		{
			name:      "write",
			args:      []string{"fmt", "-w", "."},
			wantFiles: [2]string{formatted, nestedFormatted},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			nested := filepath.Join(dir, "nested")
			if err := os.Mkdir(nested, 0o700); err != nil {
				t.Fatal(err)
			}
			file := filepath.Join(dir, "example.go")
			nestedFile := filepath.Join(nested, "example.go")
			for path, source := range map[string]string{
				file:                             input,
				nestedFile:                       nestedInput,
				filepath.Join(dir, ".hidden.go"): invalid,
				filepath.Join(dir, "notes.txt"):  invalid,
			} {
				if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
					t.Fatal(err)
				}
			}

			stdout, stderr := runGoform(t, bin, dir, nil, 0, tt.args...)
			if stdout != tt.wantStdout || stderr != "" {
				t.Errorf("stdout = %q, want %q\nstderr = %q, want empty output", stdout, tt.wantStdout, stderr)
			}
			checkSourceFile(t, file, tt.wantFiles[0])
			checkSourceFile(t, nestedFile, tt.wantFiles[1])
		})
	}

	t.Run("symlinked source", func(t *testing.T) {
		file, _ := testSourceFile(t, input, false)
		dir := t.TempDir()
		if err := os.Symlink(file, filepath.Join(dir, "link.go")); err != nil {
			if runtime.GOOS == "windows" {
				t.Skipf("cannot create source symlink: %v", err)
			}
			t.Fatal(err)
		}
		stdout, stderr := runGoform(t, bin, dir, nil, 0, "fmt", ".")
		if stdout != formatted || stderr != "" {
			t.Errorf("stdout = %q, want %q\nstderr = %q, want empty output", stdout, formatted, stderr)
		}
	})
}

func TestLintCommand(t *testing.T) {
	bin := buildGoform(t)
	fixtures, err := filepath.Abs("../../internal/lint/testdata")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GO111MODULE", "off")
	t.Setenv("GOPATH", fixtures)
	dir := filepath.Join(fixtures, "src", "sample")

	t.Run("current package without findings", func(t *testing.T) {
		stdout, stderr := runGoform(t, bin, dir, nil, 0, "lint")
		if stdout != "" || stderr != "" {
			t.Errorf("lint printed output for a clean package\nstdout: %s\nstderr: %s", stdout, stderr)
		}
	})

	t.Run("pattern finds diagnostics in child package tests", func(t *testing.T) {
		stdout, stderr := runGoform(t, bin, dir, nil, 3, "lint", "./...")
		if stdout != "" {
			t.Errorf("stdout = %q, want empty output", stdout)
		}
		if !strings.Contains(stderr, "checks_test.go:") ||
			!strings.Contains(stderr, "consider comparing the whole struct in one assertion") {
			t.Errorf("stderr = %q, want a struct diagnostic in checks_test.go", stderr)
		}
		if !strings.Contains(stderr, "consider comparing the whole map in one assertion") {
			t.Errorf("stderr = %q, want a map diagnostic", stderr)
		}
	})

	t.Run("disabled rule skips findings", func(t *testing.T) {
		stdout, stderr := runGoform(t, bin, dir, nil, 0, "lint", "-assertcheck=false", "./...")
		if stdout != "" || stderr != "" {
			t.Errorf("lint printed output with assertcheck disabled\nstdout: %s\nstderr: %s", stdout, stderr)
		}
	})

	t.Run("named returns analyzer is registered", func(t *testing.T) {
		stdout, stderr := runGoform(t, bin, dir, nil, 3, "lint", "namedreturns")
		if stdout != "" {
			t.Errorf("stdout = %q, want empty output", stdout)
		}
		if !strings.Contains(stderr, "namedreturns.go:") ||
			!strings.Contains(stderr, "signatures with three or more results must name each result") {
			t.Errorf("stderr = %q, want a namedreturns diagnostic", stderr)
		}
	})
}

func buildGoform(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "goform.exe")
	// #nosec G204 -- The build writes to the test's temporary directory.
	build := exec.CommandContext(t.Context(), "go", "build", "-o", bin, ".")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build goform: %v\n%s", err, output)
	}
	return bin
}

func testSourceFile(t *testing.T, input string, hardLink bool) (file, path string) {
	t.Helper()
	dir := t.TempDir()
	file = filepath.Join(dir, "example.go")
	if err := os.WriteFile(file, []byte(input), 0o600); err != nil {
		t.Fatal(err)
	}
	if !hardLink {
		return file, file
	}
	path = filepath.Join(dir, "linked.go")
	if err := os.Link(file, path); err != nil {
		t.Skipf("cannot create hard link: %v", err)
	}
	return file, path
}

func checkSourceFile(t *testing.T, path, want string) {
	t.Helper()
	// #nosec G304 -- The path is in the test's temporary directory.
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("%s contents = %q, want %q", path, got, want)
	}
}

func runGoform(t *testing.T, bin, dir string, stdin io.Reader, wantExit int, args ...string) (stdout, stderr string) {
	t.Helper()
	// #nosec G204 -- The test builds the binary and supplies the arguments.
	cmd := exec.CommandContext(t.Context(), bin, args...)
	cmd.Dir = dir
	cmd.Stdin = stdin
	var diagnostics bytes.Buffer
	cmd.Stderr = &diagnostics
	output, err := cmd.Output()
	if got := cmd.ProcessState.ExitCode(); got != wantExit {
		t.Fatalf("goform %v: exit = %d, want %d: %v\n%s", args, got, wantExit, err, &diagnostics)
	}
	return string(output), diagnostics.String()
}
