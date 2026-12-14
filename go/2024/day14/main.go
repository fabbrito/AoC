// Day 14: robots wrapping around a room.
package main

import (
	"slices"

	"aoc/aoc"
)

const rows, cols = 103, 101

type robot struct{ at, velocity aoc.Point }

func parse(input string) []robot {
	var robots []robot
	for n := range slices.Chunk(aoc.Ints(input), 4) {
		// The input spells column first.
		robots = append(robots, robot{aoc.Point{R: n[1], C: n[0]}, aoc.Point{R: n[3], C: n[2]}})
	}
	return robots
}

func (r *robot) move(height, width int) {
	r.at.R = (height + r.at.R + r.velocity.R) % height
	r.at.C = (width + r.at.C + r.velocity.C) % width
}

// safety multiplies the robots in each quadrant after 100 seconds.
func safety(input string, height, width int) int {
	var quadrants [2][2]int
	for _, r := range parse(input) {
		for range 100 {
			r.move(height, width)
		}
		if r.at.R == height/2 || r.at.C == width/2 {
			continue
		}
		quadrants[min(1, r.at.R/(height/2+1))][min(1, r.at.C/(width/2+1))]++
	}
	return quadrants[0][0] * quadrants[0][1] * quadrants[1][0] * quadrants[1][1]
}

func part1(input string) int { return safety(input, rows, cols) }

// part2 is the first second with every robot on its own cell, which is when
// they draw the tree.
func part2(input string) int {
	robots := parse(input)
	taken := make(map[aoc.Point]bool, len(robots))
	second := 0
	for ; len(taken) != len(robots); second++ {
		clear(taken)
		for i := range robots {
			robots[i].move(rows, cols)
			taken[robots[i].at] = true
		}
	}
	return second
}

func main() {
	aoc.Run(part1, part2)
}
