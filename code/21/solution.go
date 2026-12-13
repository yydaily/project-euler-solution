package main

import "fmt"

func properDivisorSum(n int) int {
	if n < 2 {
		return 0
	}

	sum := 1
	for d := 2; d*d <= n; d++ {
		if n%d == 0 {
			sum += d
			if d*d != n {
				sum += n / d
			}
		}
	}
	return sum
}

func main() {
	const limit = 10000
	sums := make([]int, limit)
	// Start at 2*d to exclude d itself.
	for d := 1; 2*d < limit; d++ {
		for multiple := 2 * d; multiple < limit; multiple += d {
			sums[multiple] += d
		}
	}

	total := 0
	for a := 2; a < limit; a++ {
		b := sums[a]
		// Only a has to be below the limit.
		var sumB int
		if b < limit {
			sumB = sums[b]
		} else {
			sumB = properDivisorSum(b)
		}
		if a != b && sumB == a {
			total += a
		}
	}
	fmt.Println(total)
}
