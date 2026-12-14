package main

import "testing"

const example = `3   4
4   3
2   5
1   3
3   9
3   3
`

func TestPart1(t *testing.T) {
	if got, want := part1(example), 11; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	if got, want := part2(example), 31; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}
