package main

import "fmt"

func solve(limit int) int64 {
	bound := limit / 3
	mu := make([]int, bound+1)
	mu[1] = 1
	for d := 1; d <= bound; d++ {
		for i := 2 * d; i <= bound; i += d {
			mu[i] -= mu[d]
		}
	}
	var total int64
	for t := 2; t <= bound; t++ {
		for d := 1; d*t <= bound; d++ {
			if mu[d] == 0 {
				continue
			}
			budget := limit / (t * d)
			var ways int64
			for g := 2; 3*g <= 2*budget; g++ {
				low := max(1, 2*g-budget)
				// Count pairs k*t <= g*x by scanning the shorter axis.
				if t < g {
					for x := 1; x <= t/2; x++ {
						ways += int64(max(0, g*x/t-low+1))
					}
				} else {
					for k := low; k <= g/2; k++ {
						ways += int64(t/2 + 1 - (k*t+g-1)/g)
					}
				}
			}
			total += int64(mu[d]) * ways
		}
	}
	return total
}

func main() { fmt.Println(solve(100000)) }
