"""Day 2: IDs made of a repeated block of digits."""

import math

import aoc

EXAMPLE = (
    "11-22,95-115,998-1012,1188511880-1188511890,222220-222224,"
    "1698522-1698528,446443-446449,38593856-38593862,565653-565659,"
    "824824821-824824827,2121212118-2121212124"
)


def ranges(puzzle: str) -> list[tuple[int, int]]:
    pairs = (token.split("-") for token in puzzle.strip().split(","))
    return [(int(start), int(end)) for start, end in pairs]


def part1(puzzle: str) -> int:
    total = 0
    for start, end in ranges(puzzle):
        # A block of h digits twice over is block * (10^h + 1).
        for h in range(1, len(str(end)) // 2 + 1):
            factor = int(10**h) + 1
            low = max(int(10 ** (h - 1)), math.ceil(start / factor))
            high = min(int(10**h) - 1, end // factor)
            total += sum(block * factor for block in range(low, high + 1))
    return total


def part2(puzzle: str) -> int:
    total = 0
    for start, end in ranges(puzzle):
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


def test_p1() -> None:
    assert part1(EXAMPLE) == 1227775554


def test_p2() -> None:
    assert part2(EXAMPLE) == 4174379265


if __name__ == "__main__":
    aoc.run(__file__, part1, part2)
