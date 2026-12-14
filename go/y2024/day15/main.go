// Day 15: a robot shoving boxes around a warehouse.
package main

import (
	"slices"
	"strings"

	"aoc/aoc"
)

var moves = map[byte]aoc.Point{'^': aoc.Dirs4[0], '>': aoc.Dirs4[1], 'v': aoc.Dirs4[2], '<': aoc.Dirs4[3]}

func swap(grid aoc.Grid, a, b aoc.Point) {
	grid[a.R][a.C], grid[b.R][b.C] = grid[b.R][b.C], grid[a.R][a.C]
}

// push shifts the row of boxes starting at p, unless a wall stops it.
func push(grid aoc.Grid, p, dir aoc.Point) bool {
	next := p.Add(dir)
	switch grid.At(next) {
	case '.':
	case '#':
		return false
	default:
		if !push(grid, next, dir) {
			return false
		}
	}
	swap(grid, p, next)
	return true
}

// pushWide is push for two-cell boxes: up and down, one box can drag a tree.
func pushWide(grid aoc.Grid, p, dir aoc.Point) bool {
	if dir.R == 0 {
		return push(grid, p, dir)
	}
	var boxes []aoc.Point // left halves, nearest first
	seen := make(map[aoc.Point]bool)
	add := func(q aoc.Point) {
		if grid.At(q) == ']' {
			q.C--
		}
		if grid.At(q) == '[' && !seen[q] {
			seen[q] = true
			boxes = append(boxes, q)
		}
	}
	add(p)
	right := aoc.Point{C: 1}
	for i := 0; i < len(boxes); i++ {
		for _, half := range []aoc.Point{boxes[i], boxes[i].Add(right)} {
			next := half.Add(dir)
			if grid.At(next) == '#' {
				return false
			}
			add(next)
		}
	}
	for _, box := range slices.Backward(boxes) {
		for _, half := range []aoc.Point{box, box.Add(right)} {
			swap(grid, half, half.Add(dir))
		}
	}
	return true
}

var widener = strings.NewReplacer("#", "##", "O", "[]", ".", "..", "@", "@.")

// gps runs every instruction, then sums the coordinates of the boxes.
func gps(room, instructions string, box byte, shove func(aoc.Grid, aoc.Point, aoc.Point) bool) int {
	grid := aoc.ParseGrid(room)
	robot, _ := grid.Find('@')
	grid.Set(robot, '.')
	for _, instruction := range []byte(strings.ReplaceAll(instructions, "\n", "")) {
		dir := moves[instruction]
		next := robot.Add(dir)
		switch grid.At(next) {
		case '#':
		case '.':
			robot = next
		default:
			if shove(grid, next, dir) {
				robot = next
			}
		}
	}
	total := 0
	for p, cell := range grid.All() {
		if cell == box {
			total += p.R*100 + p.C
		}
	}
	return total
}

func part1(input string) int {
	room, instructions, _ := strings.Cut(input, "\n\n")
	return gps(room, instructions, 'O', push)
}

func part2(input string) int {
	room, instructions, _ := strings.Cut(input, "\n\n")
	return gps(widener.Replace(room), instructions, '[', pushWide)
}

func main() {
	aoc.Run(part1, part2)
}
