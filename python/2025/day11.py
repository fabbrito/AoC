"""Day 11: count the paths through a network of devices."""

from functools import cache

import aoc

EXAMPLE = """\
aaa: you hhh
you: bbb ccc
bbb: ddd eee
ccc: ddd eee fff
ddd: ggg
eee: out
fff: out
ggg: out
hhh: ccc fff iii
iii: out
"""

# Part 2 has a network of its own.
EXAMPLE2 = """\
svr: aaa bbb
aaa: fft
fft: ccc
bbb: tty
tty: ccc
ccc: ddd eee
ddd: hub
hub: fff
eee: dac
dac: fff
fff: ggg hhh
ggg: out
hhh: out
"""


def count_paths(puzzle: str, start: str, required: frozenset[str] = frozenset()) -> int:
    """Paths from `start` to `out` that visit every device in `required`."""
    lines = (line.split(": ") for line in puzzle.splitlines())
    outputs = {tag: targets.split(" ") for tag, targets in lines}

    @cache
    def walk(current: str, missing: frozenset[str]) -> int:
        if current == "out":
            return int(not missing)
        return sum(walk(neighbor, missing - {current}) for neighbor in outputs.get(current, []))

    return walk(start, required)


def part1(puzzle: str) -> int:
    return count_paths(puzzle, "you")


def part2(puzzle: str) -> int:
    return count_paths(puzzle, "svr", frozenset({"dac", "fft"}))


def test_p1() -> None:
    assert part1(EXAMPLE) == 5


def test_p2() -> None:
    assert part2(EXAMPLE2) == 2


if __name__ == "__main__":
    aoc.run(__file__, part1, part2)
