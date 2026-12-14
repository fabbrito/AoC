"""Day 4: paper rolls with fewer than four neighbours can be taken away."""

import aoc

DIRECTIONS = [(-1, -1), (-1, 0), (-1, 1), (0, -1), (0, 1), (1, -1), (1, 0), (1, 1)]

type Cell = tuple[int, int]


def rolls(puzzle_input: str) -> set[Cell]:
    return {
        (r, c)
        for r, line in enumerate(puzzle_input.splitlines())
        for c, char in enumerate(line)
        if char == "@"
    }


def accessible(grid: set[Cell]) -> set[Cell]:
    return {(r, c) for r, c in grid if sum((r + dr, c + dc) in grid for dr, dc in DIRECTIONS) < 4}


def part1(puzzle_input: str) -> int:
    return len(accessible(rolls(puzzle_input)))


def part2(puzzle_input: str) -> int:
    grid = rolls(puzzle_input)
    removed = 0
    while reachable := accessible(grid):
        grid -= reachable
        removed += len(reachable)
    return removed


if __name__ == "__main__":
    aoc.run(__file__, part1, part2)
