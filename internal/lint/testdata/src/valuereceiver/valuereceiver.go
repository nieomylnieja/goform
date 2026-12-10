package valuereceiver

type Empty struct{}

func (*Empty) Validate() bool { return true } // want "use a value receiver for empty struct Empty"

func (e *Empty) Name() string { return "empty" } // want "use a value receiver for empty struct Empty"

func (_ *Empty) Run() {} // want "use a value receiver for empty struct Empty"

func (Empty) Value() {}

type ValueOnly struct{}

func (ValueOnly) Run() {}

type Stateful struct{ count int }

func (*Stateful) Run() {}

type Marker struct{ _ [0]byte }

func (*Marker) Run() {}

type Embedded struct{ Empty }

func (*Embedded) Run() {}

type Number int

func (*Number) Run() {}

type EmptyAlias = Empty

func (*EmptyAlias) Alias() {} // want "use a value receiver for empty struct Empty"

type Generic[T any] struct{}

func (*Generic[T]) Run() {} // want "use a value receiver for empty struct Generic"

type Shadowed struct{}

func (s *Shadowed) Run() { // want "use a value receiver for empty struct Shadowed"
	{
		s := "local"
		_ = s
	}
}

type NilAware struct{}

func (n *NilAware) IsNil() bool { return n == nil }

func (*NilAware) Run() {}

type Returned struct{}

func (r *Returned) Self() *Returned { return r }

func (*Returned) Run() {}

type Escaped struct{}

func (e *Escaped) Run() { consume(e) }

func consume(any) {}

type Mutated struct{}

func (m *Mutated) Reset() { *m = Mutated{} }

type Reassigned struct{}

func (r *Reassigned) Reset() { r = nil }

type Captured struct{}

func (c *Captured) Callback() func() *Captured {
	return func() *Captured { return c }
}

type CrossFile struct{}

func (*CrossFile) Run() {}

type GenericUsed[T any] struct{}

func (*GenericUsed[T]) Run() {}

type Assembly struct{}

func (*Assembly) External()

func (*Assembly) Run() {}

func ordinaryFunction() {}
