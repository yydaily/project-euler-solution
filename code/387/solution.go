package main

import (
	"fmt"
	"math"
)

const limit = 100_000_000_000_000

var primes = []int64{2}

func sieve(n int) {
	composite := make([]bool, (n+1)/2)
	for p := 3; p <= n; p += 2 {
		if composite[p/2] {
			continue
		}
		primes = append(primes, int64(p))
		if p <= n/p {
			for j := p * p / 2; j < len(composite); j += p {
				composite[j] = true
			}
		}
	}
}

func prime(x int64) bool {
	if x < 2 {
		return false
	}
	for _, p := range primes {
		if p*p > x {
			break
		}
		if x%p == 0 {
			return false
		}
	}
	return true
}

func visit(x, digits int64) int64 {
	var total int64
	base := 10 * x
	if prime(x / digits) {
		for _, d := range []int64{1, 3, 7, 9} {
			if base+d < limit && (digits+d)%3 != 0 && prime(base+d) {
				total += base + d
			}
		}
	}
	// Each longer prefix must be Harshad and leave room for a final digit.
	for d := int64(0); d <= 9; d++ {
		child := base + d
		if 10*child >= limit {
			break
		}
		if child%(digits+d) == 0 {
			total += visit(child, digits+d)
		}
	}
	return total
}

func main() {
	sieve(int(math.Sqrt(limit - 1)))
	var total int64
	for x := int64(1); x <= 9; x++ {
		total += visit(x, x)
	}
	fmt.Println(total)
}
