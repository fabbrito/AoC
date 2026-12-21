// Day 7.
package main

import (
	"fmt"
	"math"
	"strings"

	"aoc/aoc"
)

type pos struct{ r, c int }

// row is one linear equation over the name indices: sum(coef[k]*x[idx[k]])
// equals (br, bc) for the row and column coordinates respectively.
type row struct {
	idx    []int
	coef   []float64
	br, bc float64
}

// parse turns every instruction into a linear equation. A name can appear in
// several rules; all of them hold at once.
func parse(input string) (rows []row, name []string) {
	id := map[string]int{}
	gid := func(n string) int {
		if i, ok := id[n]; ok {
			return i
		}
		i := len(name)
		id[n] = i
		name = append(name, n)
		return i
	}
	for _, line := range aoc.Lines(input) {
		subj, ins, _ := strings.Cut(line, " is ")
		si := gid(subj)
		switch {
		case strings.HasPrefix(ins, "at "):
			// x = given coords.
			body, _ := strings.CutPrefix(ins, "at ")
			rS, cS, _ := strings.Cut(body, ",")
			rows = append(rows, row{[]int{si}, []float64{1}, float64(aoc.MustAtoi(rS)), float64(aoc.MustAtoi(cS))})
		case strings.HasPrefix(ins, "between "):
			// 2*x = a + b.
			body, _ := strings.CutPrefix(ins, "between ")
			a, b, _ := strings.Cut(body, " and ")
			rows = append(rows, row{[]int{si, gid(a), gid(b)}, []float64{2, -1, -1}, 0, 0})
		default:
			// x - ref = delta.
			delta, ref, _ := strings.Cut(ins, " from ")
			rS, cS, _ := strings.Cut(delta, ",")
			rows = append(rows, row{[]int{si, gid(ref)}, []float64{1, -1}, float64(aoc.MustAtoi(rS)), float64(aoc.MustAtoi(cS))})
		}
	}
	return rows, name
}

// coords solves the instruction set as a linear system: every rule of a name
// holds at once, which pins names that a forward/backward peel stalls on
// (cycles). Underdetermined names take the min-norm value; the ones we look up
// (SHOVEL, X) are unique.
func coords(input string) map[string]pos {
	rows, name := parse(input)
	m, n := len(rows), len(name)

	// Dense A (m x n): one row per rule.
	A := make([][]float64, m)
	for i, r := range rows {
		A[i] = make([]float64, n)
		for k, j := range r.idx {
			A[i][j] += r.coef[k]
		}
	}

	// M = A A^T is m x m and full rank; solve M y = b for the two coords.
	// x = A^T y is then the min-norm solution, so no pivot trouble from the
	// underdetermined A.
	M := make([][]float64, m)
	for i := range M {
		M[i] = make([]float64, m)
	}
	for i := range M {
		for j := i; j < m; j++ {
			s := 0.0
			for k := range n {
				s += A[i][k] * A[j][k]
			}
			M[i][j], M[j][i] = s, s
		}
	}
	bR := make([]float64, m)
	bC := make([]float64, m)
	for i, r := range rows {
		bR[i], bC[i] = r.br, r.bc
	}

	// One elimination solves both coordinates at once.
	yR, yC := gauss(M, bR, bC)

	// x = A^T y, rounded (the data is integral).
	out := make(map[string]pos, n)
	for i, nm := range name {
		var r, c float64
		for k := range m {
			r += yR[k] * A[k][i]
			c += yC[k] * A[k][i]
		}
		out[nm] = pos{int(math.Round(r)), int(math.Round(c))}
	}
	return out
}

// gauss solves M y = b for two right-hand sides by elimination with partial
// pivoting.
func gauss(mat [][]float64, bR, bC []float64) (yR, yC []float64) {
	m := len(bR)
	a := make([][]float64, m)
	for i := range mat {
		a[i] = make([]float64, m+2)
		copy(a[i], mat[i])
		a[i][m] = bR[i]
		a[i][m+1] = bC[i]
	}
	for col := range m {
		piv := col
		for r := col + 1; r < m; r++ {
			if math.Abs(a[r][col]) > math.Abs(a[piv][col]) {
				piv = r
			}
		}
		a[col], a[piv] = a[piv], a[col]
		d := a[col][col]
		for j := col; j <= m+1; j++ {
			a[col][j] /= d
		}
		for r := range m {
			if r == col {
				continue
			}
			f := a[r][col]
			if f == 0 {
				continue
			}
			for j := col; j <= m+1; j++ {
				a[r][j] -= f * a[col][j]
			}
		}
	}
	yR = make([]float64, m)
	yC = make([]float64, m)
	for i := range m {
		yR[i], yC[i] = a[i][m], a[i][m+1]
	}
	return yR, yC
}

func fmtPos(p pos) string {
	return fmt.Sprintf("%d,%d", p.r, p.c)
}

func part1(input string) string {
	return fmtPos(coords(input)["SHOVEL"])
}

func part2(input string) string {
	return fmtPos(coords(input)["X"])
}

func main() {
	aoc.Run(part1, part2)
}
