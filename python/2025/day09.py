"""Day 9: the largest rectangle with red tiles at two corners."""

from itertools import combinations_with_replacement

import aoc

EXAMPLE = """\
7,1
11,1
11,7
9,7
9,5
2,5
2,3
7,3
"""

type Coords = tuple[int, int]


def area(p0: Coords, p1: Coords) -> int:
    return (abs(p1[0] - p0[0]) + 1) * (abs(p1[1] - p0[1]) + 1)


def parse(puzzle: str) -> list[Coords]:
    """Tiles as (row, column); the input spells column first."""
    pairs = (line.split(",") for line in puzzle.splitlines())
    return [(int(r), int(c)) for c, r in pairs]


def part1(puzzle: str) -> int:
    return max(area(p0, p1) for p0, p1 in combinations_with_replacement(parse(puzzle), 2))


def part2(puzzle: str) -> int:
    vertices = parse(puzzle)
    # Vertices come in polygon order: each edge joins one to the previous.
    edges = [sorted([vertex, vertices[i - 1]]) for i, vertex in enumerate(vertices)]
    # Long edges first: they rule rectangles out soonest.
    edges.sort(reverse=True, key=lambda edge: area(edge[0], edge[1]))

    candidates = sorted(
        (
            (area(p0, p1), min(p0, p1), max(p0, p1))
            for p0, p1 in combinations_with_replacement(vertices, 2)
        ),
        reverse=True,
    )
    for size, (r0, c0), (r1, c1) in candidates:
        left, right = sorted((c0, c1))
        crossed = any(
            r3 > r0 and r2 < r1 and c3 > left and c2 < right for (r2, c2), (r3, c3) in edges
        )
        if not crossed:
            return size
    raise ValueError("No valid rectangle found")


def test_p1() -> None:
    assert part1(EXAMPLE) == 50


def test_p2() -> None:
    assert part2(EXAMPLE) == 24


if __name__ == "__main__":
    aoc.run(__file__, part1, part2)
