package valuereceiver

type TestOnly struct{}

func (*TestOnly) Run() {} // want "use a value receiver for empty struct TestOnly"

type TestFields struct{ count int }

func (r *TestFields) Read() int { return r.count } // want "use a value receiver for read-only struct TestFields"
