# goform

goform is a collection of my personal and opinionated linter and formatter rules.

## Rules

| Rule                            | Type   | Behavior                                                                                                                                       |
|---------------------------------|--------|------------------------------------------------------------------------------------------------------------------------------------------------|
| Wrap calls and signatures       | format | Uses a 120-column limit and puts each wrapped argument, parameter, or result on its own line.                                                  |
| Split multiline struct literals | format | Puts each field of a multiline struct literal on its own line and preserves single-line literals at any width.                                 |
| Split boolean expressions       | format | Puts each operand of a multiline logical expression on its own line.                                                                           |
| `assertcheck`                   | lint   | Flags three or more consecutive Testify assertions on fields of one struct or entries of one map. Suggests one assertion for the whole value.  |
| `namedreturns`                  | lint   | Requires a name for each result in signatures with three or more results. Blank identifiers (`_`) do not count as names.                       |
| `valuereceiver`                 | lint   | Prefers value receivers for small structs whose methods only read their fields.                                                                |

The struct rule uses type information from the input file. If it cannot resolve
a type, it splits a multiline literal when every element has an identifier key.

`valuereceiver` checks structs up to 128 bytes on the target architecture in each
analyzed package variant. It checks both pointer and value methods across files.
If any method writes a field or needs the receiver's pointer, it skips the type.
Calls between the type's own methods are allowed when all methods pass the checks.

For structs with fields, the rule skips uncertain calls and writes through other
references. Basic built-ins, type conversions, and writes to local values are
allowed. Channel operations and iterator calls are skipped. Receiver aliases and
captured receivers also prevent findings. The rule skips locks, imported struct
fields, and nonempty generic structs. Generated methods affect the decision but
are not reported. The rule has no automatic fix. Mixed receiver checks belong to
`recvcheck`.

## Install

```sh
go install github.com/nieomylnieja/goform/cmd/goform@latest
```

## Usage

This project assumes your formatting workflow uses `gofmt`, `gofumpt`, `golines`,
and `goimports`. Run those tools before `goform fmt`.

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

Run `goform lint` from a Go module to check the current package, including its tests.
Pass Go package patterns to check other packages.

```sh
goform lint ./...
```

## Tests

Run the unit and CLI suites in the Devbox environment:

```sh
devbox run -- just test
```

The Bats suite checks general CLI behavior. Go unit tests cover individual rules.
Run only the CLI suite, or select tests by name:

```sh
devbox run -- just test-cli
devbox run -- just test-cli --filter 'fmt'
```

`just test-cli` builds the binary before it runs Bats.
