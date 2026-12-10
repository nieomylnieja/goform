# Convert if/else to switch

<!-- markdownlint-configure-file { "MD013": { "code_blocks": false } } -->

## parenthesized equality without a space after if

### Input

```go
func f(n int) int {
	if(n == 1) {
		return 1
	} else if n == 3 {
		return 3
	} else {
		return 0
	}
}
```

### Want

```go
func f(n int) int {
	switch n {
	case 1:
		return 1
	case 3:
		return 3
	default:
		return 0
	}
}
```

## constant-valued calls stay expressionless

### Input

```go
func f(n int) int {
	if n == len("x") {
		return 1
	} else if n == 2 {
		return 2
	} else {
		return 0
	}
}
```

### Want

```go
func f(n int) int {
	switch {
	case n == len("x"):
		return 1
	case n == 2:
		return 2
	default:
		return 0
	}
}
```

## interface cases preserve distinct constant types

### Input

```go
const small int = 1
const wide int64 = 1

func f(n any) int {
	if n == small {
		return 1
	} else if n == wide {
		return 2
	} else {
		return 0
	}
}
```

### Want

```go
const small int = 1
const wide int64 = 1

func f(n any) int {
	switch n {
	case small:
		return 1
	case wide:
		return 2
	default:
		return 0
	}
}
```

## aliases do not distinguish duplicate interface cases

### Input

```go
type Number = int

const first Number = 1
const second int = 1

func f(n any) int {
	if n == first {
		return 1
	} else if n == second {
		return 2
	} else {
		return 0
	}
}
```

### Want

```go
type Number = int

const first Number = 1
const second int = 1

func f(n any) int {
	switch {
	case n == first:
		return 1
	case n == second:
		return 2
	default:
		return 0
	}
}
```

## builtin aliases do not distinguish duplicate interface cases

### Input

```go
const small byte = 1
const native uint8 = 1
const letter rune = 'A'
const code int32 = 65

func f(n any) int {
	if n == small {
		return 1
	} else if n == native {
		return 2
	} else {
		return 0
	}
}

func g(n any) int {
	if n == letter {
		return 1
	} else if n == code {
		return 2
	} else {
		return 0
	}
}
```

### Want

```go
const small byte = 1
const native uint8 = 1
const letter rune = 'A'
const code int32 = 65

func f(n any) int {
	switch {
	case n == small:
		return 1
	case n == native:
		return 2
	default:
		return 0
	}
}

func g(n any) int {
	switch {
	case n == letter:
		return 1
	case n == code:
		return 2
	default:
		return 0
	}
}
```

## equality checks become a value switch

### Input

```go
func f(n int) {
	if n == 1 {
		negative()
	} else if n == 0 {
		zero()
	} else if n == 3 {
		large()
	}
}
```

### Want

```go
func f(n int) {
	switch n {
	case 1:
		negative()
	case 0:
		zero()
	case 3:
		large()
	}
}
```

## value switch keeps an initializer and handles reversed equality

### Input

```go
func f(value int) int {
	if n := value + 1; (n) == 1 {
		return 1
	} else if 0 == n {
		return 0
	} else {
		return -1
	}
}
```

### Want

```go
func f(value int) int {
	switch n := value + 1; n {
	case 1:
		return 1
	case 0:
		return 0
	default:
		return -1
	}
}
```

## value switch preserves named string constants

### Input

```go
const first, last = "first", "last"

func f(name string) int {
	if name == first {
		return 1
	} else if name == last {
		return 2
	} else {
		return 3
	}
}
```

### Want

```go
const first, last = "first", "last"

func f(name string) int {
	switch name {
	case first:
		return 1
	case last:
		return 2
	default:
		return 3
	}
}
```

## calls used as comparison values stay expressionless

### Input

```go
func next() int { return 1 }

func f(n int) int {
	if n == next() {
		return 1
	} else if n == 2 {
		return 2
	} else {
		return 3
	}
}
```

### Want

