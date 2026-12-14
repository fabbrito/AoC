// Day 3: the mul instructions left in corrupted memory.
package main

import (
	"regexp"

	"aoc/aoc"
)

var (
	mul    = regexp.MustCompile(`mul\((\d{1,3}),(\d{1,3})\)`)
	toggle = regexp.MustCompile(`do\(\)|don't\(\)`)
)

func sum(memory string) int {
	total := 0
	for _, match := range mul.FindAllString(memory, -1) {
		n := aoc.Ints(match)
		total += n[0] * n[1]
	}
	return total
}

func part1(input string) int { return sum(input) }

func part2(input string) int {
	// segments[i] follows commands[i-1]; the first follows an implicit do().
	segments := toggle.Split(input, -1)
	commands := append([]string{"do()"}, toggle.FindAllString(input, -1)...)
	total := 0
	for i, segment := range segments {
		if commands[i] == "do()" {
			total += sum(segment)
		}
	}
	return total
}

func main() {
	aoc.Run(part1, part2)
}
