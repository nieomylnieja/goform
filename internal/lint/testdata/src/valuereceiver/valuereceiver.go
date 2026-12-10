package valuereceiver

import (
	"strings"
	"sync"
	"sync/atomic"
)

type Empty struct{}

func (*Empty) Validate() bool { return true } // want "use a value receiver for empty struct Empty"

func (e *Empty) Name() string { return "empty" } // want "use a value receiver for empty struct Empty"

func (_ *Empty) Run() {} // want "use a value receiver for empty struct Empty"

func (Empty) Value() {}

type ValueOnly struct{}

func (ValueOnly) Run() {}

type Stateful struct{ count int }

func (*Stateful) Run() {} // want "use a value receiver for read-only struct Stateful"

type Marker struct{ _ [0]byte }

func (*Marker) Run() {} // want "use a value receiver for read-only struct Marker"

type Embedded struct{ Empty }

func (*Embedded) Run() {} // want "use a value receiver for read-only struct Embedded"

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

type ReadOnly struct {
	count int
	name  string
}

func (r *ReadOnly) Count() int { return r.count } // want "use a value receiver for read-only struct ReadOnly"

func (r *ReadOnly) Name() string { // want "use a value receiver for read-only struct ReadOnly"
	return r.name
}

func (r *ReadOnly) Combined() int { return r.Count() + r.ValueCount() } // want "use a value receiver for read-only struct ReadOnly"

func (r ReadOnly) ValueCount() int { return r.count }

func (r *ReadOnly) LocalCopy() int { // want "use a value receiver for read-only struct ReadOnly"
	count := r.count
	count++
	return count
}

type ScalarFields struct {
	values [2]int
	child  ReadOnly
}

func (r *ScalarFields) Read() ReadOnly { // want "use a value receiver for read-only struct ScalarFields"
	child := r.child
	child.count += r.values[0]
	return child
}

type ReferenceReads struct {
	values []int
	lookup map[string]int
	child  *ReadOnly
	call   func() int
	object any
}

func (r *ReferenceReads) Read() int { // want "use a value receiver for read-only struct ReferenceReads"
	count := len(r.values) + cap(r.values) + r.lookup["one"] + r.child.count
	for _, value := range r.values {
		count += value
	}
	for _, value := range r.lookup {
		count += value
	}
	return count
}

func (r *ReferenceReads) Missing() bool { return r.call == nil || r.object == nil } // want "use a value receiver for read-only struct ReferenceReads"

type BoundarySize struct{ value [128]byte }

func (r *BoundarySize) Read() byte { return r.value[0] } // want "use a value receiver for read-only struct BoundarySize"

type LargeSize struct{ value [129]byte }

func (r *LargeSize) Read() byte { return r.value[0] }

type Counter struct{ count int }

func (r *Counter) Count() int { return r.count }

func (r *Counter) Increment() { r.count++ }

func (r *Counter) ReadThroughMethod() int { return r.Count() }

type Assigned struct{ count int }

func (r *Assigned) Set(count int) { r.count = count }

func (r *Assigned) Read() int { return r.count }

type CompoundAssigned struct{ count int }

func (r *CompoundAssigned) Add(count int) { (r.count) += count }

type RangeAssigned struct{ count int }

func (r *RangeAssigned) Read() {
	for r.count = range []int{1, 2} {
	}
}

type ValueMutator struct{ count int }

func (r *ValueMutator) Read() int { return r.count }

func (r ValueMutator) IncrementCopy() { r.count++ }

type Replaced struct{ count int }

func (r *Replaced) Reset() { *r = Replaced{} }

type FieldAlias struct{ count int }

func (r *FieldAlias) Increment() { p := &r.count; (*p)++ }

type ReceiverAlias struct{ count int }

func (r *ReceiverAlias) Increment() { alias := r; alias.count++ }

type FieldHelper struct{ count int }

func (r *FieldHelper) Increment() { increment(&r.count) }

func increment(count *int) { (*count)++ }

type ReceiverHelper struct{ count int }

func (r *ReceiverHelper) Read() { consume(r) }

type SliceWrite struct{ values []int }

func (r *SliceWrite) Change() { r.values[0] = 1 }

type MapWrite struct{ values map[string]int }

func (r *MapWrite) Change() { delete(r.values, "one") }

type MapAssign struct{ values map[string]int }

func (r *MapAssign) Change() { r.values["one"] = 1 }

type PointerWrite struct{ count *int }

func (r *PointerWrite) Change() { *r.count = 1 }

type NestedWrite struct{ child ReadOnly }

func (r *NestedWrite) Change() { r.child.count = 1 }

type SliceHelper struct{ values []int }

func (r *SliceHelper) Change() { changeSlice(r.values) }

