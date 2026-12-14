from .day06 import part1, part2

# Column alignment is the puzzle: each row is spelled with its trailing spaces.
EXAMPLE = "\n".join(
    [
        "123 328  51 64 ",
        " 45 64  387 23 ",
        "  6 98  215 314",
        "*   +   *   +  ",
    ]
)


def test_p1() -> None:
    assert part1(EXAMPLE) == 4277556


def test_p2() -> None:
    assert part2(EXAMPLE) == 3263827
