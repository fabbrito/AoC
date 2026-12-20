// Day 5.
package main

import (
	"aoc/aoc"
	"math"
	"strconv"
	"strings"
)

type buttonKind int

const (
	appendDigit buttonKind = iota
	multiply
	divide
	replace
	octal
	backspace
)

const maxScreen = 9999

type button struct {
	kind buttonKind
	a, b int
}

func parseButtons(input string) []button {
	var buttons []button
	for field := range strings.FieldsSeq(input) {
		body := strings.Trim(field, "[]")
		var b button
		switch {
		case body == "oct":
			b = button{kind: octal}
		case body == "bksp":
			b = button{kind: backspace}
		case strings.HasPrefix(body, "*"):
			b = button{kind: multiply, a: mustAtoi(body[1:])}
		case strings.HasPrefix(body, "/"):
			b = button{kind: divide, a: mustAtoi(body[1:])}
		case strings.Contains(body, "->"):
			from, to, _ := strings.Cut(body, "->")
			b = button{kind: replace, a: mustAtoi(from), b: mustAtoi(to)}
		default:
			b = button{kind: appendDigit, a: mustAtoi(body)}
		}
		buttons = append(buttons, b)
	}
	return buttons
}

func mustAtoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

func (b button) apply(value int) int {
	switch b.kind {
	case appendDigit:
		value = value*10 + b.a
	case multiply:
		value *= b.a
	case divide:
		value /= b.a
	case replace:
		value = mustAtoi(strings.ReplaceAll(strconv.Itoa(value), strconv.Itoa(b.a), strconv.Itoa(b.b)))
	case octal:
		value = mustAtoi(strconv.FormatInt(int64(value), 8))
	case backspace:
		value /= 10
	}
	return value
}

func reachable(buttons []button, presses, maxValue int) map[int]bool {
	seen := map[int]bool{0: true}
	frontier := []int{0}
	for presses > 0 && len(frontier) > 0 {
		presses--
		var next []int
		for _, value := range frontier {
			for _, button := range buttons {
				result := button.apply(value)
				if result > maxValue {
					continue
				}
				if !seen[result] {
					seen[result] = true
					next = append(next, result)
				}
			}
		}
		frontier = next
	}
	return seen
}

func sumReachable(input string, presses, maxValue int) int {
	total := 0
	for value := range reachable(parseButtons(input), presses, maxValue) {
		total += value
	}
	return total
}

func part1(input string) int {
	return sumReachable(input, 3, math.MaxInt)
}

func part2(input string) int {
	return sumReachable(input, math.MaxInt, maxScreen)
}

func main() {
	aoc.Run(part1, part2)
}
