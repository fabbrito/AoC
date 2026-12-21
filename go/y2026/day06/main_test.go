package main

import (
	"maps"
	"slices"
	"testing"
)

const example = `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3
`

// sortedParse is parse with each neighbour list in ascending order, so two
// graphs can be compared with maps.EqualFunc and slices.Equal.
func sortedParse(input string) map[int][]int {
	got := parse(input)
	for _, ns := range got {
		slices.Sort(ns)
	}
	return got
}

func TestParse(t *testing.T) {
	want := map[int][]int{
		1: {3, 4, 6},
		2: {5, 9},
		3: {1, 8},
		4: {1, 9},
		5: {2, 6, 7},
		6: {1, 5, 8, 9},
		7: {5, 8},
		8: {3, 6, 7},
		9: {2, 4, 6},
	}
	if got := sortedParse(example); !maps.EqualFunc(got, want, slices.Equal) {
		t.Errorf("parse(example) = %v, want %v", got, want)
	}
}

func TestParseUndirected(t *testing.T) {
	want := map[int][]int{
		1: {2, 3},
		2: {1},
		3: {1},
	}
	if got := sortedParse("1-2,3"); !maps.EqualFunc(got, want, slices.Equal) {
		t.Errorf("parse(\"1-2,3\") = %v, want %v", got, want)
	}
}

func TestParseKeepsEarlierNeighbours(t *testing.T) {
	// Line 2-3 must append to 2, not overwrite the 1 recorded by line 1-2.
	want := map[int][]int{
		1: {2},
		2: {1, 3},
		3: {2},
	}
	if got := sortedParse("1-2\n2-3"); !maps.EqualFunc(got, want, slices.Equal) {
		t.Errorf("parse(\"1-2\\n2-3\") = %v, want %v", got, want)
	}
}

func TestPart1(t *testing.T) {
	if got, want := part1(example), 6; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func TestLocate(t *testing.T) {
	got := locate(relCoords(parse(example)),
		[3]light{{1, 11, 20}, {2, 10, 22}, {3, 12, 20}},
		7,
	)
	if want := (light{7, 12, 22}); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}
