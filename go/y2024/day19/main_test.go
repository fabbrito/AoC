package main

import "testing"

const example = `r, wr, b, g, bwu, rb, gb, br

brwrr
bggr
gbbr
rrbgbr
ubwu
bwurrg
brgr
bbrgwb
`

func TestPart1(t *testing.T) {
	if got, want := part1(example), 6; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	if got, want := part2(example), 16; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}
