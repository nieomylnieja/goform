package valuereceiver

type TestOnly struct{}

func (*TestOnly) Run() {} // want "use a value receiver for empty struct TestOnly"
