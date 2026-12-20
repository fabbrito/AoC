package main

import (
	"slices"
	"testing"
)

const example = `[9] [*9] [/2] [1->9] [oct] [bksp]
`

func TestParseButtons(t *testing.T) {
	want := []button{
		{kind: appendDigit, a: 9},
		{kind: multiply, a: 9},
		{kind: divide, a: 2},
		{kind: replace, a: 1, b: 9},
		{kind: octal},
		{kind: backspace},
	}
	if got := parseButtons(example); !slices.Equal(got, want) {
		t.Errorf("parseButtons(%q) = %v, want %v", example, got, want)
	}

	got := parseButtons("[/3] [1->9] [oct] [*5] [2] [0->9] [3] [bksp] [*9]")
	if want := []button{
		{kind: divide, a: 3},
		{kind: replace, a: 1, b: 9},
		{kind: octal},
		{kind: multiply, a: 5},
		{kind: appendDigit, a: 2},
		{kind: replace, a: 0, b: 9},
		{kind: appendDigit, a: 3},
		{kind: backspace},
		{kind: multiply, a: 9},
	}; !slices.Equal(got, want) {
		t.Errorf("parseButtons(input) = %v, want %v", got, want)
	}
}

func TestPart1(t *testing.T) {
	if got, want := part1(example), 4268; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	if got, want := part2(example), 35332647; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}
