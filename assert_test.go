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

func TestTrueWithTrue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		True(t, true)
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestTrueWithFalse(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		True(t, false)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: <true> but was: <false>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestTrueWithMessageAndFalse(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		True(t, false, "this needed to be %v", true)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to be true ==> expected: <true> but was: <false>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestFalseWithFalse(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		False(t, false)
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestFalseWithTrue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		False(t, true)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: <false> but was: <true>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestFalseWithMessageAndTrue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		False(t, true, "this needed to be %v", false)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to be false ==> expected: <false> but was: <true>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestNilWithNil(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		Nil[string](t, nil)
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestNilWithNonNil(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		s := "foo"

		Nil(t, &s)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: <nil> but was: <foo>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestNilWithMessageAndNonNil(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		s := "foo"

		Nil(t, &s, "this needed to be %v", nil)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to be <nil> ==> expected: <nil> but was: <foo>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestNotNilWithNonNil(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		s := "foo"

		NotNil(t, &s)
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestNotNilWithNil(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		NotNil[string](t, nil)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: not <nil>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestNotNilWithMessageAndNil(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		NotNil[string](t, nil, "this needed to be non-%v", nil)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to be non-<nil> ==> expected: not <nil>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestEqualsWithEqualValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		Equals(t, 5, 5)
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestEqualsWithDifferentValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		Equals(t, 5, 6)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: <5> but was: <6>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestEqualsWithMessageAndDifferentValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		Equals(t, 5, 6, "this needed to be %v", 5)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to be 5 ==> expected: <5> but was: <6>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestNotEqualsWithDifferentValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		NotEquals(t, 5, 6)
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestNotEqualsWithEqualValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		NotEquals(t, 5, 5)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: not equal but was: <5>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestNotEqualsWithMessageAndEqualValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		NotEquals(t, 5, 5, "this needed to not be %v", 5)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to not be 5 ==> expected: not equal but was: <5>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestDeepEqualsWithEqualValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		DeepEquals(t, map[string]any{"a": 1, "b": 2, "c": 3}, map[string]any{"a": 1, "b": 2, "c": 3})
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestDeepEqualsWithDifferentValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		DeepEquals(t, map[string]any{"a": 1, "b": 2, "c": 3}, map[string]any{"a": 1, "b": 2, "c": 4})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: <map[a:1 b:2 c:3]> but was: <map[a:1 b:2 c:4]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestDeepEqualsWithDifferentValueWithSameStringValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		DeepEquals(t, map[string]any{"a": 1, "b": 2, "c": 3}, map[string]any{"a": 1, "b": 2, "c": "3"})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: map[string]interface {}<map[a:1 b:2 c:3]> but was: map[string]interface {}<map[a:1 b:2 c:3]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestDeepEqualsWithDifferentValueWithSameNilInterfaceStringValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		DeepEquals[any](t, "<nil>", nil)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: string<<nil>> but was: <nil>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestDeepEqualsWithMessageAndDifferentValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		DeepEquals(t, map[string]any{"a": 1, "b": 2, "c": 3}, map[string]any{"a": 1, "b": 2, "c": 4}, "this needed to be %v", map[string]any{"a": 1, "b": 2, "c": 3})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to be map[a:1 b:2 c:3] ==> expected: <map[a:1 b:2 c:3]> but was: <map[a:1 b:2 c:4]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestSliceEqualsWithEqualSlices(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		SliceEquals(t, []int{1, 2, 3, 4}, []int{1, 2, 3, 4})
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestSliceEqualsWithDifferentLengths(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		SliceEquals(t, []int{1, 2, 3, 4}, []int{1, 2, 3})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "slice lengths differ, expected: <[1 2 3 4]> but was: <[1 2 3]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestSliceEqualsWithDifferentContent(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		SliceEquals(t, []int{1, 2, 3, 4}, []int{1, 2, 2, 3})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "slice contents differ at index 2, expected: <[1 2 3 4]> but was: <[1 2 2 3]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestSliceEqualsWithMessageAndDifferentLengths(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		SliceEquals(t, []int{1, 2, 3, 4}, []int{1, 2, 3}, "this needed to be %v", []int{1, 2, 3, 4})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to be [1 2 3 4] ==> slice lengths differ, expected: <[1 2 3 4]> but was: <[1 2 3]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestSliceEqualsWithMessageAndDifferentContent(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		SliceEquals(t, []int{1, 2, 3, 4}, []int{1, 2, 2, 3}, "this needed to be %v", []int{1, 2, 3, 4})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to be [1 2 3 4] ==> slice contents differ at index 2, expected: <[1 2 3 4]> but was: <[1 2 2 3]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestSliceEqualsInAnyOrderWithEqualElements(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		SliceEqualsInAnyOrder(t, []int{1, 1, 2, 2, 3, 3, 4, 4}, []int{1, 2, 3, 4, 4, 3, 2, 1})
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestSliceEqualsInAnyOrderWithExpectedElementsMissing(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		SliceEqualsInAnyOrder(t, []int{1, 1, 2, 2, 3, 3, 4, 4}, []int{1, 2, 3, 4, 3, 2})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "slice has no matches for <[1 4]>, expected: <[1 1 2 2 3 3 4 4]> in any order but was: <[1 2 3 4 3 2]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestSliceEqualsInAnyOrderWithUnexpectedElements(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		SliceEqualsInAnyOrder(t, []int{1, 1, 2, 2, 3, 3, 4, 4}, []int{1, 2, 3, 4, 5, 4, 3, 2, 1})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "slice has unexpected element <5>, expected: <[1 1 2 2 3 3 4 4]> in any order but was: <[1 2 3 4 5 4 3 2 1]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestSliceEqualsInAnyOrderWithMessageWithExpectedElementsMissing(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		SliceEqualsInAnyOrder(t, []int{1, 1, 2, 2, 3, 3, 4, 4}, []int{1, 2, 3, 4, 3, 2}, "this needed to be %v in any order", []int{1, 1, 2, 2, 3, 3, 4, 4})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to be [1 1 2 2 3 3 4 4] in any order ==> slice has no matches for <[1 4]>, expected: <[1 1 2 2 3 3 4 4]> in any order but was: <[1 2 3 4 3 2]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestSliceEqualsInAnyOrderWithMessageWithUnexpectedElements(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		SliceEqualsInAnyOrder(t, []int{1, 1, 2, 2, 3, 3, 4, 4}, []int{1, 2, 3, 4, 5, 4, 3, 2, 1}, "this needed to be %v in any order", []int{1, 1, 2, 2, 3, 3, 4, 4})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to be [1 1 2 2 3 3 4 4] in any order ==> slice has unexpected element <5>, expected: <[1 1 2 2 3 3 4 4]> in any order but was: <[1 2 3 4 5 4 3 2 1]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestMapEqualsWithEqualMaps(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		MapEquals(t, map[string]int{"a": 1, "b": 2, "c": 3}, map[string]int{"a": 1, "b": 2, "c": 3})
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestMapEqualsWithDifferentLengths(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		MapEquals(t, map[string]int{"a": 1, "b": 2, "c": 3}, map[string]int{"a": 1, "b": 2})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "map lengths differ, expected: <map[a:1 b:2 c:3]> but was: <map[a:1 b:2]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestMapEqualsWithDifferentValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		MapEquals(t, map[string]int{"a": 1, "b": 2, "c": 3}, map[string]int{"a": 1, "b": 2, "c": 4})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "map contents differ at key <c>, expected: <map[a:1 b:2 c:3]> but was: <map[a:1 b:2 c:4]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestMapEqualsWithDifferentKey(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		MapEquals(t, map[string]int{"a": 1, "b": 2, "c": 3}, map[string]int{"a": 1, "b": 2, "d": 3})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "map contents differ at key <c>, expected: <map[a:1 b:2 c:3]> but was: <map[a:1 b:2 d:3]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestMapEqualsWithMessageAndDifferentLengths(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		MapEquals(t, map[string]int{"a": 1, "b": 2, "c": 3}, map[string]int{"a": 1, "b": 2}, "this needed to be %v", map[string]int{"a": 1, "b": 2, "c": 3})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to be map[a:1 b:2 c:3] ==> map lengths differ, expected: <map[a:1 b:2 c:3]> but was: <map[a:1 b:2]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestMapEqualsWithMessageAndDifferentValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		MapEquals(t, map[string]int{"a": 1, "b": 2, "c": 3}, map[string]int{"a": 1, "b": 2, "c": 4}, "this needed to be %v", map[string]int{"a": 1, "b": 2, "c": 3})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to be map[a:1 b:2 c:3] ==> map contents differ at key <c>, expected: <map[a:1 b:2 c:3]> but was: <map[a:1 b:2 c:4]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestMapEqualsWithMessageAndDifferentKey(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		MapEquals(t, map[string]int{"a": 1, "b": 2, "c": 3}, map[string]int{"a": 1, "b": 2, "d": 3}, "this needed to be %v", map[string]int{"a": 1, "b": 2, "c": 3})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to be map[a:1 b:2 c:3] ==> map contents differ at key <c>, expected: <map[a:1 b:2 c:3]> but was: <map[a:1 b:2 d:3]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestGreaterThanWithLargerValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		GreaterThan(t, 5, 6)
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestGreaterThanWithEqualValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		GreaterThan(t, 5, 5)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: greater than <5> but was: <5>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestGreaterThanWithMessageAndEqualValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		GreaterThan(t, 5, 5, "this needed to be greater than %v", 5)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to be greater than 5 ==> expected: greater than <5> but was: <5>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestGreaterThanOrEqualToWithEqualValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		GreaterThanOrEqualTo(t, 5, 5)
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestGreaterThanOrEqualToWithSmallerValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		GreaterThanOrEqualTo(t, 5, 4)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: greater than or equal to <5> but was: <4>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestGreaterThanOrEqualToWithMessageAndSmallerValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		GreaterThanOrEqualTo(t, 5, 4, "this needed to be greater than or equal to %v", 5)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to be greater than or equal to 5 ==> expected: greater than or equal to <5> but was: <4>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestLessThanWithSmallerValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		LessThan(t, 5, 4)
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestLessThanWithEqualValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		LessThan(t, 5, 5)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: less than <5> but was: <5>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestLessThanWithMessageAndEqualValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		LessThan(t, 5, 5, "this needed to be less than %v", 5)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to be less than 5 ==> expected: less than <5> but was: <5>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestLessThanOrEqualToWithEqualValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		LessThanOrEqualTo(t, 5, 5)
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestLessThanOrEqualToWithLargerValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		LessThanOrEqualTo(t, 5, 6)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: less than or equal to <5> but was: <6>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestLessThanOrEqualToWithMessageAndLargerValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		LessThanOrEqualTo(t, 5, 6, "this needed to be less than or equal to %v", 5)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needed to be less than or equal to 5 ==> expected: less than or equal to <5> but was: <6>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestBetweenWithLowerBoundValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		Between(t, 5, 10, 5)
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestBetweenWithUpperBoundValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		Between(t, 5, 10, 10)
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestBetweenWithSmallerValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		Between(t, 5, 10, 4)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: between <5> and <10> but was: <4>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestBetweenWithLargerValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		Between(t, 5, 10, 11)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: between <5> and <10> but was: <11>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestBetweenWithMessageAndSmallerValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		Between(t, 5, 10, 4, "this should be between %d and %d", 5, 10)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this should be between 5 and 10 ==> expected: between <5> and <10> but was: <4>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestBetweenWithMessageAndLargerValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		Between(t, 5, 10, 11, "this should be between %d and %d", 5, 10)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this should be between 5 and 10 ==> expected: between <5> and <10> but was: <11>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestStartsWithWithPrefix(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		StartsWith(t, "hello", "hello world")
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestStartsWithWithoutPrefix(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		StartsWith(t, "hello", "Hello world")
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: a string starting with <hello> but was: <Hello world>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestStartsWithWithMessageWithoutPrefix(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		StartsWith(t, "hello", "Hello world", "this needs to start with %s", "hello")
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needs to start with hello ==> expected: a string starting with <hello> but was: <Hello world>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestEndsWithWithPostfix(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		EndsWith(t, "world", "hello world")
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestEndsWithWithoutPrefix(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		EndsWith(t, "world", "hello World")
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: a string ending with <world> but was: <hello World>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestEndsWithWithMessageWithoutPrefix(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		EndsWith(t, "world", "hello World", "this needs to end with %s", "world")
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needs to end with world ==> expected: a string ending with <world> but was: <hello World>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestContainsWithSubstring(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		Contains(t, "lo wo", "hello world")
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestContainsWithoutSubstring(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		Contains(t, "lo wo", "hello World")
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: a string containing <lo wo> but was: <hello World>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestContansWithMessageWithoutSubstring(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		Contains(t, "lo wo", "hello World", "this needs to contain %s", "lo wo")
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needs to contain lo wo ==> expected: a string containing <lo wo> but was: <hello World>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestMatchesRegexWithMatch(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		MatchesRegex(t, *regexp.MustCompile("lo wo"), "hello world")
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestMatchesRegexWithoutMatch(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		MatchesRegex(t, *regexp.MustCompile("^lo wo"), "hello world")
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: a string matching regex <^lo wo> but was: <hello world>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestMatchesRegexWithMessageWithoutMatch(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		MatchesRegex(t, *regexp.MustCompile("^lo wo"), "hello world", "this needs to match %s", "^lo wo")
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needs to match ^lo wo ==> expected: a string matching regex <^lo wo> but was: <hello world>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestContainsElementWithElementFound(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		ContainsElement(t, 3, []int{1, 2, 3, 4})
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestContainsElementWithElementNotFound(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		ContainsElement(t, 5, []int{1, 2, 3, 4})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: a slice containing element <5> but was: <[1 2 3 4]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestContainsElementWithMessageWithElementNotFound(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		ContainsElement(t, 5, []int{1, 2, 3, 4}, "this needs to contain element %d", 5)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needs to contain element 5 ==> expected: a slice containing element <5> but was: <[1 2 3 4]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestContainsKeyWithKeyFound(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		ContainsKey(t, "b", map[string]int{"a": 1, "b": 2, "c": 3})
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestContainsKeyWithKeyNotFound(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		ContainsKey(t, "d", map[string]int{"a": 1, "b": 2, "c": 3})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: a map containing key <d> but was: <map[a:1 b:2 c:3]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestContainsKeyWithMessageWithKeyNotFound(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		ContainsKey(t, "d", map[string]int{"a": 1, "b": 2, "c": 3}, "this needs to contain key %s", "d")
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needs to contain key d ==> expected: a map containing key <d> but was: <map[a:1 b:2 c:3]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestContainsValueWithValueFound(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		ContainsValue(t, 2, map[string]int{"a": 1, "b": 2, "c": 3})
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestContainsValueWithValueNotFound(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		ContainsValue(t, 4, map[string]int{"a": 1, "b": 2, "c": 3})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: a map containing value <4> but was: <map[a:1 b:2 c:3]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestContainsValueWithMessageWithValueNotFound(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		ContainsValue(t, 4, map[string]int{"a": 1, "b": 2, "c": 3}, "this needs to contain value %d", 4)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needs to contain value 4 ==> expected: a map containing value <4> but was: <map[a:1 b:2 c:3]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestContainsMappingWithKeyFoundAndEqualValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		ContainsMapping(t, "b", 2, map[string]int{"a": 1, "b": 2, "c": 3})
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestContainsMappingWithKeyNotFound(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		ContainsMapping(t, "d", 2, map[string]int{"a": 1, "b": 2, "c": 3})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: a map containing mapping <d>:<2> but was: <map[a:1 b:2 c:3]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestContainsMappingWithKeyFoundAndDifferentValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		ContainsMapping(t, "b", 3, map[string]int{"a": 1, "b": 2, "c": 3})
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "expected: a map containing mapping <b>:<3> but was: <map[a:1 b:2 c:3]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestContainsMappingWithMessageWithKeyNotFound(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		ContainsMapping(t, "d", 2, map[string]int{"a": 1, "b": 2, "c": 3}, "this needs to contain mapping %s:%d", "d", 2)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needs to contain mapping d:2 ==> expected: a map containing mapping <d>:<2> but was: <map[a:1 b:2 c:3]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestContainsMappingWithMessageWithKeyFoundAndDifferentValue(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		ContainsMapping(t, "b", 3, map[string]int{"a": 1, "b": 2, "c": 3}, "this needs to contain mapping %s:%d", "b", 3)
	})

	if !result.failed {
		t.Fatalf("expected failure but got success; output: %s", result.output)
	}

	expected := "this needs to contain mapping b:3 ==> expected: a map containing mapping <b>:<3> but was: <map[a:1 b:2 c:3]>"

	if result.output != expected {
		t.Fatalf("expected output: <%v> but was: <%v>", expected, result.output)
	}
}

func TestPanicsWithPanic(t *testing.T) {
	var panicked any

	result := runTest(t, func(t *testing.T) {
		t.Helper()

		panicked = Panics(t, func(t *testing.T) {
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

func TestPanicsWithNoPanic(t *testing.T) {
	var panicked any

	result := runTest(t, func(t *testing.T) {
		t.Helper()

		panicked = Panics(t, func(t *testing.T) {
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

func TestPanicsWithMessageAndNoPanic(t *testing.T) {
	var panicked any

	result := runTest(t, func(t *testing.T) {
		t.Helper()

		panicked = Panics(t, func(t *testing.T) {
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

func TestInstanceOfWithInstance(t *testing.T) {
	var instance *string

	result := runTest(t, func(t *testing.T) {
		t.Helper()

		s := "foo"

		instance = InstanceOf[*string](t, &s)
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

func TestInstanceOfWithNonInstance(t *testing.T) {
	var instance *string

	result := runTest(t, func(t *testing.T) {
		t.Helper()

		b := true

		instance = InstanceOf[*string](t, b)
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

func TestInstanceOfWithNil(t *testing.T) {
	var instance *string

	result := runTest(t, func(t *testing.T) {
		t.Helper()

		instance = InstanceOf[*string](t, nil)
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

func TestInstanceOfWithMessageAndNonInstance(t *testing.T) {
	var instance *string

	result := runTest(t, func(t *testing.T) {
		t.Helper()

		b := true

		instance = InstanceOf[*string](t, b, "this needed to be a %v", reflect.TypeFor[*string]())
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

func TestInstanceOfWithMessageAndNil(t *testing.T) {
	var instance *string

	result := runTest(t, func(t *testing.T) {
		t.Helper()

		instance = InstanceOf[*string](t, nil, "this needed to be a %v", reflect.TypeFor[*string]())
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

func TestTimeoutEndsWithinTimeout(t *testing.T) {
	var executableResult string

	result := runTest(t, func(t *testing.T) {
		t.Helper()

		executableResult = Timeout(t, 50*time.Millisecond, func(t *testing.T) string {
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

func TestTimeoutDoesNotEndWithinTimeout(t *testing.T) {
	var executableResult string

	result := runTest(t, func(t *testing.T) {
		t.Helper()

		executableResult = Timeout(t, 30*time.Millisecond, func(t *testing.T) string {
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

func TestTimeoutWithMessageDoesNotEndWithinTimeout(t *testing.T) {
	var executableResult string

	result := runTest(t, func(t *testing.T) {
		t.Helper()

		executableResult = Timeout(t, 30*time.Millisecond, func(t *testing.T) string {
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

func TestTimeoutNoReturnEndsWithinTimeout(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		TimeoutNoReturn(t, 50*time.Millisecond, func(t *testing.T) {
			t.Helper()

			time.Sleep(40 * time.Millisecond)
		})
	})

	if result.failed {
		t.Fatalf("expected success but got failure; output: %s", result.output)
	}
}

func TestTimeoutNoReturnDoesNotEndWithinTimeout(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		TimeoutNoReturn(t, 30*time.Millisecond, func(t *testing.T) {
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

func TestTimeoutNoReturnWithMessageDoesNotEndWithinTimeout(t *testing.T) {
	result := runTest(t, func(t *testing.T) {
		t.Helper()

		TimeoutNoReturn(t, 30*time.Millisecond, func(t *testing.T) {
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

func TestTimeoutPreemptivelyEndsWithinTimeout(t *testing.T) {
	var executableResult string

	result := runTest(t, func(t *testing.T) {
		t.Helper()

		executableResult = TimeoutPreemptively(t, 50*time.Millisecond, func(t *testing.T, _ context.Context) string {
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

func TestTimeoutPreemptivelyDoesNotEndWithinTimeout(t *testing.T) {
	var executableResult string

	result := runTest(t, func(t *testing.T) {
		t.Helper()

		executableResult = TimeoutPreemptively(t, 30*time.Millisecond, func(t *testing.T, _ context.Context) string {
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

func TestTimeoutPreemptivelyWithMessageDoesNotEndWithinTimeout(t *testing.T) {
	var executableResult string

	result := runTest(t, func(t *testing.T) {
		t.Helper()

		executableResult = TimeoutPreemptively(t, 30*time.Millisecond, func(t *testing.T, _ context.Context) string {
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

func TestTimeoutPreemptivelyNoReturnEndsWithinTimeout(t *testing.T) {
	finished := false

	result := runTest(t, func(t *testing.T) {
		t.Helper()

		TimeoutPreemptivelyNoReturn(t, 50*time.Millisecond, func(t *testing.T, _ context.Context) {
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

func TestTimeoutPreemptivelyNoReturnDoesNotEndWithinTimeout(t *testing.T) {
	finished := false

	result := runTest(t, func(t *testing.T) {
		t.Helper()

		TimeoutPreemptivelyNoReturn(t, 30*time.Millisecond, func(t *testing.T, _ context.Context) {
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

func TestTimeoutPreemptivelyNoReturnWithMessageDoesNotEndWithinTimeout(t *testing.T) {
	finished := false

	result := runTest(t, func(t *testing.T) {
		t.Helper()

		TimeoutPreemptivelyNoReturn(t, 30*time.Millisecond, func(t *testing.T, _ context.Context) {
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
