"""Day 3: the largest number a battery bank can spell, in order."""

from bisect import bisect_right

import aoc

EXAMPLE = """\
987654321111111
811111111111119
234234234234278
818181911112111
"""


def max_voltage(bank: list[int], n_digits: int) -> int:
    """The largest n-digit number from digits of `bank` taken left to right; -1 if none."""
    positions: list[list[int]] = [[] for _ in range(10)]
    for index, battery in enumerate(bank):
        positions[battery].append(index)

    def best(remaining: int, after: int) -> list[int]:
        if remaining == 0:
            return []
        for digit in range(9, -1, -1):
            found = bisect_right(positions[digit], after)
            if found < len(positions[digit]):
                rest = best(remaining - 1, positions[digit][found])
                if len(rest) == remaining - 1:
                    return [digit, *rest]
        return []

    digits = best(n_digits, -1)
    return int("".join(map(str, digits))) if len(digits) == n_digits else -1


def total_voltage(puzzle: str, n_digits: int) -> int:
    return sum(max_voltage([int(d) for d in line], n_digits) for line in puzzle.splitlines())


def part1(puzzle: str) -> int:
    return total_voltage(puzzle, 2)


def part2(puzzle: str) -> int:
    return total_voltage(puzzle, 12)


def test_p1() -> None:
    assert part1(EXAMPLE) == 357


def test_p2() -> None:
    assert part2(EXAMPLE) == 3121910778619


if __name__ == "__main__":
    aoc.run(__file__, part1, part2)
