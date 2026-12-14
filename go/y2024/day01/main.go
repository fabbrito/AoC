// Day 1: how far apart two lists of location IDs are.
package main

import (
	"slices"

	"aoc/aoc"
)

func parse(input string) (left, right []int) {
	numbers := aoc.Ints(input)
	for i := 0; i+1 < len(numbers); i += 2 {
		left = append(left, numbers[i])
		right = append(right, numbers[i+1])
	}
	slices.Sort(left)
	slices.Sort(right)
	return left, right
}

func part1(input string) int {
	left, right := parse(input)
	total := 0
	for i, n := range left {
		total += max(n-right[i], right[i]-n)
	}
	return total
}

func part2(input string) int {
	left, right := parse(input)
	total := 0
	for _, n := range left {
		first, _ := slices.BinarySearch(right, n)
		after, _ := slices.BinarySearch(right, n+1)
		total += n * (after - first)
	}
	return total
}

func main() {
	aoc.Run(part1, part2)
}
