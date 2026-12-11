package format_test

import (
	"io/fs"
	"os"
	"strings"
	"testing"

	goform "github.com/nieomylnieja/goform/internal/format"
)

func TestWrapFunctions(t *testing.T) {
	testFormatFixture(t, "wrapFunctions.md")
}

func TestSplitStructLiterals(t *testing.T) {
	testFormatFixture(t, "splitStructLiterals.md")
}

func TestSplitStructLiteralsPreservesCRLF(t *testing.T) {
	input := "package p\r\n\r\nvar config = &Config{Value: \"1234567890123456789012345678901234567890123\"}\r\n"
	want := "package p\r\n\r\nvar config = &Config{\r\n" +
		"\tValue: \"1234567890123456789012345678901234567890123\",\r\n}\r\n"
	got, err := goform.Format([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Fatalf("Format output differs\nwant: %q\ngot:  %q", want, got)
	}
	again, err := goform.Format(got)
	if err != nil || string(again) != want {
		t.Fatalf("second pass differs\nwant: %q\ngot:  %q\nerror: %v", want, again, err)
	}
}

func TestSplitBooleanExpressions(t *testing.T) {
	testFormatFixture(t, "splitBooleanExpressions.md")
}

func TestIfElseToSwitch(t *testing.T) {
	testFormatFixture(t, "ifElseToSwitch.md")
}

func TestReturnIfsToSwitch(t *testing.T) {
	testFormatFixture(t, "returnIfsToSwitch.md")
}

func TestReturnIfsToSwitchPreservesCRLF(t *testing.T) {
	input := "package p\r\n\r\nfunc f(n string) string {\r\n" +
		"\tif n == `first\r\n\tsecond` {\r\n\t\treturn `first\r\n\tsecond`\r\n\t}\r\n" +
		"\t// Next guard.\r\n\tif n == \"other\" { return n }\r\n\tif n == \"last\" { return n }\r\n" +
		"\treturn \"\"\r\n}\r\n"
	want := "package p\r\n\r\nfunc f(n string) string {\r\n" +
		"\tswitch {\r\n\tcase n == `first\r\n\tsecond`:\r\n\t\treturn `first\r\n\tsecond`\r\n" +
		"\t// Next guard.\r\n\tcase n == \"other\":\r\n\t\treturn n\r\n\tcase n == \"last\":\r\n\t\treturn n\r\n" +
		"\t}\r\n\treturn \"\"\r\n}\r\n"
	got, err := goform.Format([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Fatalf("Format output differs\nwant: %q\ngot:  %q", want, got)
	}
	again, err := goform.Format(got)
	if err != nil || string(again) != want {
		t.Fatalf("second pass differs\nwant: %q\ngot:  %q\nerror: %v", want, again, err)
	}
}

func TestIfElseToSwitchPreservesCRLF(t *testing.T) {
	input := "package p\r\n\r\nfunc f(value string) string {\r\n" +
		"\tif value == `first\r\n\tsecond` {\r\n\t\treturn `first\r\n\tsecond`\r\n" +
		"\t} else /* hello\r\n  world */ // after else\r\n\t{\r\n\t\treturn \"last\"\r\n\t}\r\n}\r\n"
	want := "package p\r\n\r\nfunc f(value string) string {\r\n" +
		"\tswitch value {\r\n\tcase `first\r\n\tsecond`:\r\n\t\treturn `first\r\n\tsecond`\r\n" +
		"\t/* hello\r\n  world */\r\n\t// after else\r\n\tdefault:\r\n\t\treturn \"last\"\r\n\t}\r\n}\r\n"
	got, err := goform.Format([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Fatalf("Format output differs\nwant: %q\ngot:  %q", want, got)
	}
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
