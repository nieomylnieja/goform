package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestFormatDot(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "goform.exe")
	// #nosec G204 -- The test supplies the build output path.
	build := exec.CommandContext(t.Context(), "go", "build", "-o", binary, ".")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build goform: %v\n%s", err, output)
	}

	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "nested"), 0o700); err != nil {
		t.Fatal(err)
	}
	parameter := strings.Repeat("a", 110) + " int"
	rootSource := "package root\n\nfunc f(" + parameter + ") {}\n"
	const nestedSource = "package nested\n"
	for name, source := range map[string]string{
		"main.go":                          rootSource,
		filepath.Join("nested", "file.go"): nestedSource,
		"notes.txt":                        "not Go source",
		".hidden.go":                       "not Go source",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(source), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	wantRoot := "package root\n\nfunc f(\n\t" + parameter + ",\n) {}\n"
	checkDotOutput(t, binary, dir, wantRoot+nestedSource)

	t.Run("symlinked source", func(t *testing.T) {
		linkDir := t.TempDir()
		err := os.Symlink(filepath.Join(dir, "main.go"), filepath.Join(linkDir, "link.go"))
		if err != nil {
			if runtime.GOOS == "windows" {
				t.Skipf("could not create source symlink: %v", err)
			}
			t.Fatal(err)
		}
		checkDotOutput(t, binary, linkDir, wantRoot)
	})
}

func checkDotOutput(t *testing.T, binary, dir, want string) {
	t.Helper()

	// #nosec G204 -- The test runs the binary it just built.
	cmd := exec.CommandContext(t.Context(), binary, "fmt", ".")
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	output, err := cmd.Output()
	if err != nil || stderr.Len() != 0 {
		t.Fatalf("goform fmt .: %v\n%s", err, &stderr)
	}
	if string(output) != want {
		t.Fatalf("goform fmt . output differs\nwant:\n%s\ngot:\n%s", want, output)
	}
}
