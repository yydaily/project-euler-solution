package main

import (
	"fmt"
	"math"
)

const n = 101

type chainsData struct{ left, right [n]float64 }

func root(z, target float64) float64 {
	y := 1.5
	for i := 0; i < 10; i++ {
		y -= ((y+z)*(y*y+z*z) - target) / ((y+z)*(y+z) + 2*y*y)
	}
	return y
}

func chains(r float64) *chainsData {
	data := new(chainsData)
	data.left[0], data.left[1] = r, root(-1, 4*r*r*r)
	data.right[0], data.right[1] = 1, root(-r, 4)
	for _, v := range []*[n]float64{&data.left, &data.right} {
		for k := 2; k < n; k++ {
			v[k] = v[k-1] * root(v[k-2]/v[k-1], 4)
		}
	}
	return data
}

func search(a, b float64, low, high *chainsData) float64 {
	scale := high.left[1] / low.left[1]
	mid, best := (a+b)/2, 0.0
	for i := 1; i < n-1; i++ {
		j := n - 2 - i
		if high.left[i]/scale > high.right[j]+1e-10 || low.left[i]*scale < low.right[j]-1e-10 {
			continue
		}
		data := chains(mid)
		if b-a > 1e-10 {
			return math.Max(search(a, mid, low, data), search(mid, b, data, high))
		}
		var x [n]float64
		for k := 0; k <= i; k++ {
			x[i-k] = -data.left[k] / data.left[i]
		}
		for k := 0; k <= j; k++ {
			x[i+1+k] = data.right[k] / data.right[j]
		}
		area := 2.0
		for k := 1; k < n; k++ {
			u, v := x[k-1], x[k]
			area -= (v - u) * (u*u*u*u + v*v*v*v) / 2
		}
		best = math.Max(best, area)
	}
	return best
}

func solve() float64 {
	return search(0, 1, chains(0), chains(1))
}

func main() {
	fmt.Printf("%.9f\n", solve())
}
