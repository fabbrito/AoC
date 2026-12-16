package main

import "testing"

func TestPart1(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  int
	}{
		{"obbvb\n", 16},
		{"roygbv\n", 11},
		{"vbgyor\n", 30},
		{"vvvvvv\n", 35},
	} {
		if got := part1(tc.input); got != tc.want {
			t.Errorf("part1(%q) = %d, want %d", tc.input, got, tc.want)
		}
	}
}

func TestPart2(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  int
	}{
		{"rybryb\n", 32},
		{"vrvbvg\n", 33},
		{"groovyyoyo\n", 55},
		{"roygbvroygbvroygbv\n", 103},
	} {
		if got := part2(tc.input); got != tc.want {
			t.Errorf("part2(%q) = %d, want %d", tc.input, got, tc.want)
		}
	}
}

func TestBags(t *testing.T) {
	for _, tc := range []struct {
		program string
		want    [6]int // roygbv order
	}{
		{"rybryb", [6]int{2, 0, 2, 0, 2, 0}},
		{"vrvbvg", [6]int{1, 0, 0, 1, 1, 3}},
		{"groovyyoyo", [6]int{1, 4, 3, 1, 0, 1}},
	} {
		if got := bags(tc.program); got != tc.want {
			t.Errorf("bags(%q) = %v, want %v", tc.program, got, tc.want)
		}
	}
}
