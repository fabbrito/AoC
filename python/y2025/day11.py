"""Day 11: count the paths through a network of devices."""

from functools import cache

import aoc


def count_paths(puzzle_input: str, start: str, required: frozenset[str] = frozenset()) -> int:
    """Paths from `start` to `out` that visit every device in `required`."""
    lines = (line.split(": ") for line in puzzle_input.splitlines())
    outputs = {tag: targets.split(" ") for tag, targets in lines}

    @cache
    def walk(current: str, missing: frozenset[str]) -> int:
        if current == "out":
            return int(not missing)
        return sum(walk(neighbor, missing - {current}) for neighbor in outputs.get(current, []))

    return walk(start, required)


def part1(puzzle_input: str) -> int:
    return count_paths(puzzle_input, "you")


def part2(puzzle_input: str) -> int:
    return count_paths(puzzle_input, "svr", frozenset({"dac", "fft"}))


if __name__ == "__main__":
    aoc.run(__file__, part1, part2)
