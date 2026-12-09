package main_test

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestFormatCommand(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "goform.exe")
	// #nosec G204 -- The build writes to the test's temporary directory.
	build := exec.CommandContext(t.Context(), "go", "build", "-o", bin, ".")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build goform: %v\n%s", err, output)
	}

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
			stdout, stderr := runGoform(t, bin, nil, tt.wantExit, append(args, path)...)
			if tt.wantExit != 0 && !strings.Contains(stderr, file) {
				t.Errorf("stderr = %q, want an error for %s", stderr, file)
			}
			if stdout != tt.wantStdout {
				t.Errorf("stdout = %q, want %q", stdout, tt.wantStdout)
			}
			// #nosec G304 -- The path is in the test's temporary directory.
			got, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.wantFile {
				t.Errorf("file contents = %q, want %q", got, tt.wantFile)
			}
		})
	}

	t.Run("write requires a file", func(t *testing.T) {
		for _, args := range [][]string{{"fmt", "-w"}, {"fmt", "-w", "-"}} {
			stdout, stderr := runGoform(t, bin, strings.NewReader(input), 2, args...)
			if stderr != "goform fmt: -w requires a file path\n" {
				t.Errorf("goform %v: stderr = %q, want a file path error", args, stderr)
			}
			if stdout != "" {
				t.Errorf("goform %v: stdout = %q, want empty output", args, stdout)
			}
		}
	})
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

func runGoform(t *testing.T, bin string, stdin io.Reader, wantExit int, args ...string) (stdout, stderr string) {
	t.Helper()
	// #nosec G204 -- The test builds the binary and supplies the arguments.
	cmd := exec.CommandContext(t.Context(), bin, args...)
	cmd.Stdin = stdin
	var diagnostics bytes.Buffer
	cmd.Stderr = &diagnostics
	output, err := cmd.Output()
	if got := cmd.ProcessState.ExitCode(); got != wantExit {
		t.Fatalf("goform %v: exit = %d, want %d: %v\n%s", args, got, wantExit, err, &diagnostics)
	}
	return string(output), diagnostics.String()
}
