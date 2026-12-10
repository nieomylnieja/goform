package valuereceiver_test

type External struct{}

func (*External) Run() {} // want "use a value receiver for empty struct External"

type ExternalFields struct{ count int }

func (r *ExternalFields) Read() int { return r.count } // want "use a value receiver for read-only struct ExternalFields"
