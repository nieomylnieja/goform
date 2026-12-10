package namedreturns

func noResults() {}

func oneResult() int { return 0 }

func twoResults() (int, error) { return 0, nil }

func threeResults() (int, string, error) { // want "signatures with three or more results must name each result"
	panic(0)
}

func fourResults() (int, int, int, error) { // want "signatures with three or more results must name each result"
	panic(0)
}

func namedResults() (count int, value string, err error) { return count, value, err }

func groupedNames() (first, second, third int) { return first, second, third }

func fourNamedResults() (first, second, third int, err error) { return first, second, third, err }

func blankBelowThreshold() (_, _ int) { return 0, 0 }

func blankResult() (first int, _ string, err error) { // want "signatures with three or more results must name each result"
	panic(0)
}

func groupedBlankName() (first, _, third int) { // want "signatures with three or more results must name each result"
	panic(0)
}

func allBlankNames() (_, _, _ int) { // want "signatures with three or more results must name each result"
	panic(0)
}

type value struct{}

func (value) results() (int, int, error) { // want "signatures with three or more results must name each result"
	panic(0)
}

var literal = func() (int, int, error) { // want "signatures with three or more results must name each result"
	panic(0)
}

type source interface {
	Results() (int, int, error) // want "signatures with three or more results must name each result"
}

type callback func() (int, int, error) // want "signatures with three or more results must name each result"

type alias = func() (int, int, error) // want "signatures with three or more results must name each result"

func use(source func() (int, int, error)) {} // want "signatures with three or more results must name each result"

type holder struct {
	source func() (int, int, error) // want "signatures with three or more results must name each result"
}

func factory() func() (int, int, error) { // want "signatures with three or more results must name each result"
	return nil
}

func generic[T any]() (T, T, error) { // want "signatures with three or more results must name each result"
	panic(0)
}
