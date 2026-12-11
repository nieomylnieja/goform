# splitStructLiterals

<!-- markdownlint-configure-file { "MD013": { "code_blocks": false } } -->
<!-- cspell:ignore billingdb -->

## packed fields across multiple lines

### Input

```go
func f() {
	prices[i] = models.OverviewPriceMapping{
		PriceID: row.PriceID, BaselineSLOUnits: int(row.BaselineSloUnits), SLOUnitsPerPackage: int(row.SloUnitsPerPackage),
		BaselineAICredits: fromNullInt64(row.BaselineAiCredits), AICreditsPerPackage: fromNullInt64(row.AiCreditsPerPackage),
	}
}
```

### Want

```go
func f() {
	prices[i] = models.OverviewPriceMapping{
		PriceID: row.PriceID,
		BaselineSLOUnits: int(row.BaselineSloUnits),
		SLOUnitsPerPackage: int(row.SloUnitsPerPackage),
		BaselineAICredits: fromNullInt64(row.BaselineAiCredits),
		AICreditsPerPackage: fromNullInt64(row.AiCreditsPerPackage),
	}
}
```

## struct literal in a function call

### Input

```go
func f() {
	rows, err := r.querier(ctx).ListOverviewPrices(ctx, billingdb.ListOverviewPricesParams{
		AccountID: accountID, Livemode: livemode, TierID: tierID,
	})
}
```

### Want

```go
func f() {
	rows, err := r.querier(ctx).ListOverviewPrices(ctx, billingdb.ListOverviewPricesParams{
		AccountID: accountID,
		Livemode: livemode,
		TierID: tierID,
	})
}
```

## nested literals with inline braces

### Input

```go
func f() {
	license := models.CheckoutLicense{ID: row.LicenseID, TierID: row.TierID, License: models.License{
		Overrides: row.TierOverrides, TierAIBudgets: row.TierAiBudgets, TierQuotas: row.TierQuotas,
		StartDate: row.StartDate, EndDate: fromNullTime(row.EndDate), BudgetPeriodAnchor: row.BillingCycleAnchor.UTC(),
	}}
}
```

### Want

```go
func f() {
	license := models.CheckoutLicense{
		ID: row.LicenseID,
		TierID: row.TierID,
		License: models.License{
			Overrides: row.TierOverrides,
			TierAIBudgets: row.TierAiBudgets,
			TierQuotas: row.TierQuotas,
			StartDate: row.StartDate,
			EndDate: fromNullTime(row.EndDate),
			BudgetPeriodAnchor: row.BillingCycleAnchor.UTC(),
		},
	}
}
```

## preserve short single-line literals and split long literals

### Input

```go
type Pair[T any] struct{ First, Second T }

func f() {
	_ = struct{ Value int }{Value: 1}
	_ = Pair[int]{1, 2}
	_ = []*Pair[int]{{3, 4}, {5, 6}}
	_ = model.Options{Label: "Use a long label to verify that this struct literal stays compact even when the line exceeds the formatter column limit", Limit: 10}
}
```

### Want

```go
type Pair[T any] struct{ First, Second T }

func f() {
	_ = struct{ Value int }{Value: 1}
	_ = Pair[int]{1, 2}
	_ = []*Pair[int]{{3, 4}, {5, 6}}
	_ = model.Options{
		Label: "Use a long label to verify that this struct literal stays compact even when the line exceeds the formatter column limit",
		Limit: 10,
	}
}
```

## wrap a long returned struct pointer

### Input

```go
func f() *Service {
	return &Service{repo: repo, client: client, auditWriter: auditWriter, accountID: accountID, livemode: livemode}
}
```

### Want

```go
func f() *Service {
	return &Service{
		repo: repo,
		client: client,
		auditWriter: auditWriter,
		accountID: accountID,
		livemode: livemode,
	}
}
```

## preserve 59 and 60 characters and wrap 61 characters

### Input

```go
var (
	_ = Config{Value: "123456789012345678901234567890123456789012"}
	_ = Config{Value: "1234567890123456789012345678901234567890123"}
	_ = Config{Value: "12345678901234567890123456789012345678901234"}
)
```

### Want

```go
var (
	_ = Config{Value: "123456789012345678901234567890123456789012"}
	_ = Config{Value: "1234567890123456789012345678901234567890123"}
	_ = Config{
		Value: "12345678901234567890123456789012345678901234",
	}
)
```

