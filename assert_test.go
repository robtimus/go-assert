package assert

import (
	"bytes"
	"context"
	"log"
	"reflect"
	"regexp"
	"testing"
	"time"
)

func TestAssertTrueWithTrue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertTrue(t, true)
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestAssertTrueWithFalse(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertTrue(t, false)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: <true> but was: <false>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertTrueWithMessageAndFalse(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertTrue(t, false, "this needed to be %v", true)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to be true ==> expected: <true> but was: <false>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertFalseWithFalse(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertFalse(t, false)
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestAssertFalseWithTrue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertFalse(t, true)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: <false> but was: <true>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertFalseWithMessageAndTrue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertFalse(t, true, "this needed to be %v", false)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to be false ==> expected: <false> but was: <true>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertNilWithNil(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertNil[string](t, nil)
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestAssertNilWithNonNil(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		s := "foo"

		assertNil(t, &s)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: <nil> but was: <foo>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertNilWithMessageAndNonNil(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		s := "foo"

		assertNil(t, &s, "this needed to be %v", nil)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to be <nil> ==> expected: <nil> but was: <foo>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertNotNilWithNonNil(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		s := "foo"

		assertNotNil(t, &s)
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestAssertNotNilWithNil(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertNotNil[string](t, nil)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: not <nil>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertNotNilWithMessageAndNil(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertNotNil[string](t, nil, "this needed to be non-%v", nil)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to be non-<nil> ==> expected: not <nil>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertEqualsWithEqualValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertEquals(t, 5, 5)
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestAssertEqualsWithDifferentValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertEquals(t, 5, 6)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: <5> but was: <6>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertEqualsWithMessageAndDifferentValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertEquals(t, 5, 6, "this needed to be %v", 5)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to be 5 ==> expected: <5> but was: <6>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertNotEqualsWithDifferentValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertNotEquals(t, 5, 6)
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestAssertNotEqualsWithEqualValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertNotEquals(t, 5, 5)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: not equal but was: <5>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertNotEqualsWithMessageAndEqualValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertNotEquals(t, 5, 5, "this needed to not be %v", 5)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to not be 5 ==> expected: not equal but was: <5>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertDeepEqualsWithEqualValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertDeepEquals(t, map[string]any{"a": 1, "b": 2, "c": 3}, map[string]any{"a": 1, "b": 2, "c": 3})
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestAssertDeepEqualsWithDifferentValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertDeepEquals(t, map[string]any{"a": 1, "b": 2, "c": 3}, map[string]any{"a": 1, "b": 2, "c": 4})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: <map[a:1 b:2 c:3]> but was: <map[a:1 b:2 c:4]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertDeepEqualsWithDifferentValueWithSameStringValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertDeepEquals(t, map[string]any{"a": 1, "b": 2, "c": 3}, map[string]any{"a": 1, "b": 2, "c": "3"})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: map[string]interface {}<map[a:1 b:2 c:3]> but was: map[string]interface {}<map[a:1 b:2 c:3]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertDeepEqualsWithDifferentValueWithSameNilInterfaceStringValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertDeepEquals[any](t, "<nil>", nil)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: string<<nil>> but was: <nil>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertDeepEqualsWithMessageAndDifferentValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertDeepEquals(t, map[string]any{"a": 1, "b": 2, "c": 3}, map[string]any{"a": 1, "b": 2, "c": 4}, "this needed to be %v", map[string]any{"a": 1, "b": 2, "c": 3})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to be map[a:1 b:2 c:3] ==> expected: <map[a:1 b:2 c:3]> but was: <map[a:1 b:2 c:4]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertSliceEqualsWithEqualSlices(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertSliceEquals(t, []int{1, 2, 3, 4}, []int{1, 2, 3, 4})
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestAssertSliceEqualsWithDifferentLengths(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertSliceEquals(t, []int{1, 2, 3, 4}, []int{1, 2, 3})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "slice lengths differ, expected: <[1 2 3 4]> but was: <[1 2 3]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertSliceEqualsWithDifferentContent(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertSliceEquals(t, []int{1, 2, 3, 4}, []int{1, 2, 2, 3})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "slice contents differ at index 2, expected: <[1 2 3 4]> but was: <[1 2 2 3]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertSliceEqualsWithMessageAndDifferentLengths(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertSliceEquals(t, []int{1, 2, 3, 4}, []int{1, 2, 3}, "this needed to be %v", []int{1, 2, 3, 4})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to be [1 2 3 4] ==> slice lengths differ, expected: <[1 2 3 4]> but was: <[1 2 3]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertSliceEqualsWithMessageAndDifferentContent(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertSliceEquals(t, []int{1, 2, 3, 4}, []int{1, 2, 2, 3}, "this needed to be %v", []int{1, 2, 3, 4})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to be [1 2 3 4] ==> slice contents differ at index 2, expected: <[1 2 3 4]> but was: <[1 2 2 3]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertMapEqualsWithEqualMaps(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertMapEquals(t, map[string]int{"a": 1, "b": 2, "c": 3}, map[string]int{"a": 1, "b": 2, "c": 3})
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestAssertMapEqualsWithDifferentLengths(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertMapEquals(t, map[string]int{"a": 1, "b": 2, "c": 3}, map[string]int{"a": 1, "b": 2})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "map lengths differ, expected: <map[a:1 b:2 c:3]> but was: <map[a:1 b:2]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertMapEqualsWithDifferentValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertMapEquals(t, map[string]int{"a": 1, "b": 2, "c": 3}, map[string]int{"a": 1, "b": 2, "c": 4})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "map contents differ at key <c>, expected: <map[a:1 b:2 c:3]> but was: <map[a:1 b:2 c:4]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertMapEqualsWithDifferentKey(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertMapEquals(t, map[string]int{"a": 1, "b": 2, "c": 3}, map[string]int{"a": 1, "b": 2, "d": 3})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "map contents differ at key <c>, expected: <map[a:1 b:2 c:3]> but was: <map[a:1 b:2 d:3]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertMapEqualsWithMessageAndDifferentLengths(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertMapEquals(t, map[string]int{"a": 1, "b": 2, "c": 3}, map[string]int{"a": 1, "b": 2}, "this needed to be %v", map[string]int{"a": 1, "b": 2, "c": 3})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to be map[a:1 b:2 c:3] ==> map lengths differ, expected: <map[a:1 b:2 c:3]> but was: <map[a:1 b:2]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertMapEqualsWithMessageAndDifferentValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertMapEquals(t, map[string]int{"a": 1, "b": 2, "c": 3}, map[string]int{"a": 1, "b": 2, "c": 4}, "this needed to be %v", map[string]int{"a": 1, "b": 2, "c": 3})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to be map[a:1 b:2 c:3] ==> map contents differ at key <c>, expected: <map[a:1 b:2 c:3]> but was: <map[a:1 b:2 c:4]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertMapEqualsWithMessageAndDifferentKey(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertMapEquals(t, map[string]int{"a": 1, "b": 2, "c": 3}, map[string]int{"a": 1, "b": 2, "d": 3}, "this needed to be %v", map[string]int{"a": 1, "b": 2, "c": 3})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to be map[a:1 b:2 c:3] ==> map contents differ at key <c>, expected: <map[a:1 b:2 c:3]> but was: <map[a:1 b:2 d:3]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertGreaterThanWithLargerValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertGreaterThan(t, 5, 6)
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestAssertGreaterThanWithEqualValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertGreaterThan(t, 5, 5)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: greater than <5> but was: <5>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertGreaterThanWithMessageAndEqualValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertGreaterThan(t, 5, 5, "this needed to be greater than %v", 5)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to be greater than 5 ==> expected: greater than <5> but was: <5>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertGreaterThanOrEqualToWithEqualValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertGreaterThanOrEqualTo(t, 5, 5)
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestAssertGreaterThanOrEqualToWithSmallerValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertGreaterThanOrEqualTo(t, 5, 4)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: greater than or equal to <5> but was: <4>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertGreaterThanOrEqualToWithMessageAndSmallerValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertGreaterThanOrEqualTo(t, 5, 4, "this needed to be greater than or equal to %v", 5)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to be greater than or equal to 5 ==> expected: greater than or equal to <5> but was: <4>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertLessThanWithSmallerValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertLessThan(t, 5, 4)
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestAssertLessThanWithEqualValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertLessThan(t, 5, 5)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: less than <5> but was: <5>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertLessThanWithMessageAndEqualValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertLessThan(t, 5, 5, "this needed to be less than %v", 5)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to be less than 5 ==> expected: less than <5> but was: <5>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertLessThanOrEqualToWithEqualValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertLessThanOrEqualTo(t, 5, 5)
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestAssertLessThanOrEqualToWithLargerValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertLessThanOrEqualTo(t, 5, 6)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: less than or equal to <5> but was: <6>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertLessThanOrEqualToWithMessageAndLargerValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertLessThanOrEqualTo(t, 5, 6, "this needed to be less than or equal to %v", 5)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to be less than or equal to 5 ==> expected: less than or equal to <5> but was: <6>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertBetweenWithLowerBoundValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertBetween(t, 5, 10, 5)
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestAssertBetweenWithUpperBoundValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertBetween(t, 5, 10, 10)
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestAssertBetweenWithSmallerValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertBetween(t, 5, 10, 4)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: between <5> and <10> but was: <4>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertBetweenWithLargerValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertBetween(t, 5, 10, 11)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: between <5> and <10> but was: <11>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertBetweenWithMessageAndSmallerValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertBetween(t, 5, 10, 4, "this should be between %d and %d", 5, 10)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this should be between 5 and 10 ==> expected: between <5> and <10> but was: <4>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertBetweenWithMessageAndLargerValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertBetween(t, 5, 10, 11, "this should be between %d and %d", 5, 10)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this should be between 5 and 10 ==> expected: between <5> and <10> but was: <11>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertStartsWithWithPrefix(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertStartsWith(t, "hello", "hello world")
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestAssertStartsWithWithoutPrefix(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertStartsWith(t, "hello", "Hello world")
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: a string starting with <hello> but was: <Hello world>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertStartsWithWithMessageWithoutPrefix(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertStartsWith(t, "hello", "Hello world", "this needs to start with %s", "hello")
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needs to start with hello ==> expected: a string starting with <hello> but was: <Hello world>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertEndsWithWithPostfix(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertEndsWith(t, "world", "hello world")
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestAssertEndsWithWithoutPrefix(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertEndsWith(t, "world", "hello World")
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: a string ending with <world> but was: <hello World>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertEndsWithWithMessageWithoutPrefix(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertEndsWith(t, "world", "hello World", "this needs to end with %s", "world")
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needs to end with world ==> expected: a string ending with <world> but was: <hello World>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertContainsWithSubstring(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertContains(t, "lo wo", "hello world")
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestAssertContainsWithoutSubstring(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertContains(t, "lo wo", "hello World")
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: a string containing <lo wo> but was: <hello World>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertContansWithMessageWithoutSubstring(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertContains(t, "lo wo", "hello World", "this needs to contain %s", "lo wo")
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needs to contain lo wo ==> expected: a string containing <lo wo> but was: <hello World>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertMatchesRegexWithMatch(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertMatchesRegex(t, *regexp.MustCompile("lo wo"), "hello world")
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestAssertMatchesRegexWithoutMatch(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertMatchesRegex(t, *regexp.MustCompile("^lo wo"), "hello world")
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: a string matching regex <^lo wo> but was: <hello world>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertMatchesRegexWithMessageWithoutMatch(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertMatchesRegex(t, *regexp.MustCompile("^lo wo"), "hello world", "this needs to match %s", "^lo wo")
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needs to match ^lo wo ==> expected: a string matching regex <^lo wo> but was: <hello world>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertPanicsWithPanic(t *testing.T) {
	var panicked any

	result := runTest(t, func(t *testing.T) {
		t.Helper()

		panicked = assertPanics(t, func(t *testing.T) {
			t.Helper()

			log.Panic("eek!")
		})
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}

	expected := "eek!"

	if panicked != expected {
		t.Fatalf("expected panic: <%v> but was: <%v>", expected, result.output)
	}
}

func TestAssertPanicsWithNoPanic(t *testing.T) {
	var panicked any

	result := runTest(t, func(t *testing.T) {
		t.Helper()

		panicked = assertPanics(t, func(t *testing.T) {
			t.Helper()
		})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected a panic, but no panic occurred"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}

	if panicked != nil {
		t.Fatalf("expected panic: <%v> but was: <%v>", nil, result.output)
	}
}

func TestAssertPanicsWithMessageAndNoPanic(t *testing.T) {
	var panicked any

	result := runTest(t, func(t *testing.T) {
		t.Helper()

		panicked = assertPanics(t, func(t *testing.T) {
			t.Helper()
		}, "this needed to panic with %v", "eek!")
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to panic with eek! ==> expected a panic, but no panic occurred"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}

	if panicked != nil {
		t.Fatalf("expected panic: <%v> but was: <%v>", nil, result.output)
	}
}

func TestAssertInstanceOfWithInstance(t *testing.T) {
	var instance *string

	result := runTest(t, func(t *testing.T) {
		t.Helper()

		s := "foo"

		instance = assertInstanceOf[*string](t, &s)
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}

	expected := "foo'"

	if instance == nil {
		t.Fatalf("expected result: <%v> but was: <nil>", expected)
	}

	if *instance != "foo" {
		t.Fatalf("expected result: <%v> but was: <%v>", expected, *instance)
	}
}

func TestAssertInstanceOfWithNonInstance(t *testing.T) {
	var instance *string

	result := runTest(t, func(t *testing.T) {
		t.Helper()

		b := true

		instance = assertInstanceOf[*string](t, b)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "unexpected type, expected: <*string> but was: <bool>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}

	if instance != nil {
		t.Fatalf("expected result: <nil> but was: <%v>", instance)
	}
}

func TestAssertInstanceOfWithNil(t *testing.T) {
	var instance *string

	result := runTest(t, func(t *testing.T) {
		t.Helper()

		instance = assertInstanceOf[*string](t, nil)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "unexpected nil value, expected: <*string>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}

	if instance != nil {
		t.Fatalf("expected result: <nil> but was: <%v>", instance)
	}
}

func TestAssertInstanceOfWithMessageAndNonInstance(t *testing.T) {
	var instance *string

	result := runTest(t, func(t *testing.T) {
		t.Helper()

		b := true

		instance = assertInstanceOf[*string](t, b, "this needed to be a %v", reflect.TypeFor[*string]())
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to be a *string ==> unexpected type, expected: <*string> but was: <bool>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}

	if instance != nil {
		t.Fatalf("expected result: <nil> but was: <%v>", instance)
	}
}

func TestAssertInstanceOfWithMessageAndNil(t *testing.T) {
	var instance *string

	result := runTest(t, func(t *testing.T) {
		t.Helper()

		instance = assertInstanceOf[*string](t, nil, "this needed to be a %v", reflect.TypeFor[*string]())
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to be a *string ==> unexpected nil value, expected: <*string>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}

	if instance != nil {
		t.Fatalf("expected result: <nil> but was: <%v>", instance)
	}
}

func TestAssertTimeoutEndsWithinTimeout(t *testing.T) {
	var executableResult string

	result := runTest(t, func(t *testing.T) {
		t.Helper()

		executableResult = assertTimeout(t, 50*time.Millisecond, func(t *testing.T) string {
			t.Helper()

			time.Sleep(40 * time.Millisecond)

			return "foo"
		})
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}

	expected := "foo"

	if executableResult != expected {
		t.Fatalf("expected result: <%v> but was: <%v>", expected, executableResult)
	}
}

func TestAssertTimeoutDoesNotEndWithinTimeout(t *testing.T) {
	var executableResult string

	result := runTest(t, func(t *testing.T) {
		t.Helper()

		executableResult = assertTimeout(t, 30*time.Millisecond, func(t *testing.T) string {
			t.Helper()

			time.Sleep(40 * time.Millisecond)

			return "foo"
		})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expectedRegex := regexp.MustCompile(`execution exceeded timeout of 30 ms by \d+`)

	if !expectedRegex.MatchString(result.output) {
		t.Fatalf("expected output: matching <%v> but was: <%v>", expectedRegex, result.output)
	}

	expected := "foo"

	if executableResult != expected {
		t.Fatalf("expected result: <%v> but was: <%v>", expected, executableResult)
	}
}

func TestAssertTimeoutWithMessageDoesNotEndWithinTimeout(t *testing.T) {
	var executableResult string

	result := runTest(t, func(t *testing.T) {
		t.Helper()

		executableResult = assertTimeout(t, 30*time.Millisecond, func(t *testing.T) string {
			t.Helper()

			time.Sleep(40 * time.Millisecond)

			return "foo"
		}, "this needed to end within %d ms", 50)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expectedRegex := regexp.MustCompile(`this needed to end within 50 ms ==> execution exceeded timeout of 30 ms by \d+`)

	if !expectedRegex.MatchString(result.output) {
		t.Fatalf("expected output: matching <%v> but was: <%v>", expectedRegex, result.output)
	}

	expected := "foo"

	if executableResult != expected {
		t.Fatalf("expected result: <%v> but was: <%v>", expected, executableResult)
	}
}

func TestAssertTimeoutNoReturnEndsWithinTimeout(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertTimeoutNoReturn(t, 50*time.Millisecond, func(t *testing.T) {
			t.Helper()

			time.Sleep(40 * time.Millisecond)
		})
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestAssertTimeoutNoReturnDoesNotEndWithinTimeout(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertTimeoutNoReturn(t, 30*time.Millisecond, func(t *testing.T) {
			t.Helper()

			time.Sleep(40 * time.Millisecond)
		})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expectedRegex := regexp.MustCompile(`execution exceeded timeout of 30 ms by \d+`)

	if !expectedRegex.MatchString(result.output) {
		t.Fatalf("expected output: matching <%v> but was: <%v>", expectedRegex, result.output)
	}
}

func TestAssertTimeoutNoReturnWithMessageDoesNotEndWithinTimeout(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertTimeoutNoReturn(t, 30*time.Millisecond, func(t *testing.T) {
			t.Helper()

			time.Sleep(40 * time.Millisecond)
		}, "this needed to end within %d ms", 50)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expectedRegex := regexp.MustCompile(`this needed to end within 50 ms ==> execution exceeded timeout of 30 ms by \d+`)

	if !expectedRegex.MatchString(result.output) {
		t.Fatalf("expected output: matching <%v> but was: <%v>", expectedRegex, result.output)
	}
}

func TestAssertTimeoutPreemptivelyEndsWithinTimeout(t *testing.T) {
	var executableResult string

	result := runTest(t, func(t *testing.T) {
		t.Helper()

		executableResult = assertTimeoutPreemptively(t, 50*time.Millisecond, func(t *testing.T, _ context.Context) string {
			t.Helper()

			time.Sleep(40 * time.Millisecond)

			return "foo"
		})
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}

	expected := "foo"

	if executableResult != expected {
		t.Fatalf("expected result: <%v> but was: <%v>", expected, executableResult)
	}
}

func TestAssertTimeoutPreemptivelyDoesNotEndWithinTimeout(t *testing.T) {
	var executableResult string

	result := runTest(t, func(t *testing.T) {
		t.Helper()

		executableResult = assertTimeoutPreemptively(t, 30*time.Millisecond, func(t *testing.T, _ context.Context) string {
			t.Helper()

			time.Sleep(40 * time.Millisecond)

			return "foo"
		})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "execution timed out after 30 ms"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}

	expected = ""

	if executableResult != expected {
		t.Fatalf("expected result: <%v> but was: <%v>", expected, executableResult)
	}
}

func TestAssertTimeoutPreemptivelyWithMessageDoesNotEndWithinTimeout(t *testing.T) {
	var executableResult string

	result := runTest(t, func(t *testing.T) {
		t.Helper()

		executableResult = assertTimeoutPreemptively(t, 30*time.Millisecond, func(t *testing.T, _ context.Context) string {
			t.Helper()

			time.Sleep(40 * time.Millisecond)

			return "foo"
		}, "this needed to end within %d ms", 30)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to end within 30 ms ==> execution timed out after 30 ms"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}

	expected = ""

	if executableResult != expected {
		t.Fatalf("expected result: <%v> but was: <%v>", expected, executableResult)
	}
}

func TestAssertTimeoutPreemptivelyNoReturnEndsWithinTimeout(t *testing.T) {
	finished := false

	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertTimeoutPreemptivelyNoReturn(t, 50*time.Millisecond, func(t *testing.T, _ context.Context) {
			t.Helper()

			time.Sleep(40 * time.Millisecond)

			finished = true
		})
	})

	// capture now, check later
	hasFinished := finished

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}

	if !hasFinished {
		t.Fatalf("expected executable to have finished")
	}
}

func TestAssertTimeoutPreemptivelyNoReturnDoesNotEndWithinTimeout(t *testing.T) {
	finished := false

	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertTimeoutPreemptivelyNoReturn(t, 30*time.Millisecond, func(t *testing.T, _ context.Context) {
			t.Helper()

			time.Sleep(40 * time.Millisecond)

			finished = true
		})
	})

	// capture now, check later
	hasFinished := finished

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "execution timed out after 30 ms"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}

	if hasFinished {
		t.Fatalf("expected executable to not have finished")
	}
}

func TestAssertTimeoutPreemptivelyNoReturnWithMessageDoesNotEndWithinTimeout(t *testing.T) {
	finished := false

	result := runTest(t, func(t *testing.T) {
		t.Helper()

		assertTimeoutPreemptivelyNoReturn(t, 30*time.Millisecond, func(t *testing.T, _ context.Context) {
			t.Helper()

			time.Sleep(40 * time.Millisecond)

			finished = true
		}, "this needed to end within %d ms", 30)
	})

	// capture now, check later
	hasFinished := finished

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to end within 30 ms ==> execution timed out after 30 ms"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}

	if hasFinished {
		t.Fatalf("expected executable to not have finished")
	}
}

func TestCreateAssertionFailureMessageNoFormatOrArgs(t *testing.T) {
	result := createAssertionFailureMessage("test reason")

	expected := "test reason"

	if result != expected {
		t.Fatalf("expected: <%v> but was: <%v>", expected, result)
	}
}

func TestCreateAssertionFailureMessageWithFormatNoArgs(t *testing.T) {
	result := createAssertionFailureMessage("test reason", "test message")

	expected := "test message ==> test reason"

	if result != expected {
		t.Fatalf("expected: <%v> but was: <%v>", expected, result)
	}
}

func TestCreateAssertionFailureMessageWithMessageAndArgs(t *testing.T) {
	result := createAssertionFailureMessage("test reason", "test message with int value %d and string value %s", 1, "foo")

	expected := "test message with int value 1 and string value foo ==> test reason"

	if result != expected {
		t.Fatalf("expected: <%v> but was: <%v>", expected, result)
	}
}

type testResult struct {
	failed bool
	output string
}

func runTest(t *testing.T, executable func(t *testing.T)) testResult {
	t.Helper()

	originalFatal := reportAssertionFailure

	failed := false
	buffer := &bytes.Buffer{}

	reportAssertionFailure = func(_ *testing.T, message string) {
		failed = true

		buffer.WriteString(message)
	}

	output := make(chan testResult)

	go func() {
		defer func() {
			output <- testResult{
				failed: failed,
				output: buffer.String(),
			}

			reportAssertionFailure = originalFatal

			close(output)
		}()

		executable(t)
	}()

	return <-output
}
