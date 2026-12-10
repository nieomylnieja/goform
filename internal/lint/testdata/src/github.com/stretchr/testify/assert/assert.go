package assert

import (
	"net/http"
	"net/url"
	"time"
)

type TestingT interface {
	Errorf(format string, args ...any)
}

func Equal(t TestingT, expected, actual any, msgAndArgs ...any) bool { return false }
func Equalf(t TestingT, expected, actual any, msg string, args ...any) bool {
	return false
}
func True(t TestingT, value bool, msgAndArgs ...any) bool { return false }
func Eventually(t TestingT, condition func() bool, waitFor, tick time.Duration, msgAndArgs ...any) bool {
	return false
}
func HTTPStatusCode(
	t TestingT,
	handler http.HandlerFunc,
	method, path string,
	values url.Values,
	statusCode int,
	msgAndArgs ...any,
) bool {
	return false
}
