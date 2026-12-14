// Day 18: finding a way out while bytes fall on the memory grid.
package main

import (
	"fmt"
	"slices"

	"aoc/aoc"
)

// The real memory is 71 wide, read after 1024 bytes.
const size, fallen = 71, 1024

func parse(input string) []aoc.Point {
	var bytes []aoc.Point
	for n := range slices.Chunk(aoc.Ints(input), 2) {
		bytes = append(bytes, aoc.Point{R: n[1], C: n[0]})
	}
	return bytes
}

// steps is the shortest path corner to corner, -1 when the bytes block it.
func steps(bytes []aoc.Point, size int) int {
	blocked := make(map[aoc.Point]bool, len(bytes))
	for _, p := range bytes {
		blocked[p] = true
	}
	start, end := aoc.Point{}, aoc.Point{R: size - 1, C: size - 1}
	seen := map[aoc.Point]bool{start: true}
	var queue aoc.Queue[aoc.Point]
	queue.Push(start, 0)
	for queue.Len() > 0 {
		p, cost := queue.Pop()
		if p == end {
			return cost
		}
		for _, dir := range aoc.Dirs4 {
			q := p.Add(dir)
			if q.R < 0 || q.C < 0 || q.R >= size || q.C >= size || blocked[q] || seen[q] {
				continue
			}
			seen[q] = true
			queue.Push(q, cost+1)
		}
	}
	return -1
}

// blocker is the first byte that cuts the exit off, searching back from the
// last one.
func blocker(input string, size, after int) string {
	bytes := parse(input)
	n := len(bytes) - 1
	for n >= after && steps(bytes[:n], size) == -1 {
		n--
	}
	return fmt.Sprintf("%d,%d", bytes[n].C, bytes[n].R)
}

func part1(input string) int { return steps(parse(input)[:fallen], size) }

func part2(input string) string { return blocker(input, size, fallen) }

func main() {
	aoc.Run(part1, part2)
}
