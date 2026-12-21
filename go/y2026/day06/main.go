// Day 06.
package main

import (
	"aoc/aoc"
	"fmt"
	"slices"
	"strings"
)

// parse turns the manual into adjacency: each light -> its neighbours (both directions).
func parse(input string) map[int][]int {
	graph := make(map[int][]int)
	for _, line := range aoc.Lines(input) {
		left, right, _ := strings.Cut(line, "-")
		start := aoc.MustAtoi(left)
		graph[start] = append(graph[start], aoc.Ints(right)...)
		for _, i := range aoc.Ints(right) {
			graph[i] = append(graph[i], aoc.MustAtoi(left))
		}
	}
	return graph
}

func atEdge(list []int, seen map[int]bool) bool {
	return len(list) < 4 || slices.ContainsFunc(list, func(v int) bool { return seen[v] })
}

// peel strips the graph layer by layer, outermost first, and returns the layers.
func peel(graph map[int][]int) [][]int {
	stripped := map[int]bool{}
	var ring []int
	for id, neighbours := range graph {
		if atEdge(neighbours, stripped) {
			ring = append(ring, id)
		}
	}
	var layers [][]int
	for len(ring) > 0 {
		layers = append(layers, ring)
		for _, id := range ring {
			stripped[id] = true
		}
		var next []int
		for _, id := range ring {
			for _, n := range graph[id] {
				if !stripped[n] && atEdge(graph[n], stripped) {
					stripped[n] = true
					next = append(next, n)
				}
			}
		}
		ring = next
	}
	return layers
}

func part1(input string) int {
	layers := peel(parse(input))
	return layers[len(layers)-1][0]
}

type light struct {
	id   int
	x, y int
}

// distances is the BFS shortest-path distance from start to every light.
func distances(graph map[int][]int, start int) map[int]int {
	dist := map[int]int{start: 0}
	queue := []int{start}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		for _, n := range graph[id] {
			if _, ok := dist[n]; ok {
				continue
			}
			dist[n] = dist[id] + 1
			queue = append(queue, n)
		}
	}
	return dist
}

// relCoords embeds the grid in unit coordinates, up to rotation, reflection and translation.
func relCoords(graph map[int][]int) []light {
	var corners []int
	for id, neighbours := range graph {
		if len(neighbours) == 2 {
			corners = append(corners, id)
		}
	}
	origin := corners[0]
	fromOrigin := distances(graph, origin)
	others := corners[1:]
	slices.SortFunc(others, func(a, b int) int { return fromOrigin[a] - fromOrigin[b] })
	// The two nearest corners are adjacent; the farthest is opposite.
	xCorner, yCorner := others[0], others[1]
	width, height := fromOrigin[xCorner], fromOrigin[yCorner]
	fromX := distances(graph, xCorner)
	fromY := distances(graph, yCorner)
	lights := make([]light, 0, len(graph))
	for id := range graph {
		lights = append(lights, light{
			id: id,
			x:  (fromOrigin[id] - fromX[id] + width) / 2,
			y:  (fromOrigin[id] - fromY[id] + height) / 2,
		})
	}
	return lights
}

// rotate applies the k-th of the grid's 8 symmetries to p.
func rotate(p light, k int) light {
	switch k {
	case 0:
		return light{p.id, p.x, p.y}
	case 1:
		return light{p.id, p.x, -p.y}
	case 2:
		return light{p.id, -p.x, p.y}
	case 3:
		return light{p.id, -p.x, -p.y}
	case 4:
		return light{p.id, p.y, p.x}
	case 5:
		return light{p.id, p.y, -p.x}
	case 6:
		return light{p.id, -p.y, p.x}
	default:
		return light{p.id, -p.y, -p.x}
	}
}

func findLight(lights []light, id int) light {
	for _, l := range lights {
		if l.id == id {
			return l
		}
	}
	panic(fmt.Sprintf("light %d not found", id))
}

// locate maps the relative grid onto the anchors and returns the target light.
func locate(lights []light, anchors [3]light, target int) light {
	r := [3]light{
		findLight(lights, anchors[0].id),
		findLight(lights, anchors[1].id),
		findLight(lights, anchors[2].id),
	}
	t := findLight(lights, target)
	for k := range 8 {
		moved := rotate(r[0], k)
		shiftX, shiftY := anchors[0].x-moved.x, anchors[0].y-moved.y
		ok := true
		for i := 1; i < 3; i++ {
			m := rotate(r[i], k)
			if m.x+shiftX != anchors[i].x || m.y+shiftY != anchors[i].y {
				ok = false
				break
			}
		}
		if ok {
			m := rotate(t, k)
			return light{target, m.x + shiftX, m.y + shiftY}
		}
	}
	panic("no orientation matches the anchors")
}

func part2(input string) string {
	p := locate(relCoords(parse(input)),
		[3]light{{1, 47, 30}, {2, 29, 59}, {3, 56, 35}},
		2026,
	)
	return fmt.Sprintf("%d,%d", p.x, p.y)
}

func main() {
	aoc.Run(part1, part2)
}
