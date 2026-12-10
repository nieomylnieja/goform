# goform

goform is a collection of my personal and opinionated linter and formatter rules.

## Rules

| Rule                            | Type   | Behavior                                                                                                                                       |
|---------------------------------|--------|------------------------------------------------------------------------------------------------------------------------------------------------|
| Wrap calls and signatures       | format | Uses a 120-column limit and puts each wrapped argument, parameter, or result on its own line.                                                  |
| Split multiline struct literals | format | Puts each field of a multiline struct literal on its own line and preserves single-line literals at any width.                                 |
| Split boolean expressions       | format | Puts each operand of a multiline logical expression on its own line.                                                                           |
| Convert if/else to switch       | format | Uses value switches for constant comparisons. Moves safe multiple initializers before a single switch.                                         |
| `assertcheck`                   | lint   | Flags three or more consecutive Testify assertions on fields of one struct or entries of one map. Suggests one assertion for the whole value.  |
| `fixturedata`                   | lint   | Flags inline constant strings in test files at 10 lines or 1024 bytes. Suggests reading or embedding a file from `testdata`.                   |
| `namedreturns`                  | lint   | Requires a name for each result in signatures with three or more results. Blank identifiers (`_`) do not count as names.                       |
| `receivernames`                 | lint   | Requires one- or two-letter lowercase receiver names derived from the type's CamelCase words.                                                  |
| `structreturn`                  | lint   | Flags functions that return structs with three or more fields by value. Exempts methods that return their receiver's struct type.              |
| `valuereceiver`                 | lint   | Prefers value receivers for small structs whose methods only read their fields.                                                                |

The struct rule uses type information from the input file. If it cannot resolve
a type, it splits a multiline literal when every element has an identifier key.

The switch rule preserves condition order and initializer scope. With multiple
initializers, it moves pure scalar declarations before one switch when names
and evaluation remain safe. Later initializers can read only constants or
earlier declarations in the chain. It adds a block when needed to preserve scope.
A single initializer stays in its switch header. Other `else if` initializers
stay nested under `default`. Calls, division, shifts, header comments, runtime
string operations, named result shadowing, and address or closure uses of the
declared variables prevent moving declarations. Method calls on those variables
also prevent moving declarations because they can take an address implicitly.
It leaves chains unchanged when a new switch
would change an unlabeled `break` target.
Standalone `if` statements stay unchanged.
Equality chains such as `n == 1`, `n == 0`, and `n == 3` become `switch n` with
`case 1`, `case 0`, and `case 3`. The rule keeps an expressionless switch for
calls, different variables, comments within comparisons, unresolved variable
types, or duplicate cases. Other conditions appear unchanged in each `case`.
The rule leaves chains with defined boolean conditions unchanged.
It also leaves chains unchanged when the input
file does not contain enough type information to check their conditions.
Type checks use only the input file; they do not load other package files.

`fixturedata` checks constant strings, including concatenations, in `_test.go`
files. It measures decoded string contents, including whitespace, without parsing
the data format. It ignores generated files and reports findings without changing
files.

`receivernames` enforces a strict form of the
[Google receiver-name guidance](https://google.github.io/styleguide/go/decisions#receiver-names).
The first letter must start a CamelCase word in the receiver type's name.
The optional second letter must be the following letter or the next word's
initial. Initialisms count as one word. For `ResponseWriter`, `r`, `w`, `re`,
`rw`, and `wr` are valid. For `API`, `a` and `ap` are valid, but `p` is not.
The rule permits unnamed receivers, rejects `_`, and ignores generated files.

`structreturn` checks function declarations and literals. It counts direct fields,
including each name in a grouped declaration and each embedded field.
It exempts methods on `T` or `*T` that return `T`, including type aliases.
Other struct results from those methods still get warnings.
It ignores generated files.
Field count is a heuristic for copy cost, rather than a byte count.
The rule reports findings without an automatic fix.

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
