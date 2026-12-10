package lint

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestNamedReturns(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), namedReturnsAnalyzer, "namedreturns")
}
