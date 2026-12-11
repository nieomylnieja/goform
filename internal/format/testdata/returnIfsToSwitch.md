# returnIfsToSwitch

## customer return guards

### Input

```go
import (
	"database/sql"
	"errors"
)

func f(err error, customer Customer) (any, error) {
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if customer.SubscriptionID == "" || customer.PackageUnits < 1 {
		return nil, nil
	}
	if customer.Cancellation.EndedAt != nil {
		return customer.Cancellation.State(), nil
	}
	return customer, nil
}
```

### Want

```go
import (
	"database/sql"
	"errors"
)

func f(err error, customer Customer) (any, error) {
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, nil
	case err != nil:
		return nil, err
	case customer.SubscriptionID == "" || customer.PackageUnits < 1:
		return nil, nil
	case customer.Cancellation.EndedAt != nil:
		return customer.Cancellation.State(), nil
	}
	return customer, nil
}
```

## exactly three guards with statements before returns

### Input

```go
func f(n int) int {
	if n == 1 {
		x := n + 1
		log(x)
		return x
	}
	if n == 2 {
		x := n + 2
		return x
	}
	if n == 3 {
		return 3
	}
	return 0
}
```

### Want

```go
func f(n int) int {
	switch {
	case n == 1:
		x := n + 1
		log(x)
		return x
	case n == 2:
		x := n + 2
		return x
	case n == 3:
		return 3
	}
	return 0
}
```

## fewer than three guards stay unchanged

### Input

```go
func f(n int) {
	if n == 1 {
		return
	}
	if n == 2 {
		return
	}
}
```

### Want

```go
func f(n int) {
	if n == 1 {
		return
	}
	if n == 2 {
		return
	}
}
```

## statements and nonreturning bodies interrupt runs

### Input

```go
func f(n int) {
	if n == 1 {
		return
	}
	if n == 2 {
		return
	}
	log(n)
	if n == 3 {
		return
	}
	if n == 4 {
		log(n)
	}
	if n == 5 {
		return
	}
	if n == 6 {
	}
	if n == 7 {
		return
	}
}
```

### Want

```go
func f(n int) {
	if n == 1 {
		return
	}
	if n == 2 {
		return
	}
	log(n)
	if n == 3 {
		return
	}
	if n == 4 {
		log(n)
	}
	if n == 5 {
		return
	}
	if n == 6 {
	}
	if n == 7 {
		return
	}
}
```

## initializers interrupt runs

### Input

```go
func f(n int) {
	if n == 1 {
		return
	}
	if n == 2 {
		return
	}
	if x := next(); x > 0 {
		return
	}
	if n == 3 {
		return
	}
	if n == 4 {
		return
	}
}
```

### Want

```go
func f(n int) {
	if n == 1 {
		return
	}
	if n == 2 {
		return
	}
	if x := next(); x > 0 {
		return
	}
	if n == 3 {
		return
	}
	if n == 4 {
		return
	}
}
```

## else branches use the existing rule

### Input

```go
func f(n int) {
	if n == 1 {
		return
	}
	if n == 2 {
		return
	} else {
		log(n)
	}
	if n == 3 {
		return
	}
}
```

### Want

```go
func f(n int) {
	if n == 1 {
		return
	}
	switch n {
	case 2:
		return
	default:
		log(n)
	}
	if n == 3 {
		return
	}
}
```

## separate runs include one-line guards and bare returns

### Input

```go
func f(n int) {
	if(n == 1) { return }; if n == 2 { return }; if n == 3 { return }
	log(n)
	if n == 4 { return }
	if n == 5 { return }
	if n == 6 { return }
}
```

### Want

```go
func f(n int) {
	switch {
	case (n == 1):
		return
	case n == 2:
		return
	case n == 3:
		return
	}
	log(n)
	switch {
	case n == 4:
		return
	case n == 5:
		return
	case n == 6:
		return
	}
}
```

## comments and blank lines do not interrupt a run

### Input

```go
func f(n int) int {
	// Before the run.
	if /* first condition */ n == 1 /* before brace */ {
		// First result.
		return 1 // After return.
	} // After the first guard.

	// Second condition.
	if n == 2 {
		return 2
	}
	/* Third condition.
   Preserve this line. */
	if n == 3 {
		return 3
	} // After the run.
	return 0
}
```

### Want

```go
func f(n int) int {
	// Before the run.
	switch {
	/* first condition */
	case n == 1:
	/* before brace */
		// First result.
		return 1 // After return.
	// After the first guard.
	// Second condition.
	case n == 2:
		return 2
	/* Third condition.
   Preserve this line. */
	case n == 3:
		return 3
	} // After the run.
	return 0
}
```

## nested runs and later outer runs

### Input

```go
func f(n int) {
	if n > 0 {
		if n == 1 { return }
		if n == 2 { return }
		if n == 3 { return }
		return
	}
	if n == 0 { return }
	if n == -1 { return }
	log(n)
	if n == -2 { return }
	if n == -3 { return }
	if n == -4 { return }
}
```

