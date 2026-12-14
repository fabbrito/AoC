// Day 5: page updates that respect the ordering rules.
package main

import (
	"strings"

	"aoc/aoc"
)

func parse(input string) (rules, updates [][]int) {
	top, bottom, _ := strings.Cut(input, "\n\n")
	for _, line := range aoc.Lines(top) {
		rules = append(rules, aoc.Ints(line))
	}
	for _, line := range aoc.Lines(bottom) {
		updates = append(updates, aoc.Ints(line))
	}
	return rules, updates
}

func positions(update []int) map[int]int {
	at := make(map[int]int, len(update))
	for i, page := range update {
		at[page] = i
	}
	return at
}

func ordered(rules [][]int, update []int) bool {
	at := positions(update)
	for _, rule := range rules {
		before, okBefore := at[rule[0]]
		after, okAfter := at[rule[1]]
		if okBefore && okAfter && before >= after {
			return false
		}
	}
	return true
}

// swapped is one pass over the rules, exchanging every pair found out of order.
func swapped(rules [][]int, update []int) []int {
	at := positions(update)
	for _, rule := range rules {
		before, okBefore := at[rule[0]]
		after, okAfter := at[rule[1]]
		if okBefore && okAfter && before >= after {
			at[rule[0]], at[rule[1]] = after, before
		}
	}
	result := make([]int, len(update))
	for page, i := range at {
		result[i] = page
	}
	return result
}

func part1(input string) int {
	rules, updates := parse(input)
	total := 0
	for _, update := range updates {
		if ordered(rules, update) {
			total += update[len(update)/2]
		}
	}
	return total
}

func part2(input string) int {
	rules, updates := parse(input)
	total := 0
	for _, update := range updates {
		if ordered(rules, update) {
			continue
		}
		for pass := 0; pass < 10 && !ordered(rules, update); pass++ {
			update = swapped(rules, update)
		}
		total += update[len(update)/2]
	}
	return total
}

func main() {
	aoc.Run(part1, part2)
}
