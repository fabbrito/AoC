"""Day 5: which ingredient IDs fall in a fresh range."""

import aoc

EXAMPLE = """\
3-5
10-14
16-20
12-18

1
5
8
11
17
32
"""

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


def parse(puzzle: str) -> tuple[list[Range], list[int]]:
    top, _, bottom = puzzle.partition("\n\n")
    pairs = (line.split("-") for line in top.splitlines())
    fresh = merge([(int(start), int(end)) for start, end in pairs])
    return fresh, [int(line) for line in bottom.splitlines()]


def part1(puzzle: str) -> int:
    fresh, inventory = parse(puzzle)
    return sum(any(start <= item <= end for start, end in fresh) for item in inventory)


def part2(puzzle: str) -> int:
    fresh, _ = parse(puzzle)
    return sum(end - start + 1 for start, end in fresh)


def test_p1() -> None:
    assert part1(EXAMPLE) == 3


def test_p2() -> None:
    assert part2(EXAMPLE) == 14


if __name__ == "__main__":
    aoc.run(__file__, part1, part2)
