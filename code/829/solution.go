package main

import (
	"container/heap"
	"fmt"
)

// Largest divisor at most sqrt(n).
func split(n int64) int64 {
	div := []int64{1}
	v, best := n, int64(1)
	for p := int64(2); v > 1; p++ {
		if p > v/p {
			p = v
		}
		size, power := len(div), int64(1)
		for v%p == 0 {
			v /= p
			power *= p
			for _, d := range div[:size] {
				x := d * power
				if x <= n/x {
					div = append(div, x)
					if x > best {
						best = x
					}
				}
			}
		}
	}
	return best
}

type entry struct {
	product, x int64
	j          int
}
type queue []entry

func (q queue) Len() int           { return len(q) }
func (q queue) Less(i, j int) bool { return q[i].product < q[j].product }
func (q queue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *queue) Push(v any)        { *q = append(*q, v.(entry)) }
func (q *queue) Pop() any {
	a := *q
	*q = a[:len(a)-1]
	return a[len(a)-1]
}

type stream struct {
	left, right *stream
	values      []int64
	rows, first int
	q           queue
}

func (s *stream) get(i int) int64 {
	for len(s.values) <= i {
		s.values = append(s.values, s.next())
	}
	return s.values[i]
}

func (s *stream) next() int64 {
	if s.left == nil {
		n := int64(2)
		if len(s.values) > 0 {
			n = s.values[len(s.values)-1] + 1
		}
		for ; ; n++ {
			prime := true
			for _, p := range s.values {
				if p*p > n {
					break
				}
				if n%p == 0 {
					prime = false
					break
				}
			}
			if prime {
				return n
			}
		}
	}
	for {
		// Each unopened row has products at least x squared.
		x := s.left.get(s.rows)
		for len(s.q) == 0 || x <= s.q[0].product/x {
			for s.right.get(s.first) < x {
				s.first++
			}
			heap.Push(&s.q, entry{x * s.right.get(s.first), x, s.first})
			s.rows++
			x = s.left.get(s.rows)
		}
		n := s.q[0].product
		best := split(n)
		found := false
		for s.q[0].product == n {
			a := heap.Pop(&s.q).(entry)
			found = found || a.x == best
			heap.Push(&s.q, entry{a.x * s.right.get(a.j+1), a.x, a.j + 1})
		}
		if found {
			return n
		}
	}
}

var leaf stream
var streams = make(map[[2]*stream]*stream)

func shape(n int64) *stream {
	x := split(n)
	if x == 1 {
		return &leaf
	}
	a, b := shape(x), shape(n/x)
	key := [2]*stream{a, b}
	if streams[key] == nil {
		streams[key] = &stream{left: a, right: b}
	}
	return streams[key]
}

func solve() int64 {
	var total int64
	for n := int64(2); n <= 31; n++ {
		v := int64(1)
		for i := n; i > 1; i -= 2 {
			v *= i
		}
		total += shape(v).get(0)
	}
	return total
}

func main() {
	fmt.Println(solve())
}
