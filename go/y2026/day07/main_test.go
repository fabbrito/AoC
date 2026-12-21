package main

import (
	"math"
	"testing"
)

const example = `A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B
`

func TestPart1(t *testing.T) {
	if got, want := part1(example), "10185,13797"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// X only appears as a ref, and two rules of B together pin it: B=2,4 from A
// (A=0,0), and B between X and A => X = 2B - A.
func TestPart2(t *testing.T) {
	in := `A is at 0,0
B is 2,4 from A
B is between X and A
`
	if got, want := part2(in), "4,8"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestCoordsExample(t *testing.T) {
	p := coords(example)
	for name, want := range map[string]pos{
		"A":      {10606, 13707},
		"B":      {10623, 13546},
		"SHOVEL": {10185, 13797},
	} {
		if got := p[name]; got != want {
			t.Errorf("%s: got %v, want %v", name, got, want)
		}
	}
}

func TestGauss(t *testing.T) {
	M := [][]float64{{2, 1}, {1, 3}}
	yR, yC := gauss(M, []float64{5, 10}, []float64{3, 5})
	wR := []float64{1, 3}
	wC := []float64{0.8, 1.4}
	for i := range wR {
		if math.Abs(yR[i]-wR[i]) > 1e-9 || math.Abs(yC[i]-wC[i]) > 1e-9 {
			t.Errorf("i=%d: got (%v,%v), want (%v,%v)", i, yR[i], yC[i], wR[i], wC[i])
		}
	}
}