func changeSlice(values []int) { values[0] = 1 }

type SliceAlias struct{ values []int }

func (r *SliceAlias) Change() { values := r.values[:]; values[0] = 1 }

type PointerRange struct{ values []*ReadOnly }

func (r *PointerRange) Change() {
	for _, child := range r.values {
		child.count++
	}
}

type FieldCall struct{ child *Counter }

func (r *FieldCall) Change() { r.child.Increment() }

type CallbackField struct{ call func() }

func (r *CallbackField) Call() { r.call() }

type MethodValue struct{ count int }

func (r *MethodValue) Read() int { return r.count }

func (r *MethodValue) Callback() func() int { return r.Read }

type FieldClosure struct{ count int }

func (r *FieldClosure) Callback() func() int { return func() int { return r.count } }

type FieldNilAware struct{ count int }

func (r *FieldNilAware) Read() int {
	if r == nil {
		return 0
	}
	return r.count
}

type FieldIdentity struct{ count int }

func (r *FieldIdentity) Self() *FieldIdentity { return r }

type Locked struct{ mu sync.Mutex }

func (*Locked) Read() int { return 1 }

type Atomic struct{ count atomic.Int64 }

func (*Atomic) Read() int { return 1 }

type Builder struct{ value strings.Builder }

func (*Builder) Read() int { return 1 }

type NoCopy struct{}

func (*NoCopy) Lock() {}

func (*NoCopy) Unlock() {}

type LocalLock struct{ marker NoCopy }

func (*LocalLock) Read() int { return 1 }

type GenericNoCopy[T any] struct{}

func (*GenericNoCopy[T]) Lock() {}

func (*GenericNoCopy[T]) Unlock() {}

type GenericLock struct{ marker GenericNoCopy[int] }

func (*GenericLock) Read() int { return 1 }

type PointerLock struct{ mu *sync.Mutex }

func (r *PointerLock) Missing() bool { return r.mu == nil } // want "use a value receiver for read-only struct PointerLock"

type NonemptyGeneric[T any] struct{ value T }

func (*NonemptyGeneric[T]) Read() int { return 1 }

type CrossFileWrite struct{ count int }

func (r *CrossFileWrite) Read() int { return r.count }

type DeferredRead struct{ count int }

func (r *DeferredRead) Read() { defer consume(r.count) }

type AsyncRead struct{ count int }

func (r *AsyncRead) Read() { go consume(r.count) }

type ChannelRead struct{ values chan int }

func (r *ChannelRead) Read() int { return <-r.values }

type CallbackMutation struct{ count int }

func (r *CallbackMutation) After(change func()) int {
	change()
	return r.count
}

type ArgumentMutation struct{ count int }

func (r *ArgumentMutation) After(count *int) int {
	*count = 2
	return r.count
}

type ArgumentSliceMutation struct{ count int }

func (r *ArgumentSliceMutation) After(count []int) int {
	count[0] = 2
	return r.count
}

type Dispatcher interface{ Change() }

type InterfaceMutation struct{ count int }

func (r *InterfaceMutation) After(change Dispatcher) int {
	change.Change()
	return r.count
}

var globalReceiver GlobalMutation

type GlobalMutation struct{ count int }

func (r *GlobalMutation) After() int {
	globalReceiver.count = 2
	return r.count
}

type HelperMutation struct{ count int }

func (r *HelperMutation) After(change func()) int {
	runChange(change)
	return r.count
}

func runChange(change func()) { change() }

type Synchronization struct{ count int }

func (r *Synchronization) After(done chan struct{}) int {
	<-done
	return r.count
}

type ImportedCall struct{ name string }

func (r *ImportedCall) Name() string { return strings.TrimSpace(r.name) }

type EmptyHelper struct{}

func (*EmptyHelper) Trim(name string) string { // want "use a value receiver for empty struct EmptyHelper"
	return strings.TrimSpace(name)
}

type EmptyCallback struct{}

func (*EmptyCallback) After(change func()) { change() } // want "use a value receiver for empty struct EmptyCallback"

type IteratorMutation struct{ count int }

func (r *IteratorMutation) After(next func(func() bool)) int {
	for range next {
	}
	return r.count
}

type ChannelRange struct{ count int }

func (r *ChannelRange) After(done chan struct{}) int {
	for range done {
	}
	return r.count
}

type ScalarLock uint32

func (s *ScalarLock) Lock() {
	for !atomic.CompareAndSwapUint32((*uint32)(s), 0, 1) {
	}
}

func (s *ScalarLock) Unlock() { atomic.StoreUint32((*uint32)(s), 0) }

type ScalarLocked struct {
	lock  ScalarLock
	count int
}

func (r *ScalarLocked) Read() int { return r.count }