## include the address operator in the limit

### Input

```go
var (
	_ = &Config{Value: "123456789012345678901234567890123456789012"}
	_ = &Config{Value: "1234567890123456789012345678901234567890123"}
)
```

### Want

```go
var (
	_ = &Config{Value: "123456789012345678901234567890123456789012"}
	_ = &Config{
		Value: "1234567890123456789012345678901234567890123",
	}
)
```

## exclude surrounding statements and comments from the limit

### Input

```go
var aLongVariableNameThatDoesNotCountTowardTheLiteralLimit = Config{Value: "1234567890123456789012345678901234567890123"} // Keep this comment.
```

### Want

```go
var aLongVariableNameThatDoesNotCountTowardTheLiteralLimit = Config{Value: "1234567890123456789012345678901234567890123"} // Keep this comment.
```

## count Unicode characters instead of bytes

### Input

```go
var (
	_ = Config{Value: "界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界"}
	_ = Config{Value: "界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界"}
)
```

### Want

```go
var (
	_ = Config{Value: "界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界"}
	_ = Config{
		Value: "界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界界",
	}
)
```

## wrap anonymous and generic positional literals

### Input

```go
type Pair[T any] struct{ First, Second T }

var (
	_ = struct{ Value string }{Value: "12345678901234567890123456789012345678901234"}
	_ = Pair[string]{"12345678901234567890123456789012345678901234", ""}
)
```

### Want

```go
type Pair[T any] struct{ First, Second T }

var (
	_ = struct{ Value string }{
		Value: "12345678901234567890123456789012345678901234",
	}
	_ = Pair[string]{
		"12345678901234567890123456789012345678901234",
		"",
	}
)
```

## preserve short values after a multiline anonymous type

### Input

```go
var person = struct {
	FirstName string
	LastName  string
	Age       int
}{Age: 1}
```

### Want

```go
var person = struct {
	FirstName string
	LastName  string
	Age       int
}{Age: 1}
```

## wrap nested and elided struct literals

### Input

```go
type Config struct{ Value string }
type Envelope struct{ Config Config }

var (
	_ = Envelope{Config: Config{Value: "12345678901234567890123456789012345678901234"}}
	_ = []Config{{Value: "123456789012345678901234567890123456789012345678901234567890"}}
)
```

### Want

```go
type Config struct{ Value string }
type Envelope struct{ Config Config }

var (
	_ = Envelope{
		Config: Config{
			Value: "12345678901234567890123456789012345678901234",
		},
	}
	_ = []Config{{
		Value: "123456789012345678901234567890123456789012345678901234567890",
	}}
)
```

## preserve long collection literals and empty structs

### Input

```go
type Lookup map[string]string
type Array [1]string
type Slice []string
type StructWithAnEmptyLiteralAndANameLongerThanTheCharacterLimit struct{}

var (
	_ = map[string]string{"key": "12345678901234567890123456789012345678901234567890"}
	_ = []string{"123456789012345678901234567890123456789012345678901234567890"}
	_ = [1]string{"123456789012345678901234567890123456789012345678901234567890"}
	_ = Lookup{"key": "12345678901234567890123456789012345678901234567890"}
	_ = Array{"123456789012345678901234567890123456789012345678901234567890"}
	_ = Slice{"123456789012345678901234567890123456789012345678901234567890"}
	_ = StructWithAnEmptyLiteralAndANameLongerThanTheCharacterLimit{}
)
```

### Want

```go
type Lookup map[string]string
type Array [1]string
type Slice []string
type StructWithAnEmptyLiteralAndANameLongerThanTheCharacterLimit struct{}

var (
	_ = map[string]string{"key": "12345678901234567890123456789012345678901234567890"}
	_ = []string{"123456789012345678901234567890123456789012345678901234567890"}
	_ = [1]string{"123456789012345678901234567890123456789012345678901234567890"}
	_ = Lookup{"key": "12345678901234567890123456789012345678901234567890"}
	_ = Array{"123456789012345678901234567890123456789012345678901234567890"}
	_ = Slice{"123456789012345678901234567890123456789012345678901234567890"}
	_ = StructWithAnEmptyLiteralAndANameLongerThanTheCharacterLimit{}
)
```

## preserve imported collections with elided value types

### Input

```go
import "net/url"

const Search = "q"

var query = url.Values{Search: {"12345678901234567890123456789012345678901234567890"}}
```

### Want

