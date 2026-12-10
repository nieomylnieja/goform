package checks

import (
	"testing"
	"time"

	check "github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type result struct {
	Name   string
	Code   int
	Active bool
}

func TestLongRun(t *testing.T) {
	var got result
	require.Equal(t, "ready", got.Name) // want "consider comparing the whole struct in one assertion"
	check.Equal(t, 200, got.Code)
	check.True(t, got.Active)
	check.Equalf(t, "ready", got.Name, "result code %d", got.Code)
}

func TestPointerAndMethods(t *testing.T) {
	got := &result{}
	r := require.New(t)
	r.Equal("ready", got.Name) // want "consider comparing the whole struct in one assertion"
	(*require.Assertions).Equal(r, 200, (*got).Code)
	check.True(t, got.Active)
}

func TestCommonOperand(t *testing.T) {
	var want, got result
	check.Equal(t, want.Name, got.Name) // want "consider comparing the whole struct in one assertion"
	check.Equal(t, 200, got.Code)
	check.Equal(t, want.Active, got.Active)
}

func TestTwoOperandsInEveryCheck(t *testing.T) {
	var want, got result
	check.Equal(t, want.Name, got.Name) // want "consider comparing the whole struct in one assertion"
	check.Equal(t, want.Code, got.Code)
	check.Equal(t, want.Active, got.Active)
}

func TestNestedAndIndexed(t *testing.T) {
	var got struct{ Results []result }
	check.Equal(t, "ready", got.Results[0].Name) // want "consider comparing the whole struct in one assertion"
	check.True(t, got.Results[0].Code >= 200)
	check.True(t, got.Results[0].Active)

	check.Equal(t, "ready", got.Results[1].Name) // want "consider comparing the whole struct in one assertion"
	check.Equal(t, 200, got.Results[1].Code)
	check.True(t, got.Results[1].Active)
}

func TestSeparateBlocks(t *testing.T) {
	var got result
	check.Equal(t, "ready", got.Name)
	check.Equal(t, 200, got.Code)
	switch got.Code {
	case 200:
		check.True(t, got.Active)
	default:
		check.Equal(t, "ready", got.Name) // want "consider comparing the whole struct in one assertion"
		check.Equal(t, 200, got.Code)
		check.True(t, got.Active)
	}
}

func TestInterruptedRun(t *testing.T) {
	var got result
	check.Equal(t, "ready", got.Name)
	check.Equal(t, 200, got.Code)
	got = result{}
	check.True(t, got.Active)
	check.Equal(t, result{Name: "ready", Code: 200, Active: true}, got)
	check.Equal(t, "ready", got.Name)
	check.Equal(t, 200, got.Code)
}

func TestDifferentStructs(t *testing.T) {
	var got [2]result
	check.Equal(t, "ready", got[0].Name)
	check.Equal(t, 200, got[1].Code)
	check.True(t, got[0].Active)
}

func TestIndexedAndConvertedFields(t *testing.T) {
	type tag string
	var got struct {
		Tags   []tag
		Name   string
		Active bool
	}
	check.Equal(t, "ready", string(got.Tags[0])) // want "consider comparing the whole struct in one assertion"
	check.Equal(t, 3, len(got.Name[:3]))
	check.True(t, got.Active)
}

func TestIndexArgument(t *testing.T) {
	var got result
	var names []string
	check.Equal(t, "ready", names[got.Code])
	check.Equal(t, "ready", got.Name)
	check.True(t, got.Active)
}

func TestPollingSettings(t *testing.T) {
	settings := struct{ Timeout, Interval time.Duration }{time.Second, time.Millisecond}
	check.Eventually(t, func() bool { return true }, settings.Timeout, settings.Interval)
	check.Eventually(t, func() bool { return true }, settings.Timeout, settings.Interval)
	check.Eventually(t, func() bool { return true }, settings.Timeout, settings.Interval)
}

func TestMultipleFieldsInOneCheck(t *testing.T) {
	var got result
	check.True(t, got.Active && got.Name != "")
	check.Equal(t, 200, got.Code)
}

func TestMessages(t *testing.T) {
	var got result
	check.True(t, true, got.Name)
	check.Equalf(t, 200, 200, got.Name, got.Code)
	check.True(t, got.Active)
	check.Equal(t, 200, got.Code)
}

func TestUnrelatedCalls(t *testing.T) {
	var got result
	check.Equal(t, "ready", got.Name)
	require := otherAssertions{}
	check.Equal(t, 200, got.Code)
	require.Equal(t, false, got.Active)
	check.Equal(t, "ready", got.Name)
}

type otherAssertions struct{}

func (otherAssertions) Equal(t *testing.T, expected, actual any, msgAndArgs ...any) {}
