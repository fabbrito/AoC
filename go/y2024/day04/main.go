// Day 4: XMAS in a word search.
package main

import "aoc/aoc"

// spells reports whether word runs from the cell after start in direction dir.
func spells(grid aoc.Grid, start, dir aoc.Point, word string) bool {
	p := start
	for i := range len(word) {
		p = p.Add(dir)
		if !grid.In(p) || grid.At(p) != word[i] {
			return false
		}
	}
	return true
}

func part1(input string) int {
	grid := aoc.ParseGrid(input)
	total := 0
	for p, letter := range grid.All() {
		if letter != 'X' {
			continue
		}
		for _, dir := range aoc.Dirs8 {
			if spells(grid, p, dir, "MAS") {
				total++
			}
		}
	}
	return total
}

// crosses is the four turns of two MAS sharing their A, as 3x3 rows.
var crosses = [4]string{"M.M.A.S.S", "M.S.A.M.S", "S.M.A.S.M", "S.S.A.M.M"}

func matches(grid aoc.Grid, corner aoc.Point, pattern string) bool {
	for i := range len(pattern) {
		if pattern[i] != '.' && pattern[i] != grid.At(corner.Add(aoc.Point{R: i / 3, C: i % 3})) {
			return false
		}
	}
	return true
}

func part2(input string) int {
	grid := aoc.ParseGrid(input)
	total := 0
	for r := range len(grid) - 2 {
		for c := range len(grid[0]) - 2 {
			for _, pattern := range crosses {
				if matches(grid, aoc.Point{R: r, C: c}, pattern) {
					total++
				}
			}
		}
	}
	return total
}

func main() {
	aoc.Run(part1, part2)
}
