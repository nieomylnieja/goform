package valuereceiver

func (c *CrossFile) IsNil() bool { return c == nil }

func (g *GenericUsed[T]) IsNil() bool { return g == nil }

func (*GeneratedUsed) Run() {}

func (r *CrossFileWrite) Increment() { r.count++ }
