package main

import (
	"fmt"
	"math"
)

func solve(n int) string {
	composite := make([]bool, n+1)
	for p := 2; p*p <= n; p++ {
		if !composite[p] {
			for j := p * p; j <= n; j += p {
				composite[j] = true
			}
		}
	}
	nine := make([]float64, n+1)
	fixed := 0.0
	for p := 2; p <= n; p++ {
		nine[p] = nine[p-1]
		if composite[p] {
			continue
		}
		if p%10 == 3 {
			fixed += math.Log(float64(p))
		}
		if p%10 == 9 {
			nine[p] += math.Log(float64(p))
		}
	}
	prefix, best := 0.0, float64(n)
	for p := 7; p <= n; p += 10 {
		if composite[p] {
			continue
		}
		// Try p as the smallest omitted prime ending in 7.
		if p > n/p/p {
			best = math.Min(best, prefix+nine[n/p])
		}
		prefix += math.Log(float64(p))
	}
	return fmt.Sprintf("%.6f", fixed+math.Min(prefix, best))
}

func main() {
	fmt.Println(solve(1000000))
}
