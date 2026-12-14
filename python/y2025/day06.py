"""Day 6: a worksheet of problems laid out in columns."""

from collections.abc import Callable
from functools import reduce
from operator import add, floordiv, mul, sub

import aoc

OPERATORS: dict[str, Callable[[int, int], int]] = {"+": add, "-": sub, "*": mul, "/": floordiv}


def part1(puzzle_input: str) -> int:
    *rows, operators = [line.split() for line in puzzle_input.splitlines()]
    return sum(
        reduce(OPERATORS[operator], (int(value) for value in column))
        for *column, operator in zip(*rows, operators, strict=True)
    )


def part2(puzzle_input: str) -> int:
    rows = puzzle_input.splitlines()
    total = 0
    values: list[int] = []
    # Right to left, each column is one number, digits read downwards.
    for j in range(len(rows[0]) - 1, -1, -1):
        blank = True
        values.append(0)
        for row in rows:
            char = row[j]
            if char.isdigit():
                values[-1] = values[-1] * 10 + int(char)
                blank = False
            elif char in OPERATORS:
                total += reduce(OPERATORS[char], values)
                values = []
                blank = False
        if blank:
            values = []
    return total


if __name__ == "__main__":
    aoc.run(__file__, part1, part2)