```go
func next() int { return 1 }

func f(n int) int {
	switch {
	case n == next():
		return 1
	case n == 2:
		return 2
	default:
		return 3
	}
}
```

## repeated calls are not evaluated once as a switch value

### Input

```go
func next() int { return 1 }

func f() int {
	if next() == 1 {
		return 1
	} else if next() == 2 {
		return 2
	} else {
		return 3
	}
}
```

### Want

```go
func next() int { return 1 }

func f() int {
	switch {
	case next() == 1:
		return 1
	case next() == 2:
		return 2
	default:
		return 3
	}
}
```

## duplicate numeric values stay expressionless

### Input

```go
func f(n int) int {
	if n == 1 {
		return 1
	} else if n == 1.0 {
		return 2
	} else {
		return 3
	}
}
```

### Want

```go
func f(n int) int {
	switch {
	case n == 1:
		return 1
	case n == 1.0:
		return 2
	default:
		return 3
	}
}
```

## constants that round to the same float stay expressionless

### Input

```go
func f(n float64) int {
	if n == 0.1 {
		return 1
	} else if n == 0.10000000000000001 {
		return 2
	} else {
		return 3
	}
}
```

### Want

```go
func f(n float64) int {
	switch {
	case n == 0.1:
		return 1
	case n == 0.10000000000000001:
		return 2
	default:
		return 3
	}
}
```

## different variables stay expressionless

### Input

```go
func f(a, b int) int {
	if a == 1 {
		return 1
	} else if b == 2 {
		return 2
	} else {
		return 3
	}
}
```

### Want

```go
func f(a, b int) int {
	switch {
	case a == 1:
		return 1
	case b == 2:
		return 2
	default:
		return 3
	}
}
```

## comments in equality conditions stay expressionless

### Input

```go
func f(n int) int {
	if n /* checked value */ == 1 {
		return 1
	} else if n == 2 {
		return 2
	} else {
		return 3
	}
}
```

### Want

```go
func f(n int) int {
	switch {
	case n /* checked value */ == 1:
		return 1
	case n == 2:
		return 2
	default:
		return 3
	}
}
```

## a constant common operand stays expressionless

### Input

```go
func f() int {
	const n = 1
	if n == 1.5 {
		return 1
	} else if n == 1 {
		return 2
	} else {
		return 3
	}
}
```

### Want

```go
func f() int {
	const n = 1
	switch {
	case n == 1.5:
		return 1
	case n == 1:
		return 2
	default:
		return 3
	}
}
```

## unresolved variable types stay expressionless

### Input

```go
import external "example.com/number"

func f(n external.Number) int {
	if n == 1 {
		return 1
	} else if n == 2 {
		return 2
	} else {
		return 3
	}
}
```

### Want

```go
import external "example.com/number"

func f(n external.Number) int {
	switch {
	case n == 1:
		return 1
	case n == 2:
		return 2
	default:
		return 3
	}
}
```

## else-if initializers keep separate value switches

### Input

```go
func f(value int) int {
	if n := value; n == 1 {
		return 1
	} else if n := n + 1; n == 3 {
		return 2
	} else {
		return 3
	}
}
```

### Want

```go
func f(value int) int {
	switch n := value; n {
	case 1:
		return 1
	default:
		switch n := n + 1; n {
		case 3:
			return 2
		default:
			return 3
		}
	}
}
```

## if and else

### Input

```go
func f(ok bool) int {
	if ok {
		return 1
	} else {
		return 2
	}
}
```

### Want

```go
func f(ok bool) int {
	switch {
	case ok:
		return 1
	default:
		return 2
	}
}
```

## multiple conditions without a final else

### Input

```go
func f(n int) {
	if n < 0 {
		negative()
	} else if n == 0 {
		zero()
	} else if n > 10 {
		large()
	}
}
```

### Want

```go
func f(n int) {
	switch {
	case n < 0:
		negative()
	case n == 0:
		zero()
	case n > 10:
		large()
	}
}
```

## initializers and nested chains

### Input

