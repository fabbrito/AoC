"""Day 2: IDs made of a repeated block of digits."""

import math

import aoc


def ranges(puzzle_input: str) -> list[tuple[int, int]]:
    pairs = (token.split("-") for token in puzzle_input.strip().split(","))
    return [(int(start), int(end)) for start, end in pairs]


def part1(puzzle_input: str) -> int:
    total = 0
    for start, end in ranges(puzzle_input):
        # A block of h digits twice over is block * (10^h + 1).
        for h in range(1, len(str(end)) // 2 + 1):
            factor = int(10**h) + 1
            low = max(int(10 ** (h - 1)), math.ceil(start / factor))
            high = min(int(10**h) - 1, end // factor)
            total += sum(block * factor for block in range(low, high + 1))
    return total


def part2(puzzle_input: str) -> int:
    total = 0
    for start, end in ranges(puzzle_input):
        digits = len(str(end))
        found: set[int] = set()
        for length in range(1, digits + 1):
            for repeats in range(2, digits // length + 1):
                for block in range(10 ** (length - 1), 10**length):
                    number = int(str(block) * repeats)
                    if start <= number <= end:
                        found.add(number)
        total += sum(found)
    return total


if __name__ == "__main__":
    aoc.run(__file__, part1, part2)
