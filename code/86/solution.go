package main

import "fmt"

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func add(counts []int, longest, pairSum int) {
	if pairSum > 2*longest {
		return
	}
	for c, s := longest, pairSum; c < len(counts); c, s = c+longest, s+pairSum {
		// a + b = s and 1 <= a <= b <= c.
		counts[c] += s/2 - max(1, s-c) + 1
	}
}

func main() {
	for limit := 1; ; limit *= 2 {
		counts := make([]int, limit+1)
		// The hypotenuse is at most sqrt(5) * limit, hence m^2 < 3 * limit.
		for m := 2; m*m <= 3*limit; m++ {
			for n := 1 + m%2; n < m; n += 2 {
				if gcd(m, n) != 1 {
					continue
				}
				x, y := m*m-n*n, 2*m*n
				add(counts, x, y)
				add(counts, y, x)
			}
		}
		total := 0
		for c, count := range counts {
			total += count
			if total > 1_000_000 {
				fmt.Println(c)
				return
			}
		}
	}
}
