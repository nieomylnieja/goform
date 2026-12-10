# Split boolean expressions

## packed operands in a condition

### Input

```go
func f() {
  if foo &&
    bar && baz {
  }
}
```

### Want

```go
func f() {
  if foo &&
    bar &&
    baz {
  }
}
```

## mixed operators and parentheses

### Input

```go
func f() bool {
	return a || b &&
		(c || d) || e
}
```

### Want

```go
func f() bool {
	return a ||
		b &&
		(c || d) ||
		e
}
```

## nested multiline expression with comments

### Input

```go
func f() bool {
	return a && (b || // explanation
		c || /* fallback */ d)
}
```

### Want

```go
func f() bool {
	return a &&
		(b || // explanation
			c ||
			/* fallback */ d)
}
```

## multiline call as an operand

### Input

```go
func f() bool {
	return a || check(
		input,
	) || b
}
```

### Want

```go
func f() bool {
	return a ||
		check(
			input,
		) ||
		b
}
```

## preserve single-line and already split expressions

### Input

```go
func f() bool {
	if a && b || c {
		return true
	}
	return d ||
		e &&
		f
}
```

### Want

```go
func f() bool {
	if a && b || c {
		return true
	}
	return d ||
		e &&
		f
}
```
