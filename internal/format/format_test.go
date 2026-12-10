package format_test

import (
	"io/fs"
	"os"
	"strings"
	"testing"

	goform "github.com/nieomylnieja/goform/internal/format"
)

func TestWrapFunctions(t *testing.T) {
	testFormatFixture(t, "wrap-functions.md")
}

func TestSplitStructLiterals(t *testing.T) {
	testFormatFixture(t, "split-struct-literals.md")
}

func TestSplitBooleanExpressions(t *testing.T) {
	testFormatFixture(t, "split-boolean-expressions.md")
}

func testFormatFixture(t *testing.T, name string) {
	t.Helper()

	data, err := fs.ReadFile(os.DirFS("testdata"), name)
	if err != nil {
		t.Fatal(err)
	}

	_, cases, ok := strings.Cut(string(data), "\n## ")
	if !ok {
		t.Fatalf("no test cases in %s", name)
	}
	for section := range strings.SplitSeq(cases, "\n## ") {
		name, body, _ := strings.Cut(section, "\n")
		t.Run(name, func(t *testing.T) {
			const header = "package p\n\n"
			input := header + readGoBlock(t, body, "Input")
			want := header + readGoBlock(t, body, "Want")
			got, err := goform.Format([]byte(input))
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != want {
				t.Fatalf("Format output differs\nwant:\n%s\ngot:\n%s", want, got)
			}

			again, err := goform.Format(got)
			if err != nil || string(again) != want {
				t.Fatalf("second pass differs\nwant:\n%s\ngot:\n%s\nerror: %v", want, again, err)
			}
		})
	}
}

func TestFormatRejectsInvalidGo(t *testing.T) {
	if _, err := goform.Format([]byte("package p\nfunc f(")); err == nil {
		t.Fatal("Format accepted invalid Go")
	}
}

func readGoBlock(t *testing.T, section, label string) string {
	t.Helper()

	_, rest, ok := strings.Cut(section, "\n### "+label+"\n\n```go\n")
	if !ok {
		t.Fatalf("missing Go block under %s", label)
	}
	code, _, ok := strings.Cut(rest, "\n```\n")
	if !ok {
		t.Fatalf("unclosed Go block under %s", label)
	}
	return code + "\n"
}
