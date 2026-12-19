package main

import (
	"fmt"
	"math"
)

func travel(dx, y, z int) float64 {
	if y == z {
		return float64(dx) / float64(y)
	}
	h := float64(z - y)
	return math.Hypot(float64(dx), h) * math.Log1p(h/float64(y)) / h
}

func upperBound(d int) float64 {
	// Use rounded points only to obtain a feasible path.
	y := make([]int, d+1)
	dist := make([]float64, d+1)
	y[0] = 1
	for x := 1; x <= d; x++ {
		y[x] = int(math.Round(math.Sqrt(float64(1 + x*(d-x)))))
		best := math.Inf(1)
		if x == 1 || x == d {
			z := max(y[x-1], y[x])
			for t := 1; t <= z; t++ {
				best = min(best, dist[x-1]+math.Log(float64(t))+travel(1, t, z))
			}
		} else {
			for i := max(0, x-64); i < x; i++ {
				best = min(best, dist[i]+travel(x-i, y[i], y[x]))
			}
		}
		dist[x] = best
	}
	return dist[d] + 1e-9
}

type step struct {
	dx, dy int
	factor float64
}

func steps(capY, d int) []step {
	var result []step
	for k := 2; k <= d && k*k <= 8*capY; k++ {
		for h := 1; h < capY; h++ {
			// Find the lattice point just above this primitive segment.
			a := 1
			for a < k && (a*h+1)%k != 0 {
				a++
			}
			if a == k {
				continue
			}
			b := (a*h + 1) / k
			q, m := k*k+h*h, k*a+h*b
			if float64(k)*float64(m)*float64(q-m) <= float64(q)*float64(capY+h)*float64(capY+h)/float64(capY) {
				factor := math.Sqrt(float64(q)) / float64(h)
				result = append(result, step{k, h, factor}, step{k, -h, -factor})
			}
		}
	}
	return result
}

func solve(d int) float64 {
	half, c := float64(d)/2, math.Cosh(upperBound(d)/2)
	c *= c
	e := c - 1 - half*half
	low, high := make([]int, d+1), make([]int, d+1)
	capY := 0
	for x := 0; x <= d; x++ {
		u := (float64(x) - half) * (float64(x) - half)
		mid, r := c+e-u, 2*math.Sqrt(c*e*(1-u/(c-1)))
		low[x] = max(1, int(math.Sqrt(max(0.0, mid-r))))
		high[x] = int(math.Ceil(math.Sqrt(mid + r)))
		capY = max(capY, high[x])
	}
	moves := steps(capY, d)
	logY := make([]float64, capY+1)
	for y := 1; y <= capY; y++ {
		logY[y] = math.Log(float64(y))
	}
	dist := make([][]float64, d+1)
	for x := 0; x <= d; x++ {
		cur := make([]float64, high[x]-low[x]+1)
		dist[x] = cur
		// All unit-width steps, including horizontal ones.
		for y := low[x]; y <= high[x]; y++ {
			best := logY[y]
			if x > 0 {
				best = math.Inf(1)
				for z := low[x-1]; z <= high[x-1]; z++ {
					best = min(best, dist[x-1][z-low[x-1]]+travel(1, z, y))
				}
			}
			cur[y-low[x]] = best
		}
		for _, s := range moves {
			p := x - s.dx
			if p < 0 {
				break
			}
			lo, hi := max(low[x], low[p]+s.dy), min(high[x], high[p]+s.dy)
			for y := lo; y <= hi; y++ {
				z, i := y-s.dy, y-low[x]
				t := dist[p][z-low[p]] + s.factor*(logY[y]-logY[z])
				if t < cur[i] {
					cur[i] = t
				}
			}
		}
		// Vertical costs telescope in each direction.
		for i := 1; i < len(cur); i++ {
			y := low[x] + i
			cur[i] = min(cur[i], cur[i-1]+(logY[y]-logY[y-1]))
		}
		for i := len(cur) - 2; i >= 0; i-- {
			y := low[x] + i
			cur[i] = min(cur[i], cur[i+1]+(logY[y+1]-logY[y]))
		}
	}
	return dist[d][0]
}

func main() { fmt.Printf("%.9f\n", solve(10000)) }
