// Day 2.
package main

import (
	"aoc/aoc"
	"strings"
)

const colors = "roygbv"
const ncolors = len(colors)

// jump is the distance from colour index cur to the next waypoint of colour index next.
func jump(cur, next int) int {
	return (next-cur+ncolors-1)%ncolors + 1
}

// bags counts the program's instructions per colour index.
func bags(program string) [ncolors]int {
	var n [ncolors]int
	for _, c := range program {
		n[strings.IndexRune(colors, c)]++
	}
	return n
}

func part1(input string) int {
	cur, total := 0, 0 // robot starts on red
	for _, c := range strings.TrimSpace(input) {
		next := strings.IndexRune(colors, c)
		total += jump(cur, next)
		cur = next
	}
	return total
}

func part2(input string) int {
	bag := bags(strings.TrimSpace(input))
	cur, total := 0, 0 // robot starts on red
	for k := range ncolors {
		next := (ncolors - k) % ncolors
		for range bag[next] {
			total += jump(cur, next)
			cur = next
		}
	}
	return total
}

func main() {
	aoc.Run(part1, part2)
}
