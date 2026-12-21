package main

import (
	"fmt"
	"math"
)

const mod int64 = 993353399

func solve(lo, hi int64) int64 {
	size, limit := int(hi-lo+1), int(math.Sqrt(float64(hi)))
	composite, skip := make([]bool, limit+1), make([]bool, size)
	rest, f := make([]int64, size), make([]int64, size)
	for i := range rest {
		rest[i], f[i] = lo+int64(i)-1, 1
	}
	for p := 2; p <= limit; p++ {
		if composite[p] {
			continue
		}
		if p <= limit/p {
			for j := p * p; j <= limit; j += p {
				composite[j] = true
			}
		}
		q := int64(p)
		offset := int((q - lo%q) % q)
		for i := offset; i < size; i += p {
			if lo+int64(i) > q {
				skip[i] = true
			}
		}
		for i := (offset + 1) % p; i < size; i += p {
			if skip[i] || rest[i] == 0 {
				continue
			}
			phi, term := q-1, int64(1)
			for rest[i]%q == 0 {
				rest[i] /= q
				term = (term*q%mod*q + phi) % mod
				phi = phi * q % mod
			}
			f[i] = f[i] * term % mod
		}
	}
	var total int64
	for i := range rest {
		if skip[i] || lo+int64(i) < 2 {
			continue
		}
		m := (lo + int64(i) - 1) % mod
		if rest[i] > 1 {
			q := rest[i] % mod
			f[i] = f[i] * ((q*q + q - 1 + mod) % mod) % mod
		}
		total = (total + m*(m+f[i])) % mod
	}
	return total
}

func main() {
	fmt.Println(solve(10000000000000000, 10000000001000000))
}
