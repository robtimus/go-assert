/*
 * assert.go
 * Copyright 2026 Rob Spoor
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package assert

import (
	"cmp"
	"context"
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"
)

// assertTrue asserts that condition is true. It will call t.Fatal if it is not.
func assertTrue(t *testing.T, condition bool, messageFormatAndArgs ...any) {
	t.Helper()

	if !condition {
		reason := "expected: <true> but was: <false>"
		reportAssertionFailure(t, createAssertionFailureMessage(reason, messageFormatAndArgs...))
	}
}

// assertFalse asserts that condition is false. It will call t.Fatal if it is not.
func assertFalse(t *testing.T, condition bool, messageFormatAndArgs ...any) {
	t.Helper()

	if condition {
		reason := "expected: <false> but was: <true>"
		reportAssertionFailure(t, createAssertionFailureMessage(reason, messageFormatAndArgs...))
	}
}

// assertNil asserts that actual is nil. It will call t.Fatal if it is not.
func assertNil[T any](t *testing.T, actual *T, messageFormatAndArgs ...any) {
	t.Helper()

	if actual != nil {
		reason := fmt.Sprintf("expected: <nil> but was: <%v>", *actual)
		reportAssertionFailure(t, createAssertionFailureMessage(reason, messageFormatAndArgs...))
	}
}

// assertNotNil asserts that actual is not nil. It will call t.Fatal if it is.
func assertNotNil[T any](t *testing.T, actual *T, messageFormatAndArgs ...any) {
	t.Helper()

	if actual == nil {
		reason := "expected: not <nil>"
		reportAssertionFailure(t, createAssertionFailureMessage(reason, messageFormatAndArgs...))
	}
}

// assertEquals asserts that expected and actual are equal. It will call t.Fatal if they are not.
func assertEquals[T comparable](t *testing.T, expected, actual T, messageFormatAndArgs ...any) {
	t.Helper()

	if actual != expected {
		reason := fmt.Sprintf("expected: <%v> but was: <%v>", expected, actual)
		reportAssertionFailure(t, createAssertionFailureMessage(reason, messageFormatAndArgs...))
	}
}

// assertNotEquals asserts that expected and actual are not equal. It will call t.Fatal if they are.
func assertNotEquals[T comparable](t *testing.T, expected, actual T, messageFormatAndArgs ...any) {
	t.Helper()

	if actual == expected {
		reason := fmt.Sprintf("expected: not equal but was: <%v>", actual)
		reportAssertionFailure(t, createAssertionFailureMessage(reason, messageFormatAndArgs...))
	}
}

// assertDeepEquals asserts that expected and actual are equal according to reflect.DeepEqual. It will call t.Fatal if they are not.
func assertDeepEquals[T any](t *testing.T, expected, actual T, messageFormatAndArgs ...any) {
	t.Helper()

	if !reflect.DeepEqual(actual, expected) {
		actualStringValue := fmt.Sprint(actual)
		expectedStringValue := fmt.Sprint(expected)

		if actualStringValue == expectedStringValue {
			formatTypeAndValue := func(value T, stringValue string) string {
				// only need to check for interface; for other kinds including pointer the string values will not be equal
				if reflect.TypeFor[T]().Kind() == reflect.Interface && !reflect.ValueOf(value).IsValid() {
					return "<nil>"
				}

				return fmt.Sprintf("%v<%s>", reflect.TypeOf(value), stringValue)
			}
			reason := fmt.Sprintf("expected: %v but was: %v", formatTypeAndValue(expected, expectedStringValue), formatTypeAndValue(actual, actualStringValue))
			reportAssertionFailure(t, createAssertionFailureMessage(reason, messageFormatAndArgs...))
		} else {
			reason := fmt.Sprintf("expected: <%v> but was: <%v>", expected, actual)
			reportAssertionFailure(t, createAssertionFailureMessage(reason, messageFormatAndArgs...))
		}
	}
}

// assertSliceEquals asserts that expected and actual are equal. It will call t.Fatal if they are not.
func assertSliceEquals[T comparable](t *testing.T, expected, actual []T, messageFormatAndArgs ...any) {
	t.Helper()

	if len(actual) != len(expected) {
		reason := fmt.Sprintf("slice lengths differ, expected: <%v> but was: <%v>", expected, actual)
		reportAssertionFailure(t, createAssertionFailureMessage(reason, messageFormatAndArgs...))

		return
	}

	for i, v := range expected {
		expectedValue := v
		actualValue := actual[i]

		if actualValue != expectedValue {
			reason := fmt.Sprintf("slice contents differ at index %d, expected: <%v> but was: <%v>", i, expected, actual)
			reportAssertionFailure(t, createAssertionFailureMessage(reason, messageFormatAndArgs...))

			return
		}
	}
}

// assertMapEquals asserts that expected and actual are equal. It will call t.Fatal if they are not.
func assertMapEquals[K comparable, V comparable](t *testing.T, expected, actual map[K]V, messageFormatAndArgs ...any) {
	t.Helper()

	if len(actual) != len(expected) {
		reason := fmt.Sprintf("map lengths differ, expected: <%v> but was: <%v>", expected, actual)
		reportAssertionFailure(t, createAssertionFailureMessage(reason, messageFormatAndArgs...))

		return
	}

	for k, v := range expected {
		expectedValue := v

		if actualValue, ok := actual[k]; !ok || actualValue != expectedValue {
			reason := fmt.Sprintf("map contents differ at key <%v>, expected: <%v> but was: <%v>", k, expected, actual)
			reportAssertionFailure(t, createAssertionFailureMessage(reason, messageFormatAndArgs...))

			return
		}
	}
}

// assertGreaterThan asserts that actual is greater than lowerBound. It will call t.Fatal if it isn't.
func assertGreaterThan[T cmp.Ordered](t *testing.T, lowerBound, actual T, messageFormatAndArgs ...any) {
	t.Helper()

	if actual <= lowerBound {
		reason := fmt.Sprintf("expected: greater than <%v> but was: <%v>", lowerBound, actual)
		reportAssertionFailure(t, createAssertionFailureMessage(reason, messageFormatAndArgs...))
	}
}

// assertGreaterThanOrEqualTo asserts that actual is greater than or equal to lowerBound. It will call t.Fatal if it isn't.
func assertGreaterThanOrEqualTo[T cmp.Ordered](t *testing.T, lowerBound, actual T, messageFormatAndArgs ...any) {
	t.Helper()

	if actual < lowerBound {
		reason := fmt.Sprintf("expected: greater than or equal to <%v> but was: <%v>", lowerBound, actual)
		reportAssertionFailure(t, createAssertionFailureMessage(reason, messageFormatAndArgs...))
	}
}

// assertLessThan asserts that actual is less than upperBound. It will call t.Fatal if it isn't.
func assertLessThan[T cmp.Ordered](t *testing.T, upperBound, actual T, messageFormatAndArgs ...any) {
	t.Helper()

	if actual >= upperBound {
		reason := fmt.Sprintf("expected: less than <%v> but was: <%v>", upperBound, actual)
		reportAssertionFailure(t, createAssertionFailureMessage(reason, messageFormatAndArgs...))
	}
}

// assertLessThanOrEqualTo asserts that actual is less than or equal to upperBound. It will call t.Fatal if it isn't.
func assertLessThanOrEqualTo[T cmp.Ordered](t *testing.T, upperBound, actual T, messageFormatAndArgs ...any) {
	t.Helper()

	if actual > upperBound {
		reason := fmt.Sprintf("expected: less than or equal to <%v> but was: <%v>", upperBound, actual)
		reportAssertionFailure(t, createAssertionFailureMessage(reason, messageFormatAndArgs...))
	}
}

// assertBetween asserts that actual is between lowerBound and upperBound (inclusive). It will call t.Fatal if it isn't.
func assertBetween[T cmp.Ordered](t *testing.T, lowerBound, upperBound, actual T, messageFormatAndArgs ...any) {
	t.Helper()

	if actual < lowerBound || actual > upperBound {
		reason := fmt.Sprintf("expected: between <%v> and <%v> but was: <%v>", lowerBound, upperBound, actual)
		reportAssertionFailure(t, createAssertionFailureMessage(reason, messageFormatAndArgs...))
	}
}

// assertStartsWith asserts that actual starts with prefix. It will call f.Fatal if it doesn't.
func assertStartsWith(t *testing.T, prefix string, actual string, messageFormatAndArgs ...any) {
	t.Helper()

	if !strings.HasPrefix(actual, prefix) {
		reason := fmt.Sprintf("expected: a string starting with <%s> but was: <%s>", prefix, actual)
		reportAssertionFailure(t, createAssertionFailureMessage(reason, messageFormatAndArgs...))
	}
}

// assertEndsWith asserts that actual ends with postfix. It will call f.Fatal if it doesn't.
func assertEndsWith(t *testing.T, postfix string, actual string, messageFormatAndArgs ...any) {
	t.Helper()

	if !strings.HasSuffix(actual, postfix) {
		reason := fmt.Sprintf("expected: a string ending with <%s> but was: <%s>", postfix, actual)
		reportAssertionFailure(t, createAssertionFailureMessage(reason, messageFormatAndArgs...))
	}
}

// assertContains asserts that actual contains substring. It will call f.Fatal if it doesn't.
func assertContains(t *testing.T, substring string, actual string, messageFormatAndArgs ...any) {
	t.Helper()

	if !strings.Contains(actual, substring) {
		reason := fmt.Sprintf("expected: a string containing <%s> but was: <%s>", substring, actual)
		reportAssertionFailure(t, createAssertionFailureMessage(reason, messageFormatAndArgs...))
	}
}

// assertMatchesRegex asserts that actual matches regex, which needs to include start-of-string (^) and end-of-string ($) anchors if necessary.
// It will call f.Fatal if it doesn't.
func assertMatchesRegex(t *testing.T, regex regexp.Regexp, actual string, messageFormatAndArgs ...any) {
	t.Helper()

	if !regex.MatchString(actual) {
		reason := fmt.Sprintf("expected: a string matching regex <%s> but was: <%s>", regex.String(), actual)
		reportAssertionFailure(t, createAssertionFailureMessage(reason, messageFormatAndArgs...))
	}
}

// assertPanics asserts that execution of the supplied executable results in a panic. It returns the value passed to the panic call.
// It will call t.Fatal if no panic occurred.
func assertPanics(t *testing.T, executable func(t *testing.T), messageFormatAndArgs ...any) any {
	t.Helper()

	var result any

	func() {
		defer func() {
			result = recover()
		}()

		executable(t)
	}()

	if result == nil {
		reason := "expected a panic, but no panic occurred"
		reportAssertionFailure(t, createAssertionFailureMessage(reason, messageFormatAndArgs...))

		return nil
	}

	return result
}

// assertInstanceOf asserts that atual is an instance of the function's generic type. It will call t.Fatal if it is not.
func assertInstanceOf[T any](t *testing.T, actual any, messageFormatAndArgs ...any) T { //nolint:ireturn
	t.Helper()

	if v, ok := actual.(T); ok {
		return v
	}

	expectedType := reflect.TypeFor[T]()

	var result T

	if actual == nil {
		reason := fmt.Sprintf("unexpected nil value, expected: <%v>", expectedType)
		reportAssertionFailure(t, createAssertionFailureMessage(reason, messageFormatAndArgs...))

		return result
	}

	reason := fmt.Sprintf("unexpected type, expected: <%v> but was: <%v>", expectedType, reflect.TypeOf(actual))
	reportAssertionFailure(t, createAssertionFailureMessage(reason, messageFormatAndArgs...))

	return result
}

// assertTimeout asserts that execution of the supplied executable completes before the timeout is exceeded. It will call t.Fatal if it does not.
//
// The executable will be executed in the current thread, and this function will not end until the executable has completed.
func assertTimeout[T any](t *testing.T, timeout time.Duration, executable func(t *testing.T) T, messageFormatAndArgs ...any) T { //nolint:ireturn
	t.Helper()

	start := time.Now()

	result := executable(t)

	end := time.Now()

	timeoutInMillis := timeout.Milliseconds()
	durationInMillis := end.Sub(start).Milliseconds()

	if durationInMillis > timeoutInMillis {
		reason := fmt.Sprintf("execution exceeded timeout of %d ms by %d ms", timeoutInMillis, durationInMillis-timeoutInMillis)
		reportAssertionFailure(t, createAssertionFailureMessage(reason, messageFormatAndArgs...))
	}

	return result
}

// assertTimeoutNoReturn asserts that execution of the supplied executable completes before the timeout is exceeded. It will call t.Fatal if it does not.
//
// The executable will be executed in the current thread, and this function will not end until the executable has completed.
func assertTimeoutNoReturn(t *testing.T, timeout time.Duration, executable func(t *testing.T), messageFormatAndArgs ...any) {
	t.Helper()

	assertTimeout(t, timeout, func(t *testing.T) any {
		t.Helper()

		executable(t)

		return nil
	}, messageFormatAndArgs...)
}

// assertTimeoutPreemptivelyf asserts that execution of the supplied executable completes before the timeout is exceeded. It will call t.Fatal if it does not.
func assertTimeoutPreemptively[T any](t *testing.T, timeout time.Duration, executable func(t *testing.T, ctx context.Context) T, messageFormatAndArgs ...any) T { //nolint:ireturn
	t.Helper()

	type executionResult struct {
		value   T
		timeout bool
	}

	resultChan := make(chan executionResult)
	closeChan := make(chan bool)

	timer := time.AfterFunc(timeout, func() {
		var result T
		resultChan <- executionResult{
			value:   result,
			timeout: true,
		}

		closeChan <- true
	})
	defer timer.Stop()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()

		result := executable(t, ctx)

		resultChan <- executionResult{
			value:   result,
			timeout: false,
		}

		closeChan <- true
	}()

	go func() {
		<-closeChan
		<-closeChan
		close(resultChan)
		close(closeChan)
	}()

	result := <-resultChan

	if result.timeout {
		timeoutInMillis := timeout.Milliseconds()
		reason := fmt.Sprintf("execution timed out after %d ms", timeoutInMillis)
		reportAssertionFailure(t, createAssertionFailureMessage(reason, messageFormatAndArgs...))
	}

	return result.value
}

// assertTimeoutPreemptivelyNoReturnf asserts that execution of the supplied executable completes before the timeout is exceeded.
// It will call t.Fatal if it does not.
func assertTimeoutPreemptivelyNoReturn(t *testing.T, timeout time.Duration, executable func(t *testing.T, ctx context.Context), messageFormatAndArgs ...any) {
	t.Helper()

	assertTimeoutPreemptively(t, timeout, func(t *testing.T, ctx context.Context) any {
		t.Helper()

		executable(t, ctx)

		return nil
	}, messageFormatAndArgs...)
}

func createAssertionFailureMessage(reason string, messageFormatAndArgs ...any) string {
	if len(messageFormatAndArgs) == 0 {
		return reason
	}

	messageFormat := fmt.Sprint(messageFormatAndArgs[0])
	messageArgs := messageFormatAndArgs[1:]

	return fmt.Sprintf(messageFormat, messageArgs...) + " ==> " + reason
}

// reportAssertionFailure is an internal function that exists only to support unit testing the functions in this file.
var reportAssertionFailure func(t *testing.T, message string) = func(t *testing.T, message string) { //nolint:gochecknoglobals
	t.Helper()

	t.Fatal(message)
}
