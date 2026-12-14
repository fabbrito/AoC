// Day 12: the price of fencing garden regions.
package main

import "aoc/aoc"

type region map[aoc.Point]bool

// flood collects the region of start and counts the fence around it.
func flood(grid aoc.Grid, start aoc.Point) (cells region, perimeter int) {
	cells = region{start: true}
	queue := []aoc.Point{start}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, dir := range aoc.Dirs4 {
			switch q := p.Add(dir); {
			case !grid.In(q) || grid.At(q) != grid.At(p):
				perimeter++
			case !cells[q]:
				cells[q] = true
				queue = append(queue, q)
			}
		}
	}
	return cells, perimeter
}

// sides counts straight fence runs: one per cell edge that starts a run.
func sides(cells region) int {
	total := 0
	for p := range cells {
		for i, dir := range aoc.Dirs4 {
			if cells[p.Add(dir)] {
				continue
			}
			before := aoc.Dirs4[(i+3)%4]
			if !cells[p.Add(before)] || cells[p.Add(dir).Add(before)] {
				total++
			}
		}
	}
	return total
}

func price(input string, measure func(cells region, perimeter int) int) int {
	grid := aoc.ParseGrid(input)
	done := make(region)
	total := 0
	for p := range grid.All() {
		if done[p] {
			continue
		}
		cells, perimeter := flood(grid, p)
		for q := range cells {
			done[q] = true
		}
		total += len(cells) * measure(cells, perimeter)
	}
	return total
}

func part1(input string) int {
	return price(input, func(_ region, perimeter int) int { return perimeter })
}

func part2(input string) int {
	return price(input, func(cells region, _ int) int { return sides(cells) })
}

func main() {
	aoc.Run(part1, part2)
}
