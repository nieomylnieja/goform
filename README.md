# goform

goform is a collection of my personal and opinionated linter and formatter rules.

## Rules

| Rule                      | Column limit | Layout                             |
|---------------------------|--------------|------------------------------------|
| Wrap calls and signatures | 120          | One argument or parameter per line |
| Split struct literals     | None         | One field per line                 |

The struct rule uses type information from the input file. If it cannot resolve
a type, it splits the literal when every element has an identifier key.

## Install

```sh
go install github.com/nieomylnieja/goform/cmd/goform@latest
```

## Usage

Run `goform fmt` after your usual Go formatter to apply these rules.

```sh
goform fmt example.go
goform fmt < example.go
```

Both commands write the formatted source to standard output.

Use `-w` to save the formatted source to the named file.

```sh
goform fmt -w example.go
```
