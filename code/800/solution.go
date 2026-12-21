package main

import (
	"fmt"
	"math"
)

func solve(base, exponent int) int64 {
	limit := float64(exponent) * math.Log(float64(base))
	bound := int(limit/math.Ln2) + 1
	composite := make([]bool, bound+1)
	var primes []int
	for p := 2; p <= bound; p++ {
		if composite[p] {
			continue
		}
		primes = append(primes, p)
		if p <= bound/p {
			for j := p * p; j <= bound; j += p {
				composite[j] = true
			}
		}
	}
	var total int64
	j := len(primes) - 1
	for i := 0; i < j; i++ {
		p := float64(primes[i])
		logP := math.Log(p)
		for j > i {
			q := float64(primes[j])
			if q*logP+p*math.Log(q) <= limit {
				break
			}
			j--
		}
		total += int64(j - i)
	}
	return total
}

func main() {
	fmt.Println(solve(800800, 800800))
}
