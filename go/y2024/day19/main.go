// Day 19: which towel designs the patterns can spell, and in how many ways.
package main

import (
	"strings"

	"aoc/aoc"
)

// ways counts the splits of design into patterns, by dynamic programming over
// its prefixes.
func ways(patterns []string, design string) int {
	dp := make([]int, len(design)+1)
	dp[0] = 1
	for i := 1; i <= len(design); i++ {
		for _, pattern := range patterns {
			if strings.HasSuffix(design[:i], pattern) {
				dp[i] += dp[i-len(pattern)]
			}
		}
	}
	return dp[len(design)]
}

// counts maps each distinct design to its number of ways.
func counts(input string) map[string]int {
	top, designs, _ := strings.Cut(input, "\n\n")
	patterns := strings.Split(strings.TrimSpace(top), ", ")
	result := make(map[string]int)
	for _, design := range aoc.Lines(designs) {
		result[design] = ways(patterns, design)
	}
	return result
}

func part1(input string) int {
	total := 0
	for _, n := range counts(input) {
		if n > 0 {
			total++
		}
	}
	return total
}

func part2(input string) int {
	total := 0
	for _, n := range counts(input) {
		total += n
	}
	return total
}

func main() {
	aoc.Run(part1, part2)
}
