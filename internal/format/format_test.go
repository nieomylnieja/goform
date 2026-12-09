package format_test

import (
	"go/format"
	"strings"
	"testing"

	goform "github.com/nieomylnieja/goform/internal/format"
)

func TestWrapFunctions(t *testing.T) {
	const method = "func (r *Repository) GetOverviewState("
	const params = "ctx context.Context, accountID string, livemode bool, organization, tierName string"
	const results = "(models.OverviewState, error) {}\n"
	const wrappedMethod = `func (r *Repository) GetOverviewState(
	ctx context.Context,
	accountID string,
	livemode bool,
	organization string,
	tierName string,
) (models.OverviewState, error) {
}
`
	const shortLists = `func f() (int, error) {
	target("short", func() {
		x()
	})
	return 0, nil
}
`
	const commentedResults = `func f() (
	int, // quantity
	error,
) {
	return 0, nil
}
`
	longType := "somepackage." + strings.Repeat("LongName", 11)
	longArg := strings.Repeat("x", 100)
	suffixArg := strings.Repeat("x", 84)
	conditionArg := strings.Repeat("x", 91)
	widthArg := strings.Repeat("\u00e9", 104)
	atLimit := `func f() {
	call("` + widthArg + `")
}
`

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "long method signature",
			input: method + params + ") " + results,
			want:  wrappedMethod,
		},
		{
			name:  "packed parameters",
			input: method + "\n" + params + ",\n) " + results,
			want:  wrappedMethod,
		},
		{
			name: "grouped parameters",
			input: method + `
	ctx context.Context,
	accountID string,
	livemode bool,
	organization, tierName string,
) ` + results,
			want: wrappedMethod,
		},
		{
			name:  "move short results back inline",
			input: method + params + ") (\n\tmodels.OverviewState,\n\terror,\n) {}\n",
			want:  wrappedMethod,
		},
		{
			name:  "already wrapped method",
			input: wrappedMethod,
			want:  wrappedMethod,
		},
		{
			name: "long grouped results after wrapping inputs",
			input: `func f(ctx context.Context) (first, second ` + longType + `, err error) {}
`,
			want: `func f(
	ctx context.Context,
) (
	first ` + longType + `,
	second ` + longType + `,
	err error,
) {
}
`,
		},
		{
			name: "long results without inputs",
			input: `func f() (` + longType + `, ` + longType + `) {}
`,
			want: `func f() (
	` + longType + `,
	` + longType + `,
) {
}
`,
		},
		{
			name:  "preserve multiline results with a comment",
			input: commentedResults,
			want:  commentedResults,
		},
		{
			name: "expand a shared multiline type",
			input: `func f(
	first, second interface {
		// Keep this comment with the original type.
		Method()
	},
) {}
`,
			want: `func f(
	first interface {
		Method()
	},
	second interface {
		// Keep this comment with the original type.
		Method()
	},
) {
}
`,
		},
		{
			name: "generic method parameters",
			input: `func (r Repository) Generic[Value any](
	first, second string,
) Value {
	panic(first + second)
}
`,
			want: `func (r Repository) Generic[Value any](
	first string,
	second string,
) Value {
	panic(first + second)
}
`,
		},
		{
			name: "function type parameters",
			input: `type Callback func(
	ctx context.Context, first, second string,
) error
`,
			want: `type Callback func(
	ctx context.Context,
	first string,
	second string,
) error
`,
		},
		{
			name: "long function literal parameters",
			input: `var f = func(first, second ` + longType + `, ctx context.Context) error { return nil }
`,
			want: `var f = func(
	first ` + longType + `,
	second ` + longType + `,
	ctx context.Context,
) error {
	return nil
}
`,
		},
		{
			name: "long call with nested call and variadic argument",
			input: `func f() {
	target("` + longArg + `", nested(1), rest...)
}
`,
			want: `func f() {
	target(
		"` + longArg + `",
		nested(1),
		rest...,
	)
}
`,
		},
		{
			name: "short call after a wrapped call",
			input: `var a, b = target("` + longArg + `", nested(1)), short(1)
`,
			want: `var a, b = target(
	"` + longArg + `",
	nested(1),
), short(1)
`,
		},
		{
			name: "short call before a wrapped call with argument labels",
			input: `var a, b = short(1), target("` + longArg + `", /* timeout */ 5, /* retry */ 2)
`,
			want: `var a, b = short(1), target(
	"` + longArg + `",
	/* timeout */ 5,
	/* retry */ 2,
)
`,
		},
		{
			name: "partially wrapped call with comments",
			input: `func f() {
	target(/* first */ 1, 2, // second
		rest /* spread */ ...)
}
`,
			want: `func f() {
	target(
		/* first */ 1,
		2, // second
		rest /* spread */ ...,
	)
}
`,
		},
		{
			name: "statement suffix takes call over the limit",
			input: `func f() {
	if err := check("` + suffixArg + `", 1, 2); err != nil {
		panic(err)
	}
}
`,
			want: `func f() {
	if err := check(
		"` + suffixArg + `",
		1,
		2,
	); err != nil {
		panic(err)
	}
}
`,
		},
		{
			name: "empty call suffix takes condition over the limit",
			input: `func f() bool {
	return check("` + conditionArg + `") && healthy()
}
`,
			want: `func f() bool {
	return check(
		"` + conditionArg + `",
	) && healthy()
}
`,
		},
		{
			name: "wrapped call suffix takes condition over the limit",
			input: `func f() bool {
	return check("` + conditionArg + `") && healthy(
		1,
	)
}
`,
			want: `func f() bool {
	return check(
		"` + conditionArg + `",
	) && healthy(
		1,
	)
}
`,
		},
		{
			name:  "indented Unicode call at 120 columns",
			input: atLimit,
			want:  atLimit,
		},
		{
			name: "indented Unicode call at 121 columns",
			input: `func f() {
	call("` + widthArg + `x")
}
`,
			want: `func f() {
	call(
		"` + widthArg + `x",
	)
}
`,
		},
		{
			name:  "short call with a multiline function argument",
			input: shortLists,
			want:  shortLists,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			const header = "package p\n\n"
			want := header + tt.want
			got, err := goform.Source([]byte(header + tt.input))
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != want {
				t.Fatalf("Source output differs\nwant:\n%s\ngot:\n%s", want, got)
			}

			again, err := goform.Source(got)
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

func TestSourceRejectsInvalidGo(t *testing.T) {
	if _, err := goform.Source([]byte("package p\nfunc f(")); err == nil {
		t.Fatal("Source accepted invalid Go")
	}
}
