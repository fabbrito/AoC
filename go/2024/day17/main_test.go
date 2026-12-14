package main

import "testing"

const example = `Register A: 729
Register B: 0
Register C: 0

Program: 0,1,5,4,3,0
`

const quine = `Register A: 2024
Register B: 0
Register C: 0

Program: 0,3,5,4,3,0
`

func TestPart1(t *testing.T) {
	if got, want := part1(example), "4,6,3,5,6,3,5,2,1,0"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestPart2(t *testing.T) {
	if got, want := part2(quine), 117440; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}
