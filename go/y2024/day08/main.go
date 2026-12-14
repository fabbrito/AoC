// Day 8: antinodes of antennas sharing a frequency.
package main

import "aoc/aoc"

func antennas(grid aoc.Grid) map[byte][]aoc.Point {
	found := make(map[byte][]aoc.Point)
	for p, frequency := range grid.All() {
		if frequency != '.' {
			found[frequency] = append(found[frequency], p)
		}
	}
	return found
}

// antinode is n spacings past a1, going away from a2.
func antinode(a1, a2 aoc.Point, n int) aoc.Point {
	return aoc.Point{R: (n+1)*a1.R - n*a2.R, C: (n+1)*a1.C - n*a2.C}
}

// count marks the antinodes every ordered pair of like antennas makes.
func count(input string, mark func(grid aoc.Grid, a1, a2 aoc.Point, found map[aoc.Point]bool)) int {
	grid := aoc.ParseGrid(input)
	found := make(map[aoc.Point]bool)
	for _, points := range antennas(grid) {
		for i, a1 := range points {
			for j, a2 := range points {
				if i != j {
					mark(grid, a1, a2, found)
				}
			}
		}
	}
	return len(found)
}

func part1(input string) int {
	return count(input, func(grid aoc.Grid, a1, a2 aoc.Point, found map[aoc.Point]bool) {
		if p := antinode(a1, a2, 1); grid.In(p) {
			found[p] = true
		}
	})
}

func part2(input string) int {
	return count(input, func(grid aoc.Grid, a1, a2 aoc.Point, found map[aoc.Point]bool) {
		for n := 0; grid.In(antinode(a1, a2, n)); n++ {
			found[antinode(a1, a2, n)] = true
		}
	})
}

func main() {
	aoc.Run(part1, part2)
}
