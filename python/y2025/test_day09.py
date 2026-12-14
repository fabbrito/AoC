from .day09 import part1, part2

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


def test_p1() -> None:
    assert part1(EXAMPLE) == 50


def test_p2() -> None:
    assert part2(EXAMPLE) == 24
