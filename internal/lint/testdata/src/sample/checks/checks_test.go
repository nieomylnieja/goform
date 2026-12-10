package checks

import (
	"net/http"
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

func TestMapEntries(t *testing.T) {
	type labels map[string]string
	var got labels
	check.Equal(t, "foo", got["yes"]) // want "consider comparing the whole map in one assertion"
	require.Equal(t, "bar", got["no"])
	check.Equal(t, "baz", got["maybe"])
	check.Equal(t, "", got["other"])
}

func TestMapValuesWithFields(t *testing.T) {
	var got struct{ Results map[string]result }
	check.Equal(t, "ready", got.Results["first"].Name) // want "consider comparing the whole map in one assertion"
	check.Equal(t, 200, got.Results["second"].Code)
	check.True(t, got.Results["third"].Active)
}

func TestSeparateMapsAndSlice(t *testing.T) {
	var first, second map[string]string
	check.Equal(t, "foo", first["yes"])
	check.Equal(t, "bar", second["no"])
	check.Equal(t, "baz", first["maybe"])

	var names []string
	check.Equal(t, "foo", names[0])
	check.Equal(t, "bar", names[1])
	check.Equal(t, "baz", names[2])
}

func TestInterruptedMapRun(t *testing.T) {
	var got map[string]string
	check.Equal(t, got["yes"], got["no"])
	check.Equal(t, "baz", got["maybe"])
	got = nil
	check.Equal(t, "foo", got["yes"])
	check.Equal(t, "bar", got["no"])
}

func TestHTTPRequests(t *testing.T) {
	var paths map[string]string
	var handler http.HandlerFunc
	check.HTTPStatusCode(t, handler, http.MethodGet, paths["first"], nil, http.StatusOK)
	check.HTTPStatusCode(t, handler, http.MethodGet, paths["second"], nil, http.StatusOK)
	check.HTTPStatusCode(t, handler, http.MethodGet, paths["third"], nil, http.StatusOK)
}

func TestHTTPStatusCodes(t *testing.T) {
	var codes map[string]int
	var handler http.HandlerFunc
	check.HTTPStatusCode( // want "consider comparing the whole map in one assertion"
		t, handler, http.MethodGet, "/first", nil, codes["first"],
	)
	check.HTTPStatusCode(t, handler, http.MethodGet, "/second", nil, codes["second"])
	check.HTTPStatusCode(t, handler, http.MethodGet, "/third", nil, codes["third"])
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
