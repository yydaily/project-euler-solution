package main

import (
	"container/heap"
	"fmt"
	"math/big"
)

const base int64 = 1000000000000
const scale int64 = 1000000000000000000

func point(hi, lo, k int64) int64 {
	q, r := k*lo/base, k*lo%base
	return (k*hi+q)%base*1000000 + r/1000000
}

type stream struct {
	hi, lo, a, b, k, position, change int64
}

func (s *stream) advance(gap int64) bool {
	if s.k == s.b {
		return false
	}
	previous := s.position
	if s.k > s.b {
		s.k -= s.b
		s.position = point(s.hi, s.lo, s.k) - gap
		s.change = -s.b * s.hi
	} else {
		s.position = point(s.hi, s.lo, s.k)
		s.k += s.a
		s.change = s.a * s.hi
	}
	if s.position <= previous+2 || s.position >= scale-gap-2 {
		panic("order")
	}
	return true
}

type events []*stream

func (h events) Len() int           { return len(h) }
func (h events) Less(i, j int) bool { return h[i].position < h[j].position }
func (h events) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *events) Push(x any)        { *h = append(*h, x.(*stream)) }
func (h *events) Pop() any {
	i := len(*h) - 1
	s := (*h)[i]
	*h = (*h)[:i]
	return s
}

func solve(n, gap int64) float64 {
	var queue events
	var total int64
	for p := int64(2); p <= n; p++ {
		d := int64(2)
		for d*d <= p && p%d != 0 {
			d++
		}
		if d*d <= p {
			continue
		}
		u := new(big.Int).Exp(big.NewInt(10), big.NewInt(48), nil)
		u.Quo(u, big.NewInt(p)).Sqrt(u)
		hi := new(big.Int).Quo(u, big.NewInt(base)).Int64()
		lo := new(big.Int).Mod(u, big.NewInt(base)).Int64()
		var a, b int64
		for j := int64(1); a == 0 || b == 0; j++ {
			x := point(hi, lo, j)
			if x <= 2 || scale-x <= 2 || (x >= gap-2 && x <= gap+2) || (x >= scale-gap-2 && x <= scale-gap+2) {
				panic("precision")
			}
			if a == 0 && x < gap {
				a = j
			}
			if b == 0 && x > scale-gap {
				b = j
			}
		}
		if a+b >= 1000000 {
			panic("range")
		}
		total += a * hi
		s := &stream{hi: hi, lo: lo, a: a, b: b, k: a}
		if s.advance(gap) {
			heap.Push(&queue, s)
		}
	}
	best, last := total, int64(0)
	for len(queue) > 0 {
		e := queue[0]
		if e.position-last <= 2 {
			panic("precision")
		}
		last = e.position
		total += e.change
		best = max(best, total)
		if e.advance(gap) {
			heap.Fix(&queue, 0)
		} else {
			heap.Pop(&queue)
		}
	}
	return float64(best) / float64(base)
}
func main() { fmt.Printf("%.4f\n", solve(100, scale/50000)) }
