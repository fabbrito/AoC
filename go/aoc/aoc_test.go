package aoc

import (
	"slices"
	"testing"
)

func TestInts(t *testing.T) {
	got := Ints("p=3,-4: 10|2")
	if want := []int{3, -4, 10, 2}; !slices.Equal(got, want) {
		t.Errorf("Ints = %v, want %v", got, want)
	}
}

func TestMustAtoi(t *testing.T) {
	if got, want := MustAtoi("-42"), -42; got != want {
		t.Errorf("MustAtoi = %d, want %d", got, want)
	}
	defer func() {
		if recover() == nil {
			t.Error("MustAtoi did not panic on junk")
		}
	}()
	MustAtoi("x")
}

func TestQueueOrder(t *testing.T) {
	var q Queue[string]
	q.Push("b", 2)
	q.Push("a", 1)
	if value, priority := q.Pop(); value != "a" || priority != 1 || q.Len() != 1 {
		t.Errorf("Pop = %q at %d, %d left", value, priority, q.Len())
	}
}
