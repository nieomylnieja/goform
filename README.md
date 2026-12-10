# goform

goform is a collection of my personal and opinionated linter and formatter rules.

## Rules

| Rule                      | Command       | Behavior                                                                                                                                       |
|---------------------------|---------------|------------------------------------------------------------------------------------------------------------------------------------------------|
| Wrap calls and signatures | `goform fmt`  | Uses a 120-column limit and puts each wrapped argument, parameter, or result on its own line.                                                  |
| `structassert`            | `goform lint` | Flags three or more consecutive Testify `assert` or `require` calls on fields of the same struct. Suggests one assertion for the whole struct. |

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
