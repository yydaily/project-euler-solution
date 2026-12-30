package main

import (
	"fmt"
	"math"
)

func triples(n int64) int64 {
	// For each odd x, count ordered positive (y,z) by the two-square theorem.
	limit := int64(math.Sqrt(float64(n / 2)))
	composite := make([]bool, limit+1)
	var primes []int64
	for p := int64(3); p <= limit; p += 2 {
		if composite[p] {
			continue
		}
		primes = append(primes, p)
		for j := p * p; j <= limit; j += 2 * p {
			composite[j] = true
		}
	}

	var total int64
	for x := int64(1); x*x < n; x += 2 {
		t, ways := (n-x*x)/2, int64(1)
		for _, p := range primes {
			if p*p > t {
				break
			}
			if t%p != 0 {
				continue
			}
			e := int64(0)
			for t%p == 0 {
				t /= p
				e++
			}
			if p%4 == 1 {
				ways *= e + 1
			} else if e%2 != 0 {
				ways = 0
				break
			}
		}
		if t > 1 {
			if t%4 == 1 {
				ways *= 2
			} else {
				ways = 0
			}
		}
		total += ways
	}
	return total
}
func solve(n int64) int64 {
	m, k := 8*n+3, 0
	for m%9 == 0 {
		m /= 9
		k++
	}
	count := triples(m)
	// Lift solutions with at least one coordinate prime to 3.
	primitive := count * [3]int64{3, 4, 2}[m%3]
	for i := 0; i < k; i++ {
		count += primitive
		primitive *= 3
	}
	return count
}
func main() { fmt.Println(solve(17526e9)) }
