"""Day 8: wire the closest junction boxes into circuits."""

from itertools import combinations

import networkx as nx

import aoc

type Point = tuple[int, int, int]


def parse(puzzle_input: str) -> list[Point]:
    triples = (line.split(",") for line in puzzle_input.splitlines())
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


def part1(puzzle_input: str, connections: int = 1000) -> int:
    points = parse(puzzle_input)
    graph = circuits(len(points))
    graph.add_edges_from(closest_pairs(points)[:connections])
    sizes = sorted((len(c) for c in nx.connected_components(graph)), reverse=True)
    return sizes[0] * sizes[1] * sizes[2]


def part2(puzzle_input: str) -> int:
    points = parse(puzzle_input)
    graph = circuits(len(points))
    for i, j in closest_pairs(points):
        graph.add_edge(i, j)
        if nx.number_connected_components(graph) == 1:
            return points[i][0] * points[j][0]
    return 0


if __name__ == "__main__":
    aoc.run(__file__, part1, part2)
