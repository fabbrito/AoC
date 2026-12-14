// Day 11: stones that change and split with every blink.
package main

import "aoc/aoc"

// split halves num's digits; ok is false when their count is odd.
func split(num int) (left, right int, ok bool) {
	digits, divisor := 0, 1
	for rest := num; rest > 0; rest /= 10 {
		digits++
	}
	for range digits / 2 {
		divisor *= 10
	}
	return num / divisor, num % divisor, digits%2 == 0
}

func blink(stones []int) []int {
	result := make([]int, 0, len(stones)*2)
	for _, stone := range stones {
		if stone == 0 {
			result = append(result, 1)
		} else if left, right, ok := split(stone); ok {
			result = append(result, left, right)
		} else {
			result = append(result, stone*2024)
		}
	}
	return result
}

// count blinks in five rounds, keeping one tally per distinct stone between
// rounds so that equal stones are expanded once.
func count(input string, blinks int) int {
	tally := make(map[int]int)
	for _, stone := range aoc.Ints(input) {
		tally[stone]++
	}
	for range 5 {
		next := make(map[int]int)
		for stone, quantity := range tally {
			stones := []int{stone}
			for range blinks / 5 {
				stones = blink(stones)
			}
			for _, s := range stones {
				next[s] += quantity
			}
		}
		tally = next
	}
	total := 0
	for _, quantity := range tally {
		total += quantity
	}
	return total
}

func part1(input string) int { return count(input, 25) }

func part2(input string) int { return count(input, 75) }

func main() {
	aoc.Run(part1, part2)
}
