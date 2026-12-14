// Day 6: where the guard walks, and where one obstacle traps them.
package main

import "aoc/aoc"

type guard struct {
	at  aoc.Point
	dir int
}

// step turns right until the way is clear, then walks one cell. It reports
// false once the guard stands on the edge.
func step(grid aoc.Grid, g guard) (guard, bool) {
	if g.at.R <= 0 || g.at.R >= len(grid)-1 || g.at.C <= 0 || g.at.C >= len(grid[0])-1 {
		return g, false
	}
	for grid.At(g.at.Add(aoc.Dirs4[g.dir])) == '#' {
		g.dir = (g.dir + 1) % len(aoc.Dirs4)
	}
	g.at = g.at.Add(aoc.Dirs4[g.dir])
	return g, true
}

func parse(input string) (aoc.Grid, guard) {
	grid := aoc.ParseGrid(input)
	start, _ := grid.Find('^')
	return grid, guard{at: start}
}

func visited(grid aoc.Grid, g guard) map[aoc.Point]bool {
	seen := map[aoc.Point]bool{g.at: true}
	for next, ok := step(grid, g); ok; next, ok = step(grid, next) {
		seen[next.at] = true
	}
	return seen
}

func loops(grid aoc.Grid, g guard) bool {
	seen := map[guard]bool{g: true}
	for next, ok := step(grid, g); ok; next, ok = step(grid, next) {
		if seen[next] {
			return true
		}
		seen[next] = true
	}
	return false
}

func part1(input string) int {
	return len(visited(parse(input)))
}

func part2(input string) int {
	grid, start := parse(input)
	total := 0
	for p := range visited(grid, start) {
		if p == start.at {
			continue
		}
		grid.Set(p, '#')
		if loops(grid, start) {
			total++
		}
		grid.Set(p, '.')
	}
	return total
}

func main() {
	aoc.Run(part1, part2)
}
