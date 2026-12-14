"""Day 1: a safe's dial, and how often it points at zero."""

import re
from dataclasses import dataclass

import aoc

EXAMPLE = """\
L68
L30
R48
L5
R60
L55
L1
L99
R14
L82
"""

ROTATION = re.compile(r"^(?P<dir>[RL])(?P<amt>\d+)$")


@dataclass
class Safe:
    position: int = 50
    zeros_at_end: int = 0
    zeros_during: int = 0

    def rotate(self, action: str) -> None:
        match = ROTATION.match(action)
        if not match:
            raise ValueError(f"Invalid action: {action}")
        sign = 1 if match["dir"] == "R" else -1
        amount = int(match["amt"])
        first_crossing = (-self.position * sign) % 100
        if amount > 1:
            if first_crossing == 0:
                self.zeros_during += (amount - 1) // 100
            elif first_crossing <= amount - 1:
                self.zeros_during += (amount - 1 - first_crossing) // 100 + 1
        self.position = (self.position + sign * amount) % 100
        if self.position == 0:
            self.zeros_at_end += 1


def turn(puzzle: str) -> Safe:
    safe = Safe()
    for action in puzzle.splitlines():
        safe.rotate(action)
    return safe


def part1(puzzle: str) -> int:
    return turn(puzzle).zeros_at_end


def part2(puzzle: str) -> int:
    safe = turn(puzzle)
    return safe.zeros_at_end + safe.zeros_during


def test_p1() -> None:
    assert part1(EXAMPLE) == 3


def test_p2() -> None:
    assert part2(EXAMPLE) == 6


if __name__ == "__main__":
    aoc.run(__file__, part1, part2)
