"""Day 4: paper rolls with fewer than four neighbours can be taken away."""

import aoc

EXAMPLE = """\
..@@.@@@@.
@@@.@.@.@@
@@@@@.@.@@
@.@@@@..@.
@@.@@@@.@@
.@@@@@@@.@
.@.@.@.@@@
@.@@@.@@@@
.@@@@@@@@.
@.@.@@@.@.
"""

DIRECTIONS = [(-1, -1), (-1, 0), (-1, 1), (0, -1), (0, 1), (1, -1), (1, 0), (1, 1)]

type Cell = tuple[int, int]


def rolls(puzzle: str) -> set[Cell]:
    return {
        (r, c)
        for r, line in enumerate(puzzle.splitlines())
        for c, char in enumerate(line)
        if char == "@"
    }


def accessible(grid: set[Cell]) -> set[Cell]:
    return {(r, c) for r, c in grid if sum((r + dr, c + dc) in grid for dr, dc in DIRECTIONS) < 4}


def part1(puzzle: str) -> int:
    return len(accessible(rolls(puzzle)))


def part2(puzzle: str) -> int:
    grid = rolls(puzzle)
    removed = 0
    while reachable := accessible(grid):
        grid -= reachable
        removed += len(reachable)
    return removed


def test_p1() -> None:
    assert part1(EXAMPLE) == 13


def test_p2() -> None:
    assert part2(EXAMPLE) == 43


if __name__ == "__main__":
    aoc.run(__file__, part1, part2)
