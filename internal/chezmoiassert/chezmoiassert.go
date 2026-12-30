// Package chezmoiassert implements testing assertions not implemented by
// github.com/alecthomas/assert/v2.
package chezmoiassert

import (
	"errors"
	"fmt"
	"testing"

	"github.com/alecthomas/assert/v2"
)

// ErrorIs asserts that any error in err's tree matches target.
func ErrorIs(tb testing.TB, err, target error, msgAndArgs ...any) {
	tb.Helper()
	if errors.Is(err, target) {
		return
	}
	dflt := fmt.Sprintf("Expected %v to contain %v", err, target)
	tb.Fatal(formatMsgAndArgs(dflt, msgAndArgs...))
}

// ErrorIsType asserts that err is of type E.
func ErrorIsType[E error](tb testing.TB, err error, msgAndArgs ...any) {
	tb.Helper()
	if _, ok := err.(E); ok { //nolint:errorlint
		return
	}
	var zero E
	dflt := fmt.Sprintf("Expected error to have type %T, but is has type %T", zero, err)
	tb.Fatal(formatMsgAndArgs(dflt, msgAndArgs...))
}

// PanicsWithError asserts that fn panics with an error equal to expected.
func PanicsWithError(tb testing.TB, expected error, fn func(), msgAndArgs ...any) {
	tb.Helper()
	err := requirePanicWithError(tb, "Expected function to panic with error", fn, msgAndArgs...)
	assert.Equal(tb, expected, err, msgAndArgs...)
}

// PanicsWithErrorString asserts that fn panics with an error whose message is
// errString.
func PanicsWithErrorString(tb testing.TB, errString string, fn func(), msgAndArgs ...any) {
	tb.Helper()
	err := requirePanicWithError(tb, "Expected function to panic with error string", fn, msgAndArgs...)
	assert.EqualError(tb, err, errString, msgAndArgs...)
}

// Type asserts that value has type T and returns value.
func Type[T any](tb testing.TB, value any, msgAndArgs ...any) T {
	tb.Helper()
	if actual, ok := value.(T); ok {
		return actual
	}
	var zero T
	dflt := fmt.Sprintf("Expected value to have type %T, but is has type %T", zero, value)
	tb.Fatal(formatMsgAndArgs(dflt, msgAndArgs...))
	return zero
}

// requirePanicWithError calls fn and returns the error it panics with. If fn
// does not panic, or panics with a value that is not an error, it fails the
// test immediately.
func requirePanicWithError(tb testing.TB, dflt string, fn func(), msgAndArgs ...any) error {
	tb.Helper()
	value, panicked := callAndRecover(fn)
	if !panicked {
		tb.Fatal(formatMsgAndArgs(dflt+", but it did not panic", msgAndArgs...))
		return nil
	}
	err, ok := value.(error)
	if !ok {
		tb.Fatal(formatMsgAndArgs(fmt.Sprintf("%s, but it panicked with %T: %v", dflt, value, value), msgAndArgs...))
		return nil
	}
	return err
}

// callAndRecover calls fn and returns the value it panics with, if any.
func callAndRecover(fn func()) (value any, panicked bool) {
	defer func() {
		if panicked {
			value = recover()
		}
	}()
	panicked = true
	fn()
	panicked = false
	return value, panicked
}

// formatMsgAndArgs returns dflt, followed by the user-supplied message in
// msgAndArgs, if any. If the first element of msgAndArgs is a string then it is
// used as a format string for the remaining elements.
func formatMsgAndArgs(dflt string, msgAndArgs ...any) string {
	if len(msgAndArgs) == 0 {
		return dflt
	}
	var msg string
	if format, ok := msgAndArgs[0].(string); ok {
		msg = fmt.Sprintf(format, msgAndArgs[1:]...)
	} else {
		msg = fmt.Sprint(msgAndArgs...)
	}
	return dflt + ": " + msg
}