```go
import "net/url"

const Search = "q"

var query = url.Values{Search: {"12345678901234567890123456789012345678901234567890"}}
```

## preserve inline comments when wrapping a long literal

### Input

```go
var config = Config{Value: /* Keep the value comment. */ "12345678901234567890123456789012345678901234" /* Keep the trailing comment. */}
```

### Want

```go
var config = Config{
	Value: /* Keep the value comment. */ "12345678901234567890123456789012345678901234", /* Keep the trailing comment. */
}
```

## split multiline anonymous and positional literals

### Input

```go
type Pair[T any] struct{ First, Second T }

func f() {
	_ = struct{ Value int }{Value: 1,
	}
	_ = Pair[int]{1, 2,
	}
	_ = []*Pair[int]{{3, 4,
	}, {5, 6,
	}}
}
```

### Want

```go
type Pair[T any] struct{ First, Second T }

func f() {
	_ = struct{ Value int }{
		Value: 1,
	}
	_ = Pair[int]{
		1,
		2,
	}
	_ = []*Pair[int]{{
		3,
		4,
	}, {
		5,
		6,
	}}
}
```

## preserve a compact child within a multiline literal

### Input

```go
var envelope = model.Envelope{Label: "example", Value: model.Point{X: 1, Y: 2},
}
```

### Want

```go
var envelope = model.Envelope{
	Label: "example",
	Value: model.Point{X: 1, Y: 2},
}
```

## split a literal after wrapping a call inside it

### Input

```go
var options = model.Options{Label: render("Use a longer label to verify that this function call wraps and the enclosing struct literal then splits", true), Limit: 10}
```

### Want

```go
var options = model.Options{
	Label: render(
		"Use a longer label to verify that this function call wraps and the enclosing struct literal then splits",
		true,
	),
	Limit: 10,
}
```

## honor line breaks in literals of constrained type parameters

### Input

```go
type Pair interface {
	~struct{ First, Second int } | ~[2]int
	~struct{ First, Second int } | ~[]int
}

func f[T Pair, M ~map[int]int]() T {
	const First, Second = 0, 1
	_ = M{
		First: 1, Second: 2,
	}
	_ = []*T{{1, 2}}
	_ = []*T{{1, 2,
	}}
	return T{First: 1, Second: 2,
	}
}
```

### Want

```go
type Pair interface {
	~struct{ First, Second int } | ~[2]int
	~struct{ First, Second int } | ~[]int
}

func f[T Pair, M ~map[int]int]() T {
	const First, Second = 0, 1
	_ = M{
		First: 1, Second: 2,
	}
	_ = []*T{{1, 2}}
	_ = []*T{{
		1,
		2,
	}}
	return T{
		First: 1,
		Second: 2,
	}
}
```

## preserve comments and raw string content

### Input

```go
var text = model.Text{First: 1, /* Label for value. */ Value: `first
	keep this indentation` /* End of value. */}
```

### Want

```go
var text = model.Text{
	First: 1,
	/* Label for value. */ Value: `first
	keep this indentation`, /* End of value. */
}
```

## preserve empty literals, split literals, and collections

### Input

```go
type Pair struct{ First, Second int }
type Lookup = map[int]int
type Array [2]int
type Slice []int

const First, Second = 0, 1

var (
	_ = Pair{}
	_ = Pair{
		First:  1,
		Second: 2,
	}
	_ = Lookup{
		First: 1, Second: 2,
	}
	_ = Array{
		First: 1, Second: 2,
	}
	_ = Slice{
		First: 1, Second: 2,
	}
	_ = map[int]int{
		First: 1, Second: 2,
	}
	_ = []Lookup{{
		First: 1, Second: 2,
	}}
	_ = model.Lookup{
		"first": 1, "second": 2,
	}
)
```

### Want

```go
type Pair struct{ First, Second int }
type Lookup = map[int]int
type Array [2]int
type Slice []int

const First, Second = 0, 1

var (
	_ = Pair{}
	_ = Pair{
		First:  1,
		Second: 2,
	}
	_ = Lookup{
		First: 1, Second: 2,
	}
	_ = Array{
		First: 1, Second: 2,
	}
	_ = Slice{
		First: 1, Second: 2,
	}
	_ = map[int]int{
		First: 1, Second: 2,
	}
	_ = []Lookup{{
		First: 1, Second: 2,
	}}
	_ = model.Lookup{
		"first": 1, "second": 2,
	}
)
```
