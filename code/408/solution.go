package main

import (
	"fmt"
	"math"
	"sort"
)

const mod = 1_000_000_007

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func power(x, e int64) int64 {
	v := int64(1)
	for ; e > 0; e >>= 1 {
		if e&1 != 0 {
			v = v * x % mod
		}
		x = x * x % mod
	}
	return v
}

type point struct{ x, y int }

func paths(n int) int64 {
	fac, inv := make([]int32, 2*n+1), make([]int32, n+1)
	fac[0] = 1
	for i := 1; i <= 2*n; i++ {
		fac[i] = int32(int64(fac[i-1]) * int64(i) % mod)
	}
	inv[n] = int32(power(int64(fac[n]), mod-2))
	for i := n; i > 0; i-- {
		inv[i-1] = int32(int64(inv[i]) * int64(i) % mod)
	}
	ways := func(x, y int) int64 { return int64(fac[x+y]) * int64(inv[x]) % mod * int64(inv[y]) % mod }

	var points []point
	root := int(math.Sqrt(float64(n)))
	for m := 2; m*m <= 2*root; m++ {
		for r := 1 + m%2; r < m; r += 2 {
			if gcd(m, r) != 1 {
				continue
			}
			u, v := m*m-r*r, 2*m*r
			for k := 1; k*max(u, v) <= root; k++ {
				a, b := k*min(u, v), k*max(u, v)
				points = append(points, point{a * a, b * b})
			}
		}
	}
	sort.Slice(points, func(i, j int) bool {
		if points[i].x != points[j].x {
			return points[i].x < points[j].x
		}
		return points[i].y < points[j].y
	})
	first := make([]int64, len(points))
	answer := ways(n, n)
	for i, p := range points {
		x, y := p.x, p.y
		count := ways(x, y)
		for j, q := range points[:i] {
			a, b := q.x, q.y
			if b > y {
				continue
			}
			// Both reflections have the same number of remaining steps.
			factors := int64(inv[x-a]) * int64(inv[y-b])
			if b <= x {
				factors += int64(inv[x-b]) * int64(inv[y-a])
			}
			common := first[j] * int64(fac[x+y-a-b]) % mod
			count -= common * (factors % mod) % mod
		}
		first[i] = (count%mod + mod) % mod
		answer -= 2 * first[i] * ways(n-x, n-y) % mod
	}
	return (answer%mod + mod) % mod
}

func main() { fmt.Println(paths(10_000_000)) }
