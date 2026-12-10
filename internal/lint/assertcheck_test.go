package lint

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAssertCheck(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), assertCheckAnalyzer, "sample/checks")
}
