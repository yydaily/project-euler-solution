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
		rest := n / power
		if rest < p {
			weight := p - 1
			if p == 2 {
				weight = 3
			}
			total += weight * rest
			continue
		}
		previous := int64(1)
		for e := int64(2); ; e++ {
			current := power / p
			if e%p == 0 {
				current = power
			}
			if current > previous {
				tail := rest
				if rest >= p*p {
					tail = subtotal(rest, primes[i+1:])
				}
				total += (current - previous) * tail
			}
			if rest < p {
				break
			}
			power *= p
			rest = n / power
			previous = current
		}
	}
	return total
}
func solve(n int64) int64 {
	limit := int(math.Sqrt(float64(n)))
	composite := make([]bool, (limit+1)/2)
	var primes []int32
	if limit >= 2 {
		primes = append(primes, 2)
	}
	for p := 3; p <= limit; p += 2 {
		if composite[p/2] {
			continue
		}
		primes = append(primes, int32(p))
		if p <= limit/p {
			for j := p * p; j <= limit; j += 2 * p {
				composite[j/2] = true
			}
		}
	}
	return subtotal(n, primes) - 1
}
func main() { fmt.Println(solve(5000000000000000)) }
