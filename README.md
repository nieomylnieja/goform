# goform

goform is a collection of my personal and opinionated linter and formatter rules.

## Install

```sh
go install github.com/nieomylnieja/goform/cmd/goform@latest
```

## Usage

```sh
goform fmt example.go
goform fmt -w .
goform lint ./...
```

## Rules

| Rule                            | Type   | Behavior                                                                                                                                      |
|---------------------------------|--------|-----------------------------------------------------------------------------------------------------------------------------------------------|
| `wrapFunctions`                 | format | Puts each argument, parameter, or result on its own line when its list is already multiline.                                                  |
| `splitStructLiterals`           | format | Wraps nonempty literals over 60 characters, including the type and optional `&`. Puts each multiline field on its own line.                   |
| `splitBooleanExpressions`       | format | Puts each operand of a multiline logical expression on its own line.                                                                          |
| `ifElseToSwitch`                | format | Uses value switches for constant comparisons. Moves safe multiple initializers before a single switch.                                        |
| `returnIfsToSwitch`             | format | Converts three or more consecutive return-ending `if` statements into a switch. Uses value switches for constant comparisons.                 |
| `assertCheck`                   | lint   | Flags three or more consecutive Testify assertions on fields of one struct or entries of one map. Suggests one assertion for the whole value. |
| `fixtureData`                   | lint   | Flags inline constant strings in test files at 10 lines or 1024 bytes. Suggests reading or embedding a file from `testdata`.                  |
| `namedReturns`                  | lint   | Requires a name for each result in signatures with three or more results. Blank identifiers (`_`) do not count as names.                      |
| `receiverNames`                 | lint   | Requires one- or two-letter lowercase receiver names derived from the type's CamelCase words.                                                 |
| `structReturn`                  | lint   | Flags functions that return structs with three or more fields by value. Exempts methods that return their receiver's struct type.             |
| `valueReceiver`                 | lint   | Prefers value receivers for small structs whose methods only read their fields.                                                               |

`returnIfsToSwitch` uses a value switch for safe literal comparisons against one
variable. Constants must stay distinct across files and target architectures.
Other accepted runs use a tagless switch. It preserves condition order
and skips breaks that the new switch would capture.
It accepts comparisons, proven `bool` calls to imported functions,
and logical expressions built from these conditions.
Plain boolean variables and local calls stay unchanged because another file can
shadow predeclared boolean names. Defined or unresolved boolean types also stay
unchanged.
Initializers and `else` branches interrupt a run.

`splitStructLiterals` resolves types from the input file without loading imports.
For unresolved types, it treats literals with identifier keys as structs.
Imported positional structs can stay compact, and imported maps with identifier
keys can wrap.

## Command details

### Formatting

This project assumes your formatting workflow uses `gofmt`, `gofumpt`, `golines`,
and `goimports`. Run those tools before `goform fmt`.
`golines` controls line-length wrapping for calls and function signatures.

```sh
goform fmt example.go
goform fmt .
goform fmt < example.go
```

All three commands write the formatted source to standard output.
For a directory path, `goform fmt` searches subdirectories for `.go` files.
It includes symlinks to regular files and skips names that start with `.`.

Use `-w` to save the formatted source to the source files.

```sh
goform fmt -w example.go
goform fmt -w .
```

### Linting

Run `goform lint` from a Go module to check the current package, including its tests.
Pass Go package patterns to check other packages.

```sh
goform lint ./...
```

### Excluding files

Use `-exclude <regexp>` with either command to exclude files by path.
Repeat the flag to exclude files that match any of the expressions.
Patterns use Go regular expression syntax, as in golangci-lint path exclusions.
They match cleaned paths relative to the current working directory, with `/`
as the separator and no leading `./`. Use `^` and `$` to anchor a match.

```sh
goform fmt -exclude '(^|/)testdata/' -exclude '_test\.go$' -w .
goform lint -exclude '^internal/legacy/' ./...
```

The formatter skips matching files, including explicit file arguments, before
reading or writing their contents. It ignores exclusions for standard input.
Symlink files match their link paths. The linter filters findings by their
physical source paths, even when `//line` directives change displayed locations.
It still loads and analyzes complete packages, so package-loading and analysis
errors remain visible. Exclusions also apply with `-since`.

### Changes since a Git ref

Use `-since <ref>` to restrict either command to lines changed since the common
ancestor of `HEAD` and a Git ref:

```sh
goform fmt -since origin/main -w .
goform lint -since origin/main ./...
```

Git must be available, and both refs must exist locally with a common ancestor.
The comparison includes committed, staged, and unstaged changes, plus untracked
Go files that Git does not ignore. Deleted lines do not select adjacent lines.
Renamed files select only changed lines when Git recognizes the rename.

The formatter leaves unchanged lines intact. It skips a transformation if any
of its edits would touch an unchanged line. Lines produced by an accepted edit
remain eligible for later rules. With `-since`, `fmt` requires a file or directory
path and prints only changed files unless `-w` is set.
It skips symlink files because changes to a link do not describe source changes
in its target.

The linter still loads and analyzes complete packages, including their tests.
It reports only findings whose starting line changed. Package-loading and
analysis errors remain visible. Without a package pattern, `lint -since <ref>`
checks the current package.

## Development

Run `just format` to apply the configured Go formatters and goform's own
formatting rules. The goform step skips `testdata` to preserve intentional
test inputs and expected output.

Run `just check-goform` to lint all project packages, including tests, with the
local binary. `just check` includes this check in CI.
