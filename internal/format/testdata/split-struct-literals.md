# Split struct literals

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

## compact anonymous and positional literals

### Input

```go
type Pair[T any] struct{ First, Second T }

func f() {
	_ = struct{ Value int }{Value: 1}
	_ = Pair[int]{1, 2}
	_ = []*Pair[int]{{3, 4}, {5, 6}}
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

## literals of constrained type parameters

### Input

```go
type Pair interface {
	~struct{ First, Second int } | ~[2]int
	~struct{ First, Second int } | ~[]int
}

func f[T Pair, M ~map[int]int]() T {
	const First, Second = 0, 1
	_ = M{First: 1, Second: 2}
	_ = []*T{{1, 2}}
	return T{First: 1, Second: 2}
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
	_ = M{First: 1, Second: 2}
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
	_ = Lookup{First: 1, Second: 2}
	_ = Array{First: 1, Second: 2}
	_ = Slice{First: 1, Second: 2}
	_ = map[int]int{First: 1, Second: 2}
	_ = []Lookup{{First: 1, Second: 2}}
	_ = model.Lookup{"first": 1, "second": 2}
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
	_ = Lookup{First: 1, Second: 2}
	_ = Array{First: 1, Second: 2}
	_ = Slice{First: 1, Second: 2}
	_ = map[int]int{First: 1, Second: 2}
	_ = []Lookup{{First: 1, Second: 2}}
	_ = model.Lookup{"first": 1, "second": 2}
)
```
