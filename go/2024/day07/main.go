// Day 7: which equations some choice of operators satisfies.
package main

import (
	"slices"

	"aoc/aoc"
)

type operator func(a, b int) int

func add(a, b int) int { return a + b }

func mul(a, b int) int { return a * b }

// concat writes b's digits after a's.
func concat(a, b int) int {
	for rest := b; rest > 0; rest /= 10 {
		a *= 10
	}
	return a + b
}

// reachable tries every operator between each pair, left to right.
func reachable(goal int, values []int, operators []operator) bool {
	results := []int{values[0]}
	for _, value := range values[1:] {
		next := make([]int, 0, len(results)*len(operators))
		for _, result := range results {
			for _, apply := range operators {
				next = append(next, apply(result, value))
			}
		}
		results = next
	}
	return slices.Contains(results, goal)
}

func calibrate(input string, operators ...operator) int {
	total := 0
	for _, line := range aoc.Lines(input) {
		numbers := aoc.Ints(line)
		if reachable(numbers[0], numbers[1:], operators) {
			total += numbers[0]
		}
	}
	return total
}

func part1(input string) int { return calibrate(input, add, mul) }

func part2(input string) int { return calibrate(input, add, mul, concat) }

func main() {
	aoc.Run(part1, part2)
}
