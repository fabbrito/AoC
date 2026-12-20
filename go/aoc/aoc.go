// Package aoc is the harness every Go day shares: input, parsing, grids, queue.
package aoc

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
)

// Run reads the calling day's input, inputs/y<year>/dayNN.txt at the repo root,
// and prints both parts. Year and day are the caller's directory names.
func Run[A, B any](part1 func(string) A, part2 func(string) B) {
	_, file, _, ok := runtime.Caller(1)
	if !ok {
		fail("cannot locate the calling day")
	}
	day := filepath.Dir(file)
	year := filepath.Dir(day)
	root := filepath.Dir(filepath.Dir(year))
	data, err := os.ReadFile(filepath.Join(root, "inputs", filepath.Base(year), filepath.Base(day)+".txt"))
	if err != nil {
		fail(err)
	}
	input := string(data)
	fmt.Println("part1:", part1(input))
	fmt.Println("part2:", part2(input))
}

func fail(reason any) {
	fmt.Fprintln(os.Stderr, reason)
	os.Exit(1)
}

// Lines splits input into lines, dropping the final newline.
func Lines(input string) []string {
	input = strings.ReplaceAll(input, "\r\n", "\n")
	return strings.Split(strings.TrimRight(input, "\n"), "\n")
}

var integer = regexp.MustCompile(`-?\d+`)

// MustAtoi is strconv.Atoi for parsing, where a failure means the parse is
// wrong. Panics on a number too big for an int or on anything not a number.
func MustAtoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

// Ints is every integer in s, in order, whatever separates them. A dash right
// before a digit is a minus sign. Panics on a number too big for an int: the
// parse is wrong, and half an answer is worse than none.
func Ints(s string) []int {
	words := integer.FindAllString(s, -1)
	numbers := make([]int, len(words))
	for i, word := range words {
		numbers[i] = MustAtoi(word)
	}
	return numbers
}
