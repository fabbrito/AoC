// Day 3.
package main

import (
	"aoc/aoc"
)

type point struct {
	r, c int
}

func trees(grid []string) []point {
	var pts []point
	for r, row := range grid {
		for c, ch := range row {
			if ch == '#' {
				pts = append(pts, point{r, c})
			}
		}
	}
	return pts
}

func countSquares(grid []string) int {
	ts := trees(grid)
	total := 0
	for i, a := range ts {
		for _, b := range ts[i+1:] {
			if b.r != a.r {
				break
			}
			d := b.c - a.c
			if a.r+d < len(grid) &&
				grid[a.r+d][a.c] == '#' &&
				grid[a.r+d][b.c] == '#' {
				total++
			}
		}
	}
	return total
}

func countRotated(grid []string) int {
	ts := trees(grid)
	total := 0
	for i, a := range ts {
		for _, b := range ts[i+1:] {
			if b.c <= a.c {
				continue
			}
			dr, dc := b.r-a.r, b.c-a.c
			c := point{a.r + dc, a.c - dr}
			d := point{b.r + dc, b.c - dr}
			if c.r < len(grid) && c.c >= 0 &&
				d.r < len(grid) && d.c >= 0 &&
				grid[c.r][c.c] == '#' &&
				grid[d.r][d.c] == '#' {
				total++
			}
		}
	}
	return total
}

func part1(input string) int {
	grid := aoc.Lines(input)
	return countSquares(grid)
}

func part2(input string) int {
	grid := aoc.Lines(input)
	return countRotated(grid)
}

func main() {
	aoc.Run(part1, part2)
}
