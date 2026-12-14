"""Day 12: which regions can hold all their presents. Notes in day12.md."""

from dataclasses import dataclass

import aoc

EXAMPLE = """\
0:
###
##.
##.

1:
###
##.
.##

2:
.##
###
##.

3:
##.
###
##.

4:
###
#..
###

5:
###
.#.
###

4x4: 0 0 0 0 2 0
12x5: 1 0 1 0 2 2
12x5: 1 0 1 0 3 2
"""

type Cell = tuple[int, int]
type Shape = frozenset[Cell]


@dataclass
class Region:
    width: int
    height: int
    counts: list[int]  # Presents wanted, by shape id.


def normalize(cells: set[Cell]) -> Shape:
    """The shape moved so its bounding box starts at (0, 0)."""
    top = min((r for r, _ in cells), default=0)
    left = min((c for _, c in cells), default=0)
    return frozenset((r - top, c - left) for r, c in cells)


def parse(puzzle: str) -> tuple[list[Shape], list[Region]]:
    *blocks, queries = puzzle.strip().split("\n\n")
    shapes = [
        normalize(
            {
                (r, c)
                for r, line in enumerate(block.splitlines()[1:])
                for c, char in enumerate(line)
                if char == "#"
            }
        )
        for block in blocks
    ]
    regions: list[Region] = []
    for query in queries.splitlines():
        size, _, counts = query.partition(": ")
        width, _, height = size.partition("x")
        regions.append(Region(int(width), int(height), [int(n) for n in counts.split()]))
    return shapes, regions


def fits_by_area(region: Region, shapes: list[Shape]) -> bool | None:
    """True or False when area alone settles it, None when only packing can."""
    cells = sum(n * len(shape) for n, shape in zip(region.counts, shapes, strict=True))
    if cells > region.width * region.height:
        return False
    # Every present fits in a 3x3 block of its own.
    if sum(region.counts) <= (region.width // 3) * (region.height // 3):
        return True
    return None


def orientations(shape: Shape) -> list[Shape]:
    """The distinct rotations and flips."""
    found: set[Shape] = set()
    for side in (set(shape), {(r, -c) for r, c in shape}):
        current = side
        for _ in range(4):
            found.add(normalize(current))
            current = {(c, -r) for r, c in current}
    return list(found)


def packs(region: Region, shapes: list[Shape]) -> bool:
    """Backtracking, trying only anchors next to what is already placed."""
    width, height = region.width, region.height
    variants = [orientations(shape) for shape in shapes]
    presents = [shape_id for shape_id, n in enumerate(region.counts) for _ in range(n)]
    filled: set[Cell] = set()
    seen: set[tuple[frozenset[Cell], int]] = set()

    def is_free(cell: Cell) -> bool:
        return 0 <= cell[0] < height and 0 <= cell[1] < width and cell not in filled

    def anchors() -> set[Cell]:
        if not filled:
            return {(0, 0)}
        steps = [(-1, 0), (1, 0), (0, -1), (0, 1)]
        return {
            (r + dr, c + dc) for r, c in filled for dr, dc in steps if is_free((r + dr, c + dc))
        }

    def place(index: int) -> bool:
        if index == len(presents):
            return True
        state = (frozenset(filled), index)
        if state in seen:
            return False
        if len(presents) - index <= width * height - len(filled):
            candidates = anchors()
            for variant in variants[presents[index]]:
                for row, col in candidates:
                    cells = {(row + r, col + c) for r, c in variant}
                    if all(map(is_free, cells)):
                        filled.update(cells)
                        if place(index + 1):
                            return True
                        filled.difference_update(cells)
        seen.add(state)
        return False

    return place(0)


def part1(puzzle: str) -> int:
    shapes, regions = parse(puzzle)
    total = 0
    for region in regions:
        fits = fits_by_area(region, shapes)
        total += packs(region, shapes) if fits is None else fits
    return total


def part2(puzzle: str) -> str:
    return "the last day has no part 2"


def test_p1() -> None:
    assert part1(EXAMPLE) == 2


if __name__ == "__main__":
    aoc.run(__file__, part1, part2)
