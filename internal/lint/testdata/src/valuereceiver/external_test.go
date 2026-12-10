package valuereceiver_test

type External struct{}

func (*External) Run() {} // want "use a value receiver for empty struct External"
