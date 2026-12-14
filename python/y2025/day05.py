"""Day 5: which ingredient IDs fall in a fresh range."""

import aoc

type Range = tuple[int, int]


def merge(ranges: list[Range]) -> list[Range]:
    """Overlapping or adjacent ranges joined, sorted."""
    merged: list[Range] = []
    for start, end in sorted(ranges):
        if merged and start <= merged[-1][1] + 1:
            merged[-1] = (merged[-1][0], max(merged[-1][1], end))
        else:
            merged.append((start, end))
    return merged


def parse(puzzle_input: str) -> tuple[list[Range], list[int]]:
    top, _, bottom = puzzle_input.partition("\n\n")
    pairs = (line.split("-") for line in top.splitlines())
    fresh = merge([(int(start), int(end)) for start, end in pairs])
    return fresh, [int(line) for line in bottom.splitlines()]


def part1(puzzle_input: str) -> int:
    fresh, inventory = parse(puzzle_input)
    return sum(any(start <= item <= end for start, end in fresh) for item in inventory)


def part2(puzzle_input: str) -> int:
    fresh, _ = parse(puzzle_input)
    return sum(end - start + 1 for start, end in fresh)


if __name__ == "__main__":
    aoc.run(__file__, part1, part2)
