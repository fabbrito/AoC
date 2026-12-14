"""The harness every Python day shares."""

from collections.abc import Callable
from pathlib import Path

type Part = Callable[[str], int | str]


def input_path(day_file: str) -> Path:
    """`inputs/<year>/dayNN.txt` at the repo root, for `python/y<year>/dayNN.py`."""
    path = Path(day_file).resolve()
    return path.parents[2] / "inputs" / path.parent.name.removeprefix("y") / f"{path.stem}.txt"


def run(day_file: str, part1: Part, part2: Part) -> None:
    """Read the day's input and print both parts."""
    puzzle = input_path(day_file).read_text()
    print(f"part1: {part1(puzzle)}")
    print(f"part2: {part2(puzzle)}")
