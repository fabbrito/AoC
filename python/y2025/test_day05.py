from .day05 import part1, part2

EXAMPLE = """\
3-5
10-14
16-20
12-18

1
5
8
11
17
32
"""


def test_p1() -> None:
    assert part1(EXAMPLE) == 3


def test_p2() -> None:
    assert part2(EXAMPLE) == 14
