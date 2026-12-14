from .day04 import part1, part2

EXAMPLE = """\
..@@.@@@@.
@@@.@.@.@@
@@@@@.@.@@
@.@@@@..@.
@@.@@@@.@@
.@@@@@@@.@
.@.@.@.@@@
@.@@@.@@@@
.@@@@@@@@.
@.@.@@@.@.
"""


def test_p1() -> None:
    assert part1(EXAMPLE) == 13


def test_p2() -> None:
    assert part2(EXAMPLE) == 43
