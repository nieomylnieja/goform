# splitBooleanExpressions

<!-- markdownlint-configure-file { "MD013": { "code_blocks": false } } -->

## preserve subscription event AND group

### Input

```go
func (s *Service) ApplySubscriptionEvent(ctx context.Context, accountID string, event stripe.Event) error {
	if accountID != s.accountID ||
		event.Livemode != s.livemode ||
		event.Type != stripe.EventTypeCustomerSubscriptionUpdated && event.Type != stripe.EventTypeCustomerSubscriptionDeleted ||
		event.Data == nil {
		return errors.New("event is not a subscription change for the configured account and mode")
	}
}
```

### Want

```go
func (s *Service) ApplySubscriptionEvent(ctx context.Context, accountID string, event stripe.Event) error {
	if accountID != s.accountID ||
		event.Livemode != s.livemode ||
		event.Type != stripe.EventTypeCustomerSubscriptionUpdated && event.Type != stripe.EventTypeCustomerSubscriptionDeleted ||
		event.Data == nil {
		return errors.New("event is not a subscription change for the configured account and mode")
	}
}
```

## move inline AND groups together with comments

### Input

```go
func f() bool {
	return a || b /* first */ && c && d || e && f ||
		g
}
```

### Want

```go
func f() bool {
	return a ||
		b /* first */ && c && d ||
		e && f ||
		g
}
```

## split an already multiline AND group inside OR

### Input

```go
func f() bool {
	return a ||
		b &&
			c && d ||
		e
}
```

### Want

```go
func f() bool {
	return a ||
		b &&
			c &&
			d ||
		e
}
```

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
