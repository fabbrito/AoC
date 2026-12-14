// Day 1.
package main

import (
	"aoc/aoc"
	"math"
)

func count(ids []int) map[int]int {
	seen := make(map[int]int)
	for _, id := range ids {
		seen[id]++
	}
	return seen
}

type part struct {
	id    int
	count int
}

func topProduct(counts map[int]int) int {
	var top [3]part
	for id, count := range counts {
		low := 0
		for i := range top {
			if top[i].count < top[low].count {
				low = i
			}
		}
		if count > top[low].count {
			top[low] = part{id, count}
		}
	}
	total := 1
	for i := range top {
		total *= top[i].id
	}
	return total
}

func bottomProduct(counts map[int]int) int {
	var bottom [3]part
	for i := range bottom {
		bottom[i].count = math.MaxInt
	}
	for id, count := range counts {
		top := 0
		for i := range bottom {
			if bottom[i].count > bottom[top].count {
				top = i
			}
		}
		if count < bottom[top].count {
			bottom[top] = part{id, count}
		}
	}
	total := 1
	for i := range bottom {
		total *= bottom[i].id
	}
	return total
}

func part1(input string) int {
	return topProduct(count(aoc.Ints(input)))
}

func part2(input string) int {
	return bottomProduct(count(aoc.Ints(input)))
}

func main() {
	aoc.Run(part1, part2)
}
