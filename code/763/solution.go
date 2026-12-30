package main

import (
	"fmt"
	"math"
)

func solve(n int) int64 {
	const mod = 1000000000
	w := int(math.Sqrt(float64(n))) + 3
	a, b := make([][]int64, w), make([][]int64, w)
	for i := range a {
		a[i] = make([]int64, w*w/2)
		b[i] = make([]int64, w*w/2)
	}
	history := make([]int64, w)
	q := int64(1)
	history[0] = q
	for t := 1; t < n; t++ {
		row := t % w
		if t >= 3 {
			s := (t - 2) % w
			a[row][0] = (history[(t-3)%w] + 4*a[s][0] + 2*a[s][1] + b[s][1]) % mod
			b[row][0] = a[row][0]
		}
		q = (3*q + 3*a[row][0]) % mod
		history[row] = q
		for l := 1; (l+2)*(l+3)/2 <= t && t+(l+1)*(l+2)/2 <= n; l++ {
			s := (t - l - 2) % w
			first := l*(l-1)/2 + 1
			last := first + l - 1
			for i := first; i <= last; i++ {
				edge := 0
				if i == last {
					edge = 1
				}
				down, up, j := i-l+1-edge, i+l+1, i+1-edge
				a[row][i] = (a[s][i] + b[s][last+1] + a[s][up] + a[s][down] + b[s][first] + a[s][j]) % mod
				b[row][i] = (b[s][i] + b[s][up] + b[s][down] + b[s][j] + int64(1+edge)*(a[s][last+1]+a[s][first])) % mod
			}
		}
	}
	return q
}
func main() { fmt.Println(solve(10000)) }
