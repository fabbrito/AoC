// Day 2: which reports rise or fall gently.
package main

import (
	"slices"

	"aoc/aoc"
)

func safe(levels []int) bool {
	if len(levels) <= 2 && levels[0] != levels[1] {
		return true
	}
	rising := levels[1] > levels[0]
	for i := 1; i < len(levels); i++ {
		diff := levels[i] - levels[i-1]
		if !rising {
			diff = -diff
		}
		if diff < 1 || diff > 3 {
			return false
		}
	}
	return true
}

// dampened is safe after dropping at most one level.
func dampened(levels []int) bool {
	if safe(levels) {
		return true
	}
	for i := range levels {
		if safe(slices.Concat(levels[:i], levels[i+1:])) {
			return true
		}
	}
	return false
}

func count(input string, ok func([]int) bool) int {
	total := 0
	for _, line := range aoc.Lines(input) {
		if ok(aoc.Ints(line)) {
			total++
		}
	}
	return total
}

func part1(input string) int { return count(input, safe) }

func part2(input string) int { return count(input, dampened) }

func main() {
	aoc.Run(part1, part2)
}
