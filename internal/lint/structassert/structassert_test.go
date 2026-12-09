package structassert_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/nieomylnieja/goform/internal/lint/structassert"
)

func TestAnalyzer(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), structassert.Analyzer, "sample/checks")
}
