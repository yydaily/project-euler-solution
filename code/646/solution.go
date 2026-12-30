package main

import (
	"container/heap"
	"fmt"
	"math/big"
	"slices"
)

const mod = 1000000007

type divisor struct {
	value  *big.Int
	weight int64
}

type group struct {
	values  []divisor
	factors []int64
}

func (g group) size() int { return len(g.values) * len(g.factors) }

func (g *group) extend(p, e int) {
	if p >= 37 {
		size := len(g.factors)
		for i := 0; i < size*e; i++ {
			g.factors = append(g.factors, -int64(p)*g.factors[i])
		}
		return
	}
	size := len(g.values)
	g.values = slices.Grow(g.values, size*e)
	factor := big.NewInt(int64(p))
	for i := 0; i < size*e; i++ {
		x := g.values[i]
		g.values = append(g.values, divisor{new(big.Int).Mul(x.value, factor), -int64(p) * x.weight % mod})
	}
}

// One cursor per fixed factor, ordered by the current divisor.
type cursor struct {
	index          int
	factor, value  big.Int
	signed, weight int64
}

type stream struct {
	rows   []*cursor
	values []divisor
	step   int
}

func (s *stream) Len() int           { return len(s.rows) }
func (s *stream) Less(i, j int) bool { return s.step*s.rows[i].value.Cmp(&s.rows[j].value) < 0 }
func (s *stream) Swap(i, j int)      { s.rows[i], s.rows[j] = s.rows[j], s.rows[i] }
func (s *stream) Push(x any)         { s.rows = append(s.rows, x.(*cursor)) }
func (s *stream) Pop() any {
	i := len(s.rows) - 1
	row := s.rows[i]
	s.rows = s.rows[:i]
	return row
}
func (s *stream) update(row *cursor) {
	x := s.values[row.index]
	row.value.Mul(x.value, &row.factor)
	row.weight = x.weight * row.signed % mod
}

func newStream(g group, reverse bool) *stream {
	s := &stream{values: g.values, step: 1}
	start := 0
	if reverse {
		s.step = -1
		start = len(g.values) - 1
	}
	for _, f := range g.factors {
		row := &cursor{signed: f, index: start}
		row.factor.Abs(big.NewInt(f))
		s.update(row)
		heap.Push(s, row)
	}
	return s
}

func (s *stream) advance() int64 {
	row := s.rows[0]
	weight := row.weight
	row.index += s.step
	if row.index < 0 || row.index >= len(s.values) {
		heap.Pop(s)
	} else {
		s.update(row)
		heap.Fix(s, 0)
	}
	return weight
}

func solve() int64 {
	a := group{[]divisor{{big.NewInt(1), 1}}, []int64{1}}
	b := group{[]divisor{{big.NewInt(1), 1}}, []int64{1}}
	for p := 2; p <= 70; p++ {
		prime := true
		for d := 2; d*d <= p; d++ {
			if p%d == 0 {
				prime = false
			}
		}
		if !prime {
			continue
		}
		e := 0
		for q := 70 / p; q > 0; q /= p {
			e += q
		}
		if a.size() > b.size() {
			a, b = b, a
		}
		a.extend(p, e)
	}
	less := func(x, y divisor) int { return x.value.Cmp(y.value) }
	slices.SortFunc(a.values, less)
	slices.SortFunc(b.values, less)
	high := new(big.Int).Exp(big.NewInt(10), big.NewInt(60), nil)
	low := new(big.Int).Exp(big.NewInt(10), big.NewInt(20), nil)
	left, upper, lower := newStream(a, true), newStream(b, false), newStream(b, false)
	var result, subtotal int64
	var product big.Int
	for left.Len() > 0 {
		x := &left.rows[0].value
		for upper.Len() > 0 && product.Mul(x, &upper.rows[0].value).Cmp(high) <= 0 {
			subtotal = (subtotal + upper.advance()) % mod
		}
		for lower.Len() > 0 && product.Mul(x, &lower.rows[0].value).Cmp(low) < 0 {
			subtotal = (subtotal - lower.advance()) % mod
		}
		result = (result + left.advance()*subtotal) % mod
	}
	return (result%mod + mod) % mod
}
func main() { fmt.Println(solve()) }
