# goform

goform is a command-line formatter for Go source. Its first rule wraps function
calls and signatures that exceed 120 columns. Each wrapped list has one argument
or parameter per line.

## Usage

Use Go 1.27.4 or newer. From a checkout, format a Go file with `fmt`.

```sh
go run ./cmd/goform fmt example.go
```

Omit the file argument to read from standard input.

```sh
go run ./cmd/goform fmt < example.go
```

Both commands write the formatted source to standard output.
