package main

import "testing"

const example = `paste the example here
`

func TestPart1(t *testing.T) {
	if got, want := part1(example), 0; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	if got, want := part2(example), 0; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}
