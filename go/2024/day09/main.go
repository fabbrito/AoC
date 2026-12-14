// Day 9: compacting a disk, block by block and then file by file.
package main

import (
	"strings"

	"aoc/aoc"
)

// parse reads the disk map: sizes alternating file, free.
func parse(input string) []int {
	line := strings.TrimSpace(input)
	sizes := make([]int, len(line))
	for i := range len(line) {
		sizes[i] = int(line[i] - '0')
	}
	return sizes
}

func part1(input string) int {
	sizes := parse(input)
	last := len(sizes) - 1
	leftover := sizes[last]

	used := 0
	for i := 0; i < len(sizes); i += 2 {
		used += sizes[i]
	}

	checksum, pos := 0, 0
	for i := 0; pos < used && i < len(sizes); i++ {
		for block := 0; pos < used && block < sizes[i]; block++ {
			id := i / 2
			if i%2 != 0 { // free space: take a block from the last file
				if leftover == 0 {
					last -= 2
					leftover = sizes[last]
				}
				id = last / 2
				leftover--
			}
			checksum += id * pos
			pos++
		}
	}
	return checksum
}

type span struct{ start, size int }

func part2(input string) int {
	sizes := parse(input)
	spans := make([]span, len(sizes))
	start := 0
	for i, size := range sizes {
		spans[i] = span{start, size}
		start += size
	}

	// Files from the right, each into the first free span that holds it.
	for file := len(spans) - 1; file > 0; file -= 2 {
		for free := 1; free < file; free += 2 {
			if spans[free].size >= spans[file].size {
				spans[free].size -= spans[file].size
				spans[file].start = spans[free].start
				spans[free].start += spans[file].size
				break
			}
		}
	}

	checksum := 0
	for i := 0; i < len(spans); i += 2 {
		s := spans[i]
		// id times the sum of the positions, an arithmetic progression.
		checksum += i / 2 * (s.size * (2*s.start + s.size - 1) / 2)
	}
	return checksum
}

func main() {
	aoc.Run(part1, part2)
}