### Want

```go
func f(n int) {
	switch {
	case n > 0:
		switch {
		case n == 1:
			return
		case n == 2:
			return
		case n == 3:
			return
		}
		return
	case n == 0:
		return
	case n == -1:
		return
	}
	log(n)
	switch {
	case n == -2:
		return
	case n == -3:
		return
	case n == -4:
		return
	}
}
```

## switch and select clause bodies

### Input

```go
func f(n int, ch <-chan int) {
	switch n {
	case 0:
		if n == 1 { return }
		if n == 2 { return }
		if n == 3 { return }
	}
	select {
	case n = <-ch:
		if n == 1 { return }
		if n == 2 { return }
		if n == 3 { return }
	default:
	}
}
```

### Want

```go
func f(n int, ch <-chan int) {
	switch n {
	case 0:
		switch {
		case n == 1:
			return
		case n == 2:
			return
		case n == 3:
			return
		}
	}
	select {
	case n = <-ch:
		switch {
		case n == 1:
			return
		case n == 2:
			return
		case n == 3:
			return
		}
	default:
	}
}
```

## an outer break interrupts the run

### Input

```go
func f(n int) {
	for {
		if n == 1 {
			if stop() {
				break
			}
			return
		}
		if n == 2 { return }
		if n == 3 { return }
	}
}
```

### Want

```go
func f(n int) {
	for {
		if n == 1 {
			if stop() {
				break
			}
			return
		}
		if n == 2 { return }
		if n == 3 { return }
	}
}
```

## nested breaks and outer continues keep their targets

### Input

```go
func f(n int) {
	for {
		if n == 1 {
			for {
				break
			}
			return
		}
		if n == 2 {
			if retry() {
				continue
			}
			return
		}
		if n == 3 { return }
	}
}
```

### Want

```go
func f(n int) {
	for {
		switch {
		case n == 1:
			for {
				break
			}
			return
		case n == 2:
			if retry() {
				continue
			}
			return
		case n == 3:
			return
		}
	}
}
```

## defined and unresolved boolean conditions interrupt runs

### Input

```go
type Flag bool

func f(flag Flag, unknown Unknown) {
	if flag { return }
	if !flag { return }
	if flag { return }
	if unknown { return }
	if unknown { return }
	if unknown { return }
}
```

### Want

```go
type Flag bool

func f(flag Flag, unknown Unknown) {
	if flag { return }
	if !flag { return }
	if flag { return }
	if unknown { return }
	if unknown { return }
	if unknown { return }
}
```

## boolean variables and local calls can depend on sibling declarations

### Input

```go
func check() bool { return true }

func f(a, b bool) {
	if a { return }
	if check() { return }
	if b { return }
}
```

### Want

```go
func check() bool { return true }

func f(a, b bool) {
	if a { return }
	if check() { return }
	if b { return }
}
```

## predeclared boolean constants can be shadowed in another file

### Input

```go
func f() {
	if true { return }
	if true { return }
	if true { return }
}
```

### Want

```go
func f() {
	if true { return }
	if true { return }
	if true { return }
}
```

## imported boolean calls combine with comparisons

### Input

```go
import "errors"

func f(err error, n int) {
	if !errors.Is(err, errors.ErrUnsupported) { return }
	if errors.Is(err, errors.ErrUnsupported) || n == 2 { return }
	if (errors.Is)(err, errors.ErrUnsupported) { return }
}
```

### Want

```go
import "errors"

func f(err error, n int) {
	switch {
	case !errors.Is(err, errors.ErrUnsupported):
		return
	case errors.Is(err, errors.ErrUnsupported) || n == 2:
		return
	case (errors.Is)(err, errors.ErrUnsupported):
		return
	}
}
```

## raw strings and directives stay intact

### Input

```go
func f(n int) string {
	if n == 1 {
//line original.go:100
		return `first
	unchanged`
	}
	if n == 2 { return "second" }
//line original.go:200
	if n == 3 { return "third" }
	return ""
}
```

### Want

```go
func f(n int) string {
	switch {
	case n == 1:
//line original.go:100
		return `first
	unchanged`
	case n == 2:
		return "second"
//line original.go:200
	case n == 3:
		return "third"
	}
	return ""
}
```

## multiline conditions use the existing boolean rule

### Input

```go
func f(a, b, c bool) {
	if a == b &&
		b == c && c != a {
		return
	}
	if a == b { return }
	if c != a { return }
}
```

### Want

```go
func f(a, b, c bool) {
	switch {
	case a == b &&
		b == c &&
		c != a:
		return
	case a == b:
		return
	case c != a:
		return
	}
}
```

## an already formatted switch stays unchanged

### Input

```go
func f(n int) {
	switch {
	case n == 1:
		return
	case n == 2:
		return
	case n == 3:
		return
	}
}
```

### Want

```go
func f(n int) {
	switch {
	case n == 1:
		return
	case n == 2:
		return
	case n == 3:
		return
	}
}
```
