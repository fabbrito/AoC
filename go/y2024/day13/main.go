// Day 13: the cheapest presses that reach each claw machine's prize.
package main

import (
	"math"
	"slices"

	"aoc/aoc"
)

// tokens solves every machine by Cramer's rule, with the prize pushed out by
// offset and at most limit presses of either button.
func tokens(input string, offset, limit int) int {
	total := 0
	for m := range slices.Chunk(aoc.Ints(input), 6) {
		ax, ay, bx, by := m[0], m[1], m[2], m[3]
		px, py := m[4]+offset, m[5]+offset
		det := ax*by - ay*bx
		if det == 0 {
			panic("linear equation determinant cannot be zero")
		}
		da, db := px*by-py*bx, ax*py-ay*px
		if da%det != 0 || db%det != 0 {
			continue
		}
		if a, b := da/det, db/det; a >= 0 && a <= limit && b >= 0 && b <= limit {
			total += 3*a + b
		}
	}
	return total
}

func part1(input string) int { return tokens(input, 0, 100) }

func part2(input string) int { return tokens(input, 10_000_000_000_000, math.MaxInt) }

func main() {
	aoc.Run(part1, part2)
}
