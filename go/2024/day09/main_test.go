package main

import "testing"

const example = `2333133121414131402
`

func TestPart1(t *testing.T) {
	if got, want := part1(example), 1928; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	if got, want := part2(example), 2858; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}
