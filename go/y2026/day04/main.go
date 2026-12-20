// Day 4.
package main

import (
	"aoc/aoc"
	"strings"
)

// fits reports whether length-k instructions can print barcode.
func fits(barcode string, k int) bool {
	seen := make([]byte, k) // seen[r]: known color seen at residue r, 0 = unset
	for i := range len(barcode) {
		if barcode[i] == '?' {
			continue
		}
		r := i % k
		if seen[r] == 0 {
			seen[r] = barcode[i]
		} else if seen[r] != barcode[i] {
			return false
		}
	}
	return true
}

// fewest is the shortest instruction length that fits.
func fewest(barcode string) int {
	for k := 1; k <= len(barcode); k++ {
		if fits(barcode, k) {
			return k
		}
	}
	return len(barcode)
}

// part1 sums fewest over every line.
func part1(input string) int {
	total := 0
	for _, barcode := range aoc.Lines(input) {
		total += fewest(barcode)
	}
	return total
}

func part2(input string) int {
	return fewest(strings.Join(aoc.Lines(input), ""))
}

func main() {
	aoc.Run(part1, part2)
}
