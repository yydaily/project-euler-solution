package main

import (
	"fmt"
	"math"
	"sort"
)

type state struct{ score, heads, tails float64 }

var left []state
var prefix, suffix []float64

func visit(p, end int, score, x, y float64) float64 {
	if p < end {
		a, b := float64(p)/100, float64(100-p)/100
		step := math.Log(b / a)
		return visit(p+1, end, score+step, x*b*b, y*a*a) +
			visit(p+1, end, score-step, x*a*a, y*b*b) +
			visit(p+1, end, score, x*2*a*b, y*2*a*b)
	}
	if end == 37 {
		if score < 0 {
			left = append(left, state{score, x, y})
		}
		return 0
	}
	if score < 0 {
		return 0
	}
	i := sort.Search(len(left), func(i int) bool { return left[i].score >= -score })
	v := x*suffix[i] + y*prefix[i]
	if score == 0 {
		return v
	}
	return 2 * v
}

func solve() float64 {
	left = left[:0]
	visit(25, 37, 0, 1, 1)
	sort.Slice(left, func(i, j int) bool { return left[i].score < left[j].score })
	n := len(left)
	prefix, suffix = make([]float64, n+1), make([]float64, n+1)
	for i := 0; i < n; i++ {
		prefix[i+1] = prefix[i] + left[i].tails
	}
	suffix[0] = 1
	for i := 0; i < n; i++ {
		suffix[i+1] = suffix[i] - left[i].heads
	}
	return visit(37, 50, 0, 1, 1) / 2
}

func main() {
	fmt.Printf("%.10f\n", solve())
}
