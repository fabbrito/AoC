"""Day 8: wire the closest junction boxes into circuits."""

from itertools import combinations

import networkx as nx

import aoc

EXAMPLE = """\
162,817,812
57,618,57
906,360,560
592,479,940
352,342,300
466,668,158
542,29,236
431,825,988
739,650,466
52,470,668
216,146,977
819,987,18
117,168,530
805,96,715
346,949,466
970,615,88
941,993,340
862,61,35
984,92,344
425,690,689
"""

type Point = tuple[int, int, int]


def parse(puzzle: str) -> list[Point]:
    triples = (line.split(",") for line in puzzle.splitlines())
    return [(int(x), int(y), int(z)) for x, y, z in triples]


def closest_pairs(points: list[Point]) -> list[tuple[int, int]]:
    """Every pair of point indices, nearest first."""

    def distance(pair: tuple[int, int]) -> int:
        i, j = pair
        return sum((a - b) ** 2 for a, b in zip(points[i], points[j], strict=True))

    return sorted(combinations(range(len(points)), 2), key=distance)


def circuits(size: int) -> nx.Graph:
    graph = nx.Graph()
    graph.add_nodes_from(range(size))
    return graph


def part1(puzzle: str, connections: int = 1000) -> int:
    points = parse(puzzle)
    graph = circuits(len(points))
    graph.add_edges_from(closest_pairs(points)[:connections])
    sizes = sorted((len(c) for c in nx.connected_components(graph)), reverse=True)
    return sizes[0] * sizes[1] * sizes[2]


def part2(puzzle: str) -> int:
    points = parse(puzzle)
    graph = circuits(len(points))
    for i, j in closest_pairs(points):
        graph.add_edge(i, j)
        if nx.number_connected_components(graph) == 1:
            return points[i][0] * points[j][0]
    return 0


def test_p1() -> None:
    # The example makes 10 connections, the real input 1000.
    assert part1(EXAMPLE, connections=10) == 40


def test_p2() -> None:
    assert part2(EXAMPLE) == 25272


if __name__ == "__main__":
    aoc.run(__file__, part1, part2)
