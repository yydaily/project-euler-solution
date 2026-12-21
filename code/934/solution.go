package main

import (
	"fmt"
)

func solve(limit int64) int64 {
	var primes, jumps []int64
	for p := int64(2); p <= 200; p++ {
		prime, step := true, int64(1)
		for _, q := range primes {
			if p%q == 0 {
				prime = false
				break
			}
			step = step * q % p
		}
		if !prime {
			continue
		}
		inv := int64(1)
		for step*inv%p != 1 {
			inv++
		}
		primes = append(primes, p)
		jumps = append(jumps, inv)
	}
	var visit func(int64, int64, int64, int) int64
	visit = func(first, step, count int64, i int) int64 {
		p := primes[i]
		if count < p {
			var total int64
			for k := int64(0); k < count; k++ {
				x := first + k*step
				j := i
				for x%primes[j]%7 == 0 {
					j++
				}
				total += primes[j]
			}
			return total
		}
		total := count * p
		for r := int64(0); r < p; r += 7 {
			offset := (r + p - first%p) * jumps[i] % p
			size := (count-1-offset)/p + 1
			total += visit(first+step*offset, step*p, size, i+1) - p*size
		}
		return total
	}
	return visit(1, 1, limit, 0)
}

func main() {
	fmt.Println(solve(100000000000000000))
}
