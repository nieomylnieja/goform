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
