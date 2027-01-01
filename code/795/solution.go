package main

import (
	"fmt"
	"math"
)

func solve(n int) int64 {
	limit := n / 2
	root := int(math.Sqrt(float64(n)))
	composite := make([]bool, root+1)
	for p := 2; p*p <= root; p++ {
		if !composite[p] {
			for j := p * p; j <= root; j += p {
				composite[j] = true
			}
		}
	}

	size := max(8192, root)
	weight := make([]int64, size)
	rest := make([]int, size)
	odd := int64((n + 1) / 2)
	total := -odd * odd
	for start := 1; start <= limit; start += size {
		length := min(size, limit+1-start)
		for k := 0; k < length; k++ {
			rest[k] = 2 * (start + k)
			weight[k] = int64(rest[k])
		}
		for p := 2; p <= root; p++ {
			if composite[p] {
				continue
			}
			step := p
			if p == 2 {
				step = 1
			}
			for k := (step - start%step) % step; k < length; k += step {
				value := weight[k] - weight[k]/int64(p)
				x := rest[k] / p
				// Each pair of copies of p contributes one p to the root.
				for x%p == 0 {
					value *= int64(p)
					x /= p
					if x%p != 0 {
						break
					}
					x /= p
				}
				weight[k], rest[k] = value, x
			}
		}
		for k := 0; k < length; k++ {
			value := weight[k]
			if rest[k] > 1 {
				value -= value / int64(rest[k])
			}
			count := int64(limit / (start + k))
			total += value * (count * (count + 1) / 2)
		}
	}
	return total
}

func main() {
	fmt.Println(solve(12345678))
}
