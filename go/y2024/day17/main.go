// Day 17: a three-bit computer, and the register that makes it print itself.
package main

import (
	"slices"
	"strconv"
	"strings"

	"aoc/aoc"
)

type computer struct{ a, b, c int }

func (m computer) combo(operand int) int {
	switch operand {
	case 4:
		return m.a
	case 5:
		return m.b
	case 6:
		return m.c
	default:
		return operand
	}
}

// run executes the program from m's registers and returns what it prints.
func (m computer) run(program []int) []int {
	var out []int
	for pc := 0; pc <= len(program)-2; {
		opcode, operand := program[pc], program[pc+1]
		pc += 2
		switch opcode {
		case 0: // adv
			m.a >>= m.combo(operand)
		case 1: // bxl
			m.b ^= operand
		case 2: // bst
			m.b = m.combo(operand) % 8
		case 3: // jnz
			if m.a != 0 {
				pc = operand
			}
		case 4: // bxc
			m.b ^= m.c
		case 5: // out
			out = append(out, m.combo(operand)%8)
		case 6: // bdv
			m.b = m.a >> m.combo(operand)
		case 7: // cdv
			m.c = m.a >> m.combo(operand)
		}
	}
	return out
}

func parse(input string) (m computer, program []int) {
	n := aoc.Ints(input)
	return computer{n[0], n[1], n[2]}, n[3:]
}

func part1(input string) string {
	m, program := parse(input)
	out := m.run(program)
	words := make([]string, len(out))
	for i, value := range out {
		words[i] = strconv.Itoa(value)
	}
	return strings.Join(words, ",")
}

// part2 builds A three bits at a time, matching the program from its end.
func part2(input string) int {
	m, program := parse(input)
	m.a = 0
	for i := range slices.Backward(program) {
		for m.a <<= 3; !slices.Equal(m.run(program), program[i:]); {
			m.a++
		}
	}
	return m.a
}

func main() {
	aoc.Run(part1, part2)
}
