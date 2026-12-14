from .day01 import part1, part2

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


def test_p1() -> None:
    assert part1(EXAMPLE) == 3


def test_p2() -> None:
    assert part2(EXAMPLE) == 6
