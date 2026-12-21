package main

import (
	"fmt"
)

func solve(limit int) int64 {
	spf := make([]int, limit+1)
	for p := 3; p <= limit; p += 2 {
		if spf[p] != 0 {
			continue
		}
		for j := p; j <= limit; j += 2 * p {
			if spf[j] == 0 {
				spf[j] = p
			}
		}
	}
	odd := []int64{1}
	var total int64
	for n := 3; n <= limit; n++ {
		odd = odd[:1]
		for side := 0; side < 2; side++ {
			x := n - side
			for x%2 == 0 {
				x /= 2
			}
			for x > 1 {
				p, power, size := spf[x], int64(1), len(odd)
				for x%p == 0 {
					x /= p
					power *= int64(p)
					for _, d := range odd[:size] {
						odd = append(odd, d*power)
					}
				}
			}
		}
		product := int64(n) * int64(n-1)
		for _, d := range odd {
			if other := product / d; other > d {
				d = other
			}
			total += d - int64(n)
		}
	}
	return total
}

func main() {
	fmt.Println(solve(1234567))
}