```go
func f(n int) int {
	if x := n + 1; x < 0 {
		return x
	} else if y := x + 1; y < 0 {
		return y
	} else if y == 0 {
		return x
	} else {
		return y + 1
	}
}
```

### Want

```go
func f(n int) int {
	switch x := n + 1; {
	case x < 0:
		return x
	default:
		switch y := x + 1; {
		case y < 0:
			return y
		case y == 0:
			return x
		default:
			return y + 1
		}
	}
}
```

## standalone if and existing switch stay unchanged

### Input

```go
func f(ok bool) {
	if ok {
		return
	}
	switch {
	case ok:
		return
	default:
		return
	}
}
```

### Want

```go
func f(ok bool) {
	if ok {
		return
	}
	switch {
	case ok:
		return
	default:
		return
	}
}
```

## preserve breaks that exit an enclosing loop or switch

### Input

```go
func f(ok bool) {
	for {
		if ok {
			break
		} else {
			return
		}
	}
	switch {
	default:
		if ok {
			return
		} else {
			break
		}
	}
}
```

### Want

```go
func f(ok bool) {
	for {
		if ok {
			break
		} else {
			return
		}
	}
	switch {
	default:
		if ok {
			return
		} else {
			break
		}
	}
}
```

## nested loops own their breaks

### Input

```go
func f(ok bool) {
	if ok {
		for {
			break
		}
	} else {
		for range 3 {
			break
		}
	}
}
```

### Want

```go
func f(ok bool) {
	switch {
	case ok:
		for {
			break
		}
	default:
		for range 3 {
			break
		}
	}
}
```

## labeled breaks and continues keep their targets

### Input

```go
func f(ok bool) {
loop:
	for {
		if ok {
			break loop
		} else {
			continue
		}
	}
}
```

### Want

```go
func f(ok bool) {
loop:
	for {
		switch {
		case ok:
			break loop
		default:
			continue
		}
	}
}
```

## empty and inline branches

### Input

```go
func f(a, b bool) { if a {} else if b {} else {} }
```

### Want

```go
func f(a, b bool) { switch {
case a:
case b:
default:
} }
```

## preserve comments and raw string contents

### Input

```go
func f(ok bool) string {
	if /* first condition */ ok /* header */ {
		// First branch.
		return `first
	keep this indentation`
	} /* before else */ else /* after else */ {
		// Final branch.
		return "last"
	} // After chain.
}
```

### Want

```go
func f(ok bool) string {
	switch /* first condition */ {
	case ok:
	/* header */
		// First branch.
		return `first
	keep this indentation`
	/* before else */
	/* after else */
	default:
		// Final branch.
		return "last"
	} // After chain.
}
```

## defined boolean conditions

### Input

```go
type Flag bool

func f(ok Flag) int {
	if ok {
		return 1
	} else {
		return 0
	}
}
```

### Want

```go
type Flag bool

func f(ok Flag) int {
	if ok {
		return 1
	} else {
		return 0
	}
}
```

## defined booleans with a shadowed true constant

### Input

```go
type Flag bool

func f(ok Flag) int {
	const true = false
	if ok {
		return 1
	} else {
		return 0
	}
}
```

### Want

```go
type Flag bool

func f(ok Flag) int {
	const true = false
	if ok {
		return 1
	} else {
		return 0
	}
}
```

## unresolved condition types

### Input

```go
func f() {
	if external.Ready() {
		ready()
	} else {
		wait()
	}
}
```

### Want

```go
func f() {
	if external.Ready() {
		ready()
	} else {
		wait()
	}
}
```

## nested chains and boolean expression splitting

### Input

```go
func f(a, b, c bool) int {
	if a && b ||
		c {
		if b {
			return 1
		} else {
			return 2
		}
	} else {
		return 3
	}
}
```

### Want

```go
func f(a, b, c bool) int {
	switch {
	case a &&
		b ||
		c:
		switch {
		case b:
			return 1
		default:
			return 2
		}
	default:
		return 3
	}
}
```

## preserve directive columns and raw strings when nesting an initializer

### Input

