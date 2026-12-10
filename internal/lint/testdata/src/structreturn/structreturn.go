package structreturn

type small struct {
	A, B int
}

type large struct {
	A, B, C int
}

type larger struct {
	A, B, C, D int
}

type alias = large

type other large

type pointerAlias = *large

type pointer *large

type nested struct {
	Value large
	Name  string
}

type embedded struct {
	small
	C, D int
}

func newLarge() large { // want "consider returning a pointer instead of a struct value with 3 fields"
	return large{}
}

func newLarger() larger { // want "consider returning a pointer instead of a struct value with 4 fields"
	return larger{}
}

func newAlias() alias { // want "consider returning a pointer instead of a struct value with 3 fields"
	return alias{}
}

func newOther() other { // want "consider returning a pointer instead of a struct value with 3 fields"
	return other{}
}

func withError() (large, error) { // want "consider returning a pointer instead of a struct value with 3 fields"
	return large{}, nil
}

func namedResults() (first, second large) { // want "consider returning a pointer instead of a struct value with 3 fields"
	return first, second
}

func multipleResults() (
	large, // want "consider returning a pointer instead of a struct value with 3 fields"
	other, // want "consider returning a pointer instead of a struct value with 3 fields"
) {
	return large{}, other{}
}

func anonymous() struct { // want "consider returning a pointer instead of a struct value with 3 fields"
	A, B, C int
} {
	return large{}
}

func newEmbedded() embedded { // want "consider returning a pointer instead of a struct value with 3 fields"
	return embedded{}
}

func smallValues() (small, nested, struct{}, struct{ A int }) {
	return small{}, nested{}, struct{}{}, struct{ A int }{}
}

func referenceValues() (*large, pointerAlias, pointer, []large, [1]large, map[string]large, any) {
	return nil, nil, nil, nil, [1]large{}, nil, large{}
}

func (value large) WithA(a int) large {
	value.A = a
	return value
}

func (value *large) WithB(b int) large {
	copy := *value
	copy.B = b
	return copy
}

func (value large) AsAlias() alias {
	return value
}

func (value alias) FromAliasReceiver() large {
	return value
}

func (value pointerAlias) FromPointerAliasReceiver() alias {
	return *value
}

func (value large) AsOther() other { // want "consider returning a pointer instead of a struct value with 3 fields"
	return other(value)
}

func (value small) AsLarge() large { // want "consider returning a pointer instead of a struct value with 3 fields"
	return large{A: value.A, B: value.B}
}

func (value large) WithError() (large, error) {
	return value, nil
}

func (value large) WithOther() (large, other) { // want "consider returning a pointer instead of a struct value with 3 fields"
	return value, other(value)
}

func (value large) WithClosure() large {
	build := func() large { // want "consider returning a pointer instead of a struct value with 3 fields"
		return value
	}
	return build()
}

type label string

func (label) NewLarge() large { // want "consider returning a pointer instead of a struct value with 3 fields"
	return large{}
}

var literal = func() large { // want "consider returning a pointer instead of a struct value with 3 fields"
	return large{}
}

type generic[T any] struct {
	A, B, C T
}

func newGeneric[T any]() generic[T] { // want "consider returning a pointer instead of a struct value with 3 fields"
	return generic[T]{}
}

func (value generic[T]) WithA(a T) generic[T] {
	value.A = a
	return value
}

func (value *generic[T]) WithB(b T) generic[T] {
	copy := *value
	copy.B = b
	return copy
}

func (value generic[T]) AsInt() generic[int] { // want "consider returning a pointer instead of a struct value with 3 fields"
	return generic[int]{}
}

func typeParameter[T ~struct{ A, B, C int }](value T) T {
	return value
}

func noResults() {}
