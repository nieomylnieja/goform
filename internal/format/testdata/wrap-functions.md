# Wrap functions

<!-- markdownlint-configure-file { "MD013": { "code_blocks": false } } -->
<!-- cspell:ignoreRegExp /é{104}x?/g -->

## long method signature

### Input

```go
func (r *Repository) GetOverviewState(ctx context.Context, accountID string, livemode bool, organization, tierName string) (models.OverviewState, error) {}
```

### Want

```go
func (r *Repository) GetOverviewState(
	ctx context.Context,
	accountID string,
	livemode bool,
	organization string,
	tierName string,
) (models.OverviewState, error) {
}
```

## packed parameters

### Input

```go
func (r *Repository) GetOverviewState(
ctx context.Context, accountID string, livemode bool, organization, tierName string,
) (models.OverviewState, error) {}
```

### Want

```go
func (r *Repository) GetOverviewState(
	ctx context.Context,
	accountID string,
	livemode bool,
	organization string,
	tierName string,
) (models.OverviewState, error) {
}
```

## grouped parameters

### Input

```go
func (r *Repository) GetOverviewState(
	ctx context.Context,
	accountID string,
	livemode bool,
	organization, tierName string,
) (models.OverviewState, error) {}
```

### Want

```go
func (r *Repository) GetOverviewState(
	ctx context.Context,
	accountID string,
	livemode bool,
	organization string,
	tierName string,
) (models.OverviewState, error) {
}
```

## move short results back inline

### Input

```go
func (r *Repository) GetOverviewState(ctx context.Context, accountID string, livemode bool, organization, tierName string) (
	models.OverviewState,
	error,
) {}
```

### Want

```go
func (r *Repository) GetOverviewState(
	ctx context.Context,
	accountID string,
	livemode bool,
	organization string,
	tierName string,
) (models.OverviewState, error) {
}
```

## already wrapped method

### Input

```go
func (r *Repository) GetOverviewState(
	ctx context.Context,
	accountID string,
	livemode bool,
	organization string,
	tierName string,
) (models.OverviewState, error) {
}
```

### Want

```go
func (r *Repository) GetOverviewState(
	ctx context.Context,
	accountID string,
	livemode bool,
	organization string,
	tierName string,
) (models.OverviewState, error) {
}
```

## long grouped results after wrapping inputs

### Input

```go
func f(ctx context.Context) (first, second somepackage.LongNameLongNameLongNameLongNameLongNameLongNameLongNameLongNameLongNameLongNameLongName, err error) {}
```

### Want

```go
func f(
	ctx context.Context,
) (
	first somepackage.LongNameLongNameLongNameLongNameLongNameLongNameLongNameLongNameLongNameLongNameLongName,
	second somepackage.LongNameLongNameLongNameLongNameLongNameLongNameLongNameLongNameLongNameLongNameLongName,
	err error,
) {
}
```

## long results without inputs

### Input

```go
func f() (somepackage.LongNameLongNameLongNameLongNameLongNameLongNameLongNameLongNameLongNameLongNameLongName, somepackage.LongNameLongNameLongNameLongNameLongNameLongNameLongNameLongNameLongNameLongNameLongName) {}
```

### Want

```go
func f() (
	somepackage.LongNameLongNameLongNameLongNameLongNameLongNameLongNameLongNameLongNameLongNameLongName,
	somepackage.LongNameLongNameLongNameLongNameLongNameLongNameLongNameLongNameLongNameLongNameLongName,
) {
}
```

## preserve multiline results with a comment

### Input

```go
func f() (
	int, // quantity
	error,
) {
	return 0, nil
}
```

### Want

```go
func f() (
	int, // quantity
	error,
) {
	return 0, nil
}
```

## expand a shared multiline type

### Input

```go
func f(
	first, second interface {
		// Keep this comment with the original type.
		Method()
	},
) {}
```

### Want

```go
func f(
	first interface {
		Method()
	},
	second interface {
		// Keep this comment with the original type.
		Method()
	},
) {
}
```

## generic method parameters

### Input

```go
func (r Repository) Generic[Value any](
	first, second string,
) Value {
	panic(first + second)
}
```

### Want

```go
func (r Repository) Generic[Value any](
	first string,
	second string,
) Value {
	panic(first + second)
}
```

## function type parameters

### Input

```go
type Callback func(
	ctx context.Context, first, second string,
) error
```

### Want

```go
type Callback func(
	ctx context.Context,
	first string,
	second string,
) error
```

## long function literal parameters

### Input

```go
var f = func(first, second somepackage.LongNameLongNameLongNameLongNameLongNameLongNameLongNameLongNameLongNameLongNameLongName, ctx context.Context) error { return nil }
```

### Want

```go
var f = func(
	first somepackage.LongNameLongNameLongNameLongNameLongNameLongNameLongNameLongNameLongNameLongNameLongName,
	second somepackage.LongNameLongNameLongNameLongNameLongNameLongNameLongNameLongNameLongNameLongNameLongName,
	ctx context.Context,
) error {
	return nil
}
```

## long call with nested call and variadic argument

### Input

```go
func f() {
	target("xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx", nested(1), rest...)
}
```

### Want

```go
func f() {
	target(
		"xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
		nested(1),
		rest...,
	)
}
```

## short call after a wrapped call

### Input

```go
var a, b = target("xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx", nested(1)), short(1)
```

### Want

```go
var a, b = target(
	"xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
	nested(1),
), short(1)
```

## short call before a wrapped call with argument labels

### Input

```go
var a, b = short(1), target("xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx", /* timeout */ 5, /* retry */ 2)
```

### Want

```go
var a, b = short(1), target(
	"xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
	/* timeout */ 5,
	/* retry */ 2,
)
```

## partially wrapped call with comments

### Input

```go
func f() {
	target(/* first */ 1, 2, // second
		rest /* spread */ ...)
}
```

### Want

```go
func f() {
	target(
		/* first */ 1,
		2, // second
		rest /* spread */ ...,
	)
}
```

## statement suffix takes call over the limit

### Input

```go
func f() {
	if err := check("xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx", 1, 2); err != nil {
		panic(err)
	}
}
```

### Want

```go
func f() {
	if err := check(
		"xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
		1,
		2,
	); err != nil {
		panic(err)
	}
}
```

## empty call suffix takes condition over the limit

### Input

```go
func f() bool {
	return check("xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx") && healthy()
}
```

### Want

```go
func f() bool {
	return check(
		"xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
	) && healthy()
}
```

## wrapped call suffix takes condition over the limit

### Input

```go
func f() bool {
	return check("xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx") && healthy(
		1,
	)
}
```

### Want

```go
func f() bool {
	return check(
		"xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
	) && healthy(
		1,
	)
}
```

## indented Unicode call at 120 columns

### Input

```go
func f() {
	call("éééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééé")
}
```

### Want

```go
func f() {
	call("éééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééé")
}
```

## indented Unicode call at 121 columns

### Input

```go
func f() {
	call("ééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééx")
}
```

### Want

```go
func f() {
	call(
		"ééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééééx",
	)
}
```

## short call with a multiline function argument

### Input

```go
func f() (int, error) {
	target("short", func() {
		x()
	})
	return 0, nil
}
```

### Want

```go
func f() (int, error) {
	target("short", func() {
		x()
	})
	return 0, nil
}
```
