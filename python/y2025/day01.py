"""Day 1: a safe's dial, and how often it points at zero."""

import re
from dataclasses import dataclass

import aoc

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


def turn(puzzle_input: str) -> Safe:
    safe = Safe()
    for action in puzzle_input.splitlines():
        safe.rotate(action)
    return safe


def part1(puzzle_input: str) -> int:
    return turn(puzzle_input).zeros_at_end


def part2(puzzle_input: str) -> int:
    safe = turn(puzzle_input)
    return safe.zeros_at_end + safe.zeros_during


if __name__ == "__main__":
    aoc.run(__file__, part1, part2)
