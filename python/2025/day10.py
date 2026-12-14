"""Day 10: fewest button presses to set a machine's lights, then its counters."""

import re
from dataclasses import dataclass

import pulp

import aoc

EXAMPLE = """\
[.##.] (3) (1,3) (2) (2,3) (0,2) (0,1) {3,5,4,7}
[...#.] (0,2,3,4) (2,3) (0,4) (0,1,2) (1,2,3,4) {7,5,12,7,2}
[.###.#] (0,1,2,3,4) (0,3,4) (0,1,2,4,5) (1,2) {10,11,11,5,10,5}
"""


@dataclass
class Machine:
    lights: int  # Bitmask of the target lights.
    buttons: list[list[int]]  # The lights or counters each button touches.
    voltages: list[int]  # Counter targets.

    @staticmethod
    def parse(line: str) -> Machine:
        lights = re.search(r"\[([.#]+)\]", line)
        buttons = re.findall(r"\(([0-9,]+)\)", line)
        voltages = re.search(r"\{([0-9,]+)\}", line)
        if not (lights and buttons and voltages):
            raise ValueError(f"Could not parse machine: {line}")
        return Machine(
            sum(1 << i for i, char in enumerate(lights[1]) if char == "#"),
            [[int(i) for i in button.split(",")] for button in buttons],
            [int(v) for v in voltages[1].split(",")],
        )

    def light_presses(self) -> int:
        """Fewest buttons whose XOR is the target: a second press undoes the first."""
        masks = [sum(1 << i for i in button) for button in self.buttons]
        best: int | None = None
        for subset in range(1 << len(masks)):
            state = 0
            for i, mask in enumerate(masks):
                if subset & (1 << i):
                    state ^= mask
            if state == self.lights and (best is None or subset.bit_count() < best):
                best = subset.bit_count()
        if best is None:
            raise RuntimeError("No solution found")
        return best

    def voltage_presses(self) -> int:
        """Fewest presses raising every counter to its target, as an integer program."""
        problem = pulp.LpProblem("voltage", pulp.LpMinimize)
        presses = [
            problem.add_variable(f"x_{j}", lowBound=0, cat="Integer")
            for j in range(len(self.buttons))
        ]
        problem += pulp.lpSum(presses)
        for i, target in enumerate(self.voltages):
            touching = (p for p, button in zip(presses, self.buttons, strict=True) if i in button)
            problem += pulp.lpSum(touching) == target, f"counter_{i}"
        status = problem.solve(pulp.COIN_CMD(msg=False)).status
        if status != pulp.LpSolveStatus.Optimal:
            raise RuntimeError(f"No optimal solution: {status.name}")
        return sum(round(p.value() or 0) for p in presses)


def part1(puzzle: str) -> int:
    return sum(Machine.parse(line).light_presses() for line in puzzle.splitlines())


def part2(puzzle: str) -> int:
    return sum(Machine.parse(line).voltage_presses() for line in puzzle.splitlines())


def test_p1() -> None:
    assert part1(EXAMPLE) == 7


def test_p2() -> None:
    assert part2(EXAMPLE) == 33


if __name__ == "__main__":
    aoc.run(__file__, part1, part2)
