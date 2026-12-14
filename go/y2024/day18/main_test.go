package main

import "testing"

const example = `5,4
4,2
4,5
3,0
2,1
6,3
2,4
1,5
0,6
3,3
2,6
5,1
1,2
5,5
2,5
6,5
1,4
0,4
6,4
1,1
6,1
1,0
0,5
1,6
2,0
`

func TestPart1(t *testing.T) {
	if got, want := steps(parse(example)[:12], 7), 22; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	if got, want := blocker(example, 7, 12), "6,1"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
