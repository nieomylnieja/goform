# goform

goform is a collection of my personal and opinionated linter and formatter rules.

## Rules

| Rule                      | Column limit | Layout                             |
|---------------------------|--------------|------------------------------------|
| Wrap calls and signatures | 120          | One argument or parameter per line |

## Install

```sh
go install github.com/nieomylnieja/goform/cmd/goform@latest
```

## Usage

Run `goform fmt` after your usual Go formatter to apply these rules.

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

The `structassert` rule flags three or more consecutive Testify `assert` or `require`
calls that check fields of the same struct. It suggests comparing the entire struct
in one assertion.
