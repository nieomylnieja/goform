# goform

goform formats Go source from the command line.

## Rules

| Rule | Column limit | Layout |
| --- | --- | --- |
| Wrap calls and signatures | 120 | One argument or parameter per line |

## Usage

From a checkout, run either command with Go 1.27.4 or newer.

```sh
go run ./cmd/goform fmt example.go
go run ./cmd/goform fmt < example.go
```

Both commands write the formatted source to standard output.
