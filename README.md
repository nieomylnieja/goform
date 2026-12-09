# goform

goform formats Go source from the command line.

## Rules

| Rule | Column limit | Layout |
| --- | --- | --- |
| Wrap calls and signatures | 120 | One argument or parameter per line |

## Install

Requires Go 1.27.4 or newer.

```sh
go install github.com/nieomylnieja/goform/cmd/goform@latest
```

## Usage

```sh
goform fmt example.go
goform fmt < example.go
```

Both commands write the formatted source to standard output.
