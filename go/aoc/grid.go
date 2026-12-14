package aoc

import "iter"

// Point is a cell, or a step between cells, as row and column.
type Point struct{ R, C int }

// Add is p moved by d.
func (p Point) Add(d Point) Point { return Point{p.R + d.R, p.C + d.C} }

// Dirs4 is up, right, down, left: a right turn is the next one.
var Dirs4 = [4]Point{{-1, 0}, {0, 1}, {1, 0}, {0, -1}}

// Dirs8 is Dirs4 and the diagonals, clockwise from up.
var Dirs8 = [8]Point{{-1, 0}, {-1, 1}, {0, 1}, {1, 1}, {1, 0}, {1, -1}, {0, -1}, {-1, -1}}

// Grid is a rectangle of bytes, row by row.
type Grid [][]byte

// ParseGrid makes a Grid of input's lines.
func ParseGrid(input string) Grid {
	lines := Lines(input)
	grid := make(Grid, len(lines))
	for r, line := range lines {
		grid[r] = []byte(line)
	}
	return grid
}

// In reports whether p is on the grid.
func (g Grid) In(p Point) bool {
	return p.R >= 0 && p.R < len(g) && p.C >= 0 && p.C < len(g[p.R])
}

// At is the byte at p, which must be on the grid.
func (g Grid) At(p Point) byte { return g[p.R][p.C] }

// Set writes b at p, which must be on the grid.
func (g Grid) Set(p Point, b byte) { g[p.R][p.C] = b }

// All ranges over every cell, row by row.
func (g Grid) All() iter.Seq2[Point, byte] {
	return func(yield func(Point, byte) bool) {
		for r, row := range g {
			for c, b := range row {
				if !yield(Point{r, c}, b) {
					return
				}
			}
		}
	}
}

// Find is the first cell holding b.
func (g Grid) Find(b byte) (Point, bool) {
	for p, cell := range g.All() {
		if cell == b {
			return p, true
		}
	}
	return Point{}, false
}
