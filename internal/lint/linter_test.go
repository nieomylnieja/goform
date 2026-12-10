package lint

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAssertCheck(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), assertCheckAnalyzer, "sample/checks")
}

func TestNamedReturns(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), namedReturnsAnalyzer, "namedreturns")
}

func TestFixtureData(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), fixtureDataAnalyzer, "fixturedata")
}

func TestReceiverNames(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), receiverNamesAnalyzer, "receivernames")
}

func TestValueReceiver(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), valueReceiverAnalyzer, "valuereceiver")
}

func TestStructReturn(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), structReturnAnalyzer, "structreturn")
}
