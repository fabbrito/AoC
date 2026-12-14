// Day 1.
package main

import (
	"aoc/aoc"
	"cmp"
	"maps"
	"slices"
)

func count(ids []int) map[int]int {
	seen := make(map[int]int)
	for _, id := range ids {
		seen[id]++
	}
	return seen
}

func ranked(input string) []int { // IDs, rarest first
	counts := count(aoc.Ints(input))
	return slices.SortedFunc(maps.Keys(counts), func(a, b int) int {
		return cmp.Compare(counts[a], counts[b])
	})
}

func product(ids []int) int {
	total := 1
	for _, id := range ids {
		total *= id
	}
	return total
}

func part1(input string) int {
	ids := ranked(input)
	return product(ids[len(ids)-3:])
}

func part2(input string) int {
	return product(ranked(input)[:3])
}

func main() {
	aoc.Run(part1, part2)
}
