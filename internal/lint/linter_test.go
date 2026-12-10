package lint

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAssertCheck(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), assertCheck, "sample/checks")
}

func TestNamedReturns(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), namedReturns, "namedreturns")
}

func TestFixtureData(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), fixtureData, "fixturedata")
}

func TestReceiverNames(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), receiverNames, "receivernames")
}

func TestValueReceiver(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), valueReceiver, "valuereceiver")
}

func TestStructReturn(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), structReturn, "structreturn")
}
