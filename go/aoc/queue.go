package aoc

import "container/heap"

// Queue hands out values lowest priority first. The zero value is ready.
type Queue[T any] struct{ items entries[T] }

// Push adds value at priority.
func (q *Queue[T]) Push(value T, priority int) {
	heap.Push(&q.items, entry[T]{value, priority})
}

// Pop removes the value with the lowest priority. The queue must not be empty.
func (q *Queue[T]) Pop() (value T, priority int) {
	e := heap.Pop(&q.items).(entry[T])
	return e.value, e.priority
}

// Len is how many values are queued.
func (q *Queue[T]) Len() int { return len(q.items) }

type entry[T any] struct {
	value    T
	priority int
}

// entries is container/heap's side of Queue.
type entries[T any] []entry[T]

func (e entries[T]) Len() int           { return len(e) }
func (e entries[T]) Less(i, j int) bool { return e[i].priority < e[j].priority }
func (e entries[T]) Swap(i, j int)      { e[i], e[j] = e[j], e[i] }
func (e *entries[T]) Push(x any)        { *e = append(*e, x.(entry[T])) }

func (e *entries[T]) Pop() any {
	old := *e
	last := old[len(old)-1]
	*e = old[:len(old)-1]
	return last
}
