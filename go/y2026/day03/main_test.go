package main

import "testing"

var examples = []struct {
	name string
	grid string
	want int
}{
	{"one-1", `#...#
.....
.....
.....
#...#`, 1},
	{"one-2", `.#..#
.....
.....
.#..#
.....`, 1},
	{"one-3", `.....
.....
.##..
.##..
.....`, 1},
	{"one-4", `#.###
.##.#
##.##
.#.#.
.##.#`, 1},
	{"two-1", `#..#
.##.
.##.
#..#`, 2},
	{"two-2", `#...#
.....
..#.#
.....
#.#.#`, 2},
	{"two-3", `#...#..
.......
..#...#
.......
#...#..
.......
..#...#`, 2},
	{"two-4", `.##..
.##.#
.....
#.##.
..##.`, 2},
	{"five", `#.#.#
.....
#.#.#
.....
#.#.#`, 5},
	{"thirty", `#####
#####
#####
#####
#####`, 30},
}

func TestPart1(t *testing.T) {
	for _, tt := range examples {
		t.Run(tt.name, func(t *testing.T) {
			if got := part1(tt.grid); got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

var examples2 = []struct {
	name string
	grid string
	want int
}{
	{"one-1", `#...#
.....
.....
.....
#...#`, 1},
	{"one-2", `.#...
....#
.....
#....
...#.`, 1},
	{"one-3", `..#..
.....
#...#
.....
..#..`, 1},
	{"one-4", `....#..
.......
#......
.......
......#
.......
..#....`, 1},
	{"six-1", `#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`, 6},
	{"six-2", `..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`, 6},
	{"five", `#.###
.##.#
##.##
.#.#.
.##.#`, 5},
	{"196", `#######
#######
#######
#######
#######
#######
#######`, 196},
}

func TestPart2(t *testing.T) {
	for _, tt := range examples2 {
		t.Run(tt.name, func(t *testing.T) {
			if got := part2(tt.grid); got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}
