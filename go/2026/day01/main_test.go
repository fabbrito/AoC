package main

import "testing"

const example = `paste the example here
`

func TestPart1(t *testing.T) {
	if got := part1(example); got != 0 {
		t.Errorf("part1 = %d, want %d", got, 0)
	}
}

func TestPart2(t *testing.T) {
	if got := part2(example); got != 0 {
		t.Errorf("part2 = %d, want %d", got, 0)
	}
}
