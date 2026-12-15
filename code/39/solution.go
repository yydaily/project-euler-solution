package main

import "fmt"

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func main() {
	const limit = 1000
	var counts [limit + 1]int

	// Euclid's formula gives perimeter 2m(m+n). Coprime m > n of
	// opposite parity generate each primitive right triangle once.
	for m := 2; 2*m*(m+1) <= limit; m++ {
		for n := 1 + m%2; n < m; n += 2 {
			perimeter := 2 * m * (m + n)
			if perimeter > limit {
				break
			}
			if gcd(m, n) != 1 {
				continue
			}

			// Scaling all three sides scales the perimeter by the same factor.
			for p := perimeter; p <= limit; p += perimeter {
				counts[p]++
			}
		}
	}

	best := 0
	for p, count := range counts {
		if count > counts[best] {
			best = p
		}
	}
	fmt.Println(best)
}
