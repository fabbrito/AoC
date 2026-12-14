// Day 10: hiking trails climbing one height at a time.
package main

import "aoc/aoc"

// ends walks every trail from start and returns where each one finishes, once
// per distinct trail.
func ends(grid aoc.Grid, start aoc.Point) []aoc.Point {
	current := []aoc.Point{start}
	for height := byte('1'); height <= '9'; height++ {
		var next []aoc.Point
		for _, p := range current {
			for _, dir := range aoc.Dirs4 {
				if q := p.Add(dir); grid.In(q) && grid.At(q) == height {
					next = append(next, q)
				}
			}
		}
		current = next
	}
	return current
}

func total(input string, score func([]aoc.Point) int) int {
	grid := aoc.ParseGrid(input)
	sum := 0
	for p, height := range grid.All() {
		if height == '0' {
			sum += score(ends(grid, p))
		}
	}
	return sum
}

func part1(input string) int {
	return total(input, func(found []aoc.Point) int {
		distinct := make(map[aoc.Point]bool, len(found))
		for _, p := range found {
			distinct[p] = true
		}
		return len(distinct)
	})
}

func part2(input string) int {
	return total(input, func(found []aoc.Point) int { return len(found) })
}

func main() {
	aoc.Run(part1, part2)
}
