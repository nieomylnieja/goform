# goform

goform is a collection of my personal and opinionated linter and formatter rules.

## Rules

| Rule                            | Column limit | Layout                             |
|---------------------------------|--------------|------------------------------------|
| Wrap calls and signatures       | 120          | One argument or parameter per line |
| Split multiline struct literals | None         | One field per line                 |

The struct rule preserves literals whose braces share a line at any width. It
uses type information from the input file. If it cannot resolve a type, it splits
a multiline literal when every element has an identifier key.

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
