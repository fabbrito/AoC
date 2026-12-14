// Day 16: the cheapest way through a maze where turning is expensive.
package main

import "aoc/aoc"

type state struct {
	at  aoc.Point
	dir int
}

// search is Dijkstra from S facing east. It returns the best score to E, the
// states that reach it, and for each state the states it is best reached from.
func search(grid aoc.Grid) (best int, goals []state, from map[state][]state) {
	start, _ := grid.Find('S')
	end, _ := grid.Find('E')
	first := state{start, 1}
	costs := map[state]int{first: 0}
	from = make(map[state][]state)
	var queue aoc.Queue[state]
	queue.Push(first, 0)
	best = -1
	for queue.Len() > 0 {
		current, cost := queue.Pop()
		if cost > costs[current] {
			continue
		}
		if current.at == end {
			if best == -1 || cost < best {
				best, goals = cost, []state{current}
			} else if cost == best {
				goals = append(goals, current)
			}
			continue
		}
		for dir, step := range aoc.Dirs4 {
			next := state{current.at.Add(step), dir}
			if !grid.In(next.at) || grid.At(next.at) == '#' {
				continue
			}
			total := cost + 1
			if dir != current.dir {
				total += 1000
			}
			switch old, seen := costs[next]; {
			case !seen || total < old:
				costs[next] = total
				from[next] = []state{current}
				queue.Push(next, total)
			case total == old:
				from[next] = append(from[next], current)
			}
		}
	}
	return best, goals, from
}

func part1(input string) int {
	best, _, _ := search(aoc.ParseGrid(input))
	return best
}

// part2 counts the tiles on any best path, walking back from the goals.
func part2(input string) int {
	_, stack, from := search(aoc.ParseGrid(input))
	seen := make(map[state]bool)
	tiles := make(map[aoc.Point]bool)
	for len(stack) > 0 {
		current := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if seen[current] {
			continue
		}
		seen[current] = true
		tiles[current.at] = true
		stack = append(stack, from[current]...)
	}
	return len(tiles)
}

func main() {
	aoc.Run(part1, part2)
}
