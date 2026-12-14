"""Day 7: a beam falling through splitters."""

import aoc

type Cell = tuple[int, int]


def parse(puzzle_input: str) -> tuple[list[str], Cell]:
    grid = puzzle_input.splitlines()
    for r, row in enumerate(grid):
        if "S" in row:
            return grid, (r, row.index("S"))
    raise ValueError("Start position 'S' not found in grid.")


def part1(puzzle_input: str) -> int:
    grid, start = parse(puzzle_input)
    height, width = len(grid), len(grid[0])
    visited: set[Cell] = set()

    def splits(r: int, c: int) -> int:
        if not 0 <= c < width or (r, c) in visited:
            return 0
        visited.add((r, c))
        below = r + 1
        if below >= height:
            return 0
        if grid[below][c] == "^":
            return 1 + splits(below, c - 1) + splits(below, c + 1)
        return splits(below, c)

    return splits(*start)


def part2(puzzle_input: str) -> int:
    grid, (start_r, start_c) = parse(puzzle_input)
    width = len(grid[0])
    # Paths from each cell to the bottom, filled upwards.
    paths = [[0] * width for _ in grid]
    for r in range(len(grid) - 1, -1, -1):
        for c in range(width):
            below = r + 1
            if below == len(grid):
                paths[r][c] = 1
            elif grid[below][c] == "^":
                paths[r][c] = paths[below][c - 1] + paths[below][c + 1]
            else:
                paths[r][c] = paths[below][c]
    return paths[start_r][start_c]


if __name__ == "__main__":
    aoc.run(__file__, part1, part2)
