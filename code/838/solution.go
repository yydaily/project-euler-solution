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
	fixed := 0.0
	for p := 3; p <= n; p += 10 {
		if !composite[p] {
			fixed += math.Log(float64(p))
		}
	}
	lower := 1
	for lower <= n/lower/lower {
		lower++
	}
	blocks := (n/lower + 1) / 10
	nine := make([]float64, blocks+1)
	for i := 1; i <= blocks; i++ {
		q := 10*i - 1
		nine[i] = nine[i-1]
		if !composite[q] {
			nine[i] += math.Log(float64(q))
		}
	}
	prefix, best := 0.0, float64(n)
	for p := 7; p <= n; p += 10 {
		if composite[p] {
			continue
		}
		// Try p as the smallest omitted prime ending in 7.
		if p >= lower {
			best = math.Min(best, prefix+nine[(n/p+1)/10])
		}
		if prefix >= best {
			break
		}
		prefix += math.Log(float64(p))
	}
	return fmt.Sprintf("%.6f", fixed+math.Min(prefix, best))
}

func main() {
	fmt.Println(solve(1000000))
}
