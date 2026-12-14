from .day03 import part1, part2

EXAMPLE = """\
987654321111111
811111111111119
234234234234278
818181911112111
"""


def test_p1() -> None:
    assert part1(EXAMPLE) == 357


def test_p2() -> None:
    assert part2(EXAMPLE) == 3121910778619
