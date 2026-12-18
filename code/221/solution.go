package main

import (
	"container/heap"
	"fmt"
	"math"
)

type node struct{ value, p, d, e int64 }
type queue []node

func (q queue) Len() int           { return len(q) }
func (q queue) Less(i, j int) bool { return q[i].value < q[j].value }
func (q queue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *queue) Push(v any)        { *q = append(*q, v.(node)) }
func (q *queue) Pop() any {
	last := len(*q) - 1
	v := (*q)[last]
	*q = (*q)[:last]
	return v
}

func main() {
	// d <= e, d*e = p*p+1. Both children have a larger product.
	pending := queue{{6, 1, 1, 2}}
	remaining := 150000
	var last int64
	for pending.Len() > 0 {
		v := heap.Pop(&pending).(node)
		if v.value != last {
			remaining--
			if remaining == 0 {
				fmt.Println(v.value)
				return
			}
			last = v.value
		}
		for _, a := range []int64{v.d, v.e} {
			q, other := v.p+a, v.d+v.e+2*v.p
			// No descendant of an overflowing product can fit either.
			if q > math.MaxInt64/(q+a)/(q+other) {
				continue
			}
			heap.Push(&pending, node{q * (q + a) * (q + other), q, a, other})
		}
	}
}
