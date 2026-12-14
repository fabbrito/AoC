package main

import "testing"

const example = `125 17
`

func TestPart1(t *testing.T) {
	if got, want := part1(example), 55312; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	if got, want := part2(example), 65601038650482; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}
