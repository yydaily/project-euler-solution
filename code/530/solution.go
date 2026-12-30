package main

import (
	"fmt"
	"math"
)

func pairs(x int64) int64 {
	root := int64(math.Sqrt(float64(x)))
	var total int64
	for i := int64(1); i <= root; i++ {
		total += x / i
	}
	return 2*total - root*root
}
func solve(n int64) int64 {
	root := int(math.Sqrt(float64(n)))
	bound := min(int64(root), int64(4*math.Cbrt(float64(n))+0.5))
	small := make([]int64, bound+1)
	for i := range small {
		small[i] = int64(i)
	}
	for p := int64(2); p <= bound; p++ {
		if small[p] == p {
			for j := p; j <= bound; j += p {
				small[j] -= small[j] / p
			}
		}
	}
	for i := int64(1); i <= bound; i++ {
		small[i] += small[i-1]
	}

	// large[x] is the totient prefix sum at floor(sqrt(n/x)).
	limit := n / ((bound + 1) * (bound + 1))
	large := make([]int64, limit+1)
	for x := limit; x >= 1; x-- {
		y := int64(math.Sqrt(float64(n / x)))
		value := y * (y + 1) / 2
		for i := int64(2); i <= y; {
			q := y / i
			end := y / q
			var prefix int64
			if q <= bound {
				prefix = small[q]
			} else {
				prefix = large[x*i*i]
			}
			value -= (end - i + 1) * prefix
			i = end + 1
		}
		large[x] = value
	}

	var total, previous int64
	for d := int64(1); d <= int64(root); {
		x := n / (d * d)
		right := int64(math.Sqrt(float64(n / x)))
		var current int64
		if right <= bound {
			current = small[right]
		} else {
			current = large[x]
		}
		total += (current - previous) * pairs(x)
		previous = current
		d = right + 1
	}
	return total
}
func main() { fmt.Println(solve(1000000000000000)) }
