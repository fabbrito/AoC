"""Day 6: a worksheet of problems laid out in columns."""

from collections.abc import Callable
from functools import reduce
from operator import add, floordiv, mul, sub

import aoc

# Column alignment is the puzzle: each row is spelled with its trailing spaces.
EXAMPLE = "\n".join(
    [
        "123 328  51 64 ",
        " 45 64  387 23 ",
        "  6 98  215 314",
        "*   +   *   +  ",
    ]
)

OPERATORS: dict[str, Callable[[int, int], int]] = {"+": add, "-": sub, "*": mul, "/": floordiv}


def part1(puzzle: str) -> int:
    *rows, operators = [line.split() for line in puzzle.splitlines()]
    return sum(
        reduce(OPERATORS[operator], (int(value) for value in column))
        for *column, operator in zip(*rows, operators, strict=True)
    )


def part2(puzzle: str) -> int:
    rows = puzzle.splitlines()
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


def test_p1() -> None:
    assert part1(EXAMPLE) == 4277556


def test_p2() -> None:
    assert part2(EXAMPLE) == 3263827


if __name__ == "__main__":
    aoc.run(__file__, part1, part2)
