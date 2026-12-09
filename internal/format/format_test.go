package format_test

import (
	"go/format"
	"os"
	"strings"
	"testing"

	goform "github.com/nieomylnieja/goform/internal/format"
)

func TestWrapFunctions(t *testing.T) {
	data, err := os.ReadFile("testdata/wrap-functions.md")
	if err != nil {
		t.Fatal(err)
	}

	_, cases, ok := strings.Cut(string(data), "\n## ")
	if !ok {
		t.Fatal("no test cases in testdata/wrap-functions.md")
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

			gofmt, err := format.Source(got)
			if err != nil || string(gofmt) != want {
				t.Fatalf("gofmt output differs\nwant:\n%s\ngot:\n%s\nerror: %v", want, gofmt, err)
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