```go
func f(ok bool) string {
	if ok {
		return "first"
	} else if x := 1; x > 0 {
//line source.go:10
		return `raw
	keep this indentation`
	} else {
		return "last"
	}
}
```

### Want

```go
func f(ok bool) string {
	switch {
	case ok:
		return "first"
	default:
		switch x := 1; {
		case x > 0:
//line source.go:10
			return `raw
	keep this indentation`
		default:
			return "last"
		}
	}
}
```

## preserve a break in a later condition branch

### Input

```go
func f(a, b bool) {
	for {
		if a {
			return
		} else if b {
			break
		} else {
			continue
		}
	}
}
```

### Want

```go
func f(a, b bool) {
	for {
		if a {
			return
		} else if b {
			break
		} else {
			continue
		}
	}
}
```

## branch declarations keep their separate scopes

### Input

```go
func f(a, b bool) int {
	if a {
		x := 1
		return x
	} else if b {
		x := 2
		return x
	} else {
		x := 3
		return x
	}
}
```

### Want

```go
func f(a, b bool) int {
	switch {
	case a:
		x := 1
		return x
	case b:
		x := 2
		return x
	default:
		x := 3
		return x
	}
}
```

## skipped chain keeps its else-if tail intact

### Input

```go
func f(a, b bool) {
	for {
		if a {
			break
		} else if b {
			return
		} else {
			return
		}
	}
}
```

### Want

```go
func f(a, b bool) {
	for {
		if a {
			break
		} else if b {
			return
		} else {
			return
		}
	}
}
```

## repeated constant conditions keep their order

### Input

```go
func f() int {
	if true {
		return 1
	} else if true {
		return 2
	} else {
		return 3
	}
}
```

### Want

```go
func f() int {
	switch {
	case true:
		return 1
	case true:
		return 2
	default:
		return 3
	}
}
```

## labels at the end of a branch keep their empty statement

### Input

```go
func f(ok bool) {
	if ok {
		goto done
	done:
	} else {
		return
	}
}
```

### Want

```go
func f(ok bool) {
	switch {
	case ok:
		{
			goto done
		done:
		}
	default:
		return
	}
}
```

## keep inline directive comments inactive

### Input

```go
func f(ok bool) { if ok {} else //go:generate echo example
{} }
```

### Want

```go
func f(ok bool) { switch {
case ok:
 //go:generate echo example
default:
} }
```

## comparisons keep their original expressions

### Input

```go
func f(n int) int {
	if !(n < 0) && (n != 0 || n >= 3) {
		return 1
	} else if n < 0 && n != -1 {
		return 2
	} else {
		return 3
	}
}
```

### Want

```go
func f(n int) int {
	switch {
	case !(n < 0) && (n != 0 || n >= 3):
		return 1
	case n < 0 && n != -1:
		return 2
	default:
		return 3
	}
}
```

## boolean aliases and function calls keep their conditions

### Input

```go
type Flag = bool

func ready() bool { return true }

func f(ok Flag) int {
	if ready() && ok {
		return 1
	} else {
		return 2
	}
}
```

### Want

```go
type Flag = bool

func ready() bool { return true }

func f(ok Flag) int {
	switch {
	case ready() && ok:
		return 1
	default:
		return 2
	}
}
```

## defined boolean in a later condition preserves the whole chain

### Input

```go
type Flag bool

func f(a bool, b Flag) int {
	if a {
		return 1
	} else if b {
		return 2
	} else {
		return 3
	}
}
```

### Want

```go
type Flag bool

func f(a bool, b Flag) int {
	if a {
		return 1
	} else if b {
		return 2
	} else {
		return 3
	}
}
```

## defined boolean after an initializer preserves the whole chain

### Input

```go
type Flag bool

func f(a bool, b Flag) int {
	if a {
		return 1
	} else if value := b; value {
		return 2
	} else {
		return 3
	}
}
```

### Want

```go
type Flag bool

func f(a bool, b Flag) int {
	if a {
		return 1
	} else if value := b; value {
		return 2
	} else {
		return 3
	}
}
```
