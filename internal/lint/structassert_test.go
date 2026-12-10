package lint

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestStructAssert(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), structAssertAnalyzer, "sample/checks")
}
