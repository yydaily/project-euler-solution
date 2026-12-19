package main

import (
	"fmt"
	"math"
)

func subtotal(n int64, primes []int32) int64 {
	total := n // empty product
	for i, v := range primes {
		p := int64(v)
		power := p * p
		if power > n {
			break
		}
		previous := int64(1)
		for e := int64(2); ; e++ {
			rest := n / power
			current := power / p
			if e%p == 0 {
				current = power
			}
			if current > previous {
				total += (current - previous) * subtotal(rest, primes[i+1:])
			}
			if rest < p {
				break
			}
			power *= p
			previous = current
		}
	}
	return total
}
func solve(n int64) int64 {
	limit := int(math.Sqrt(float64(n)))
	composite := make([]bool, limit+1)
	var primes []int32
	for p := 2; p <= limit; p++ {
		if composite[p] {
			continue
		}
		primes = append(primes, int32(p))
		if p <= limit/p {
			for j := p * p; j <= limit; j += p {
				composite[j] = true
			}
		}
	}
	return subtotal(n, primes) - 1
}
func main() { fmt.Println(solve(5000000000000000)) }
