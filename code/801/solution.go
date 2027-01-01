package main

import (
	"fmt"
	"math"
)

const mod int64 = 993353399

func solve(lo, hi int64) int64 {
	size, limit := int(hi-lo+1), int(math.Sqrt(float64(hi)))
	skip := make([]bool, size)
	rest, f := make([]int64, size), make([]int64, size)
	for i := range rest {
		rest[i], f[i] = lo+int64(i)-1, 1
	}
	root := int(math.Sqrt(float64(limit)))
	block := 32768
	if root > block {
		block = root
	}
	base, composite := make([]bool, root+1), make([]bool, block)
	for p := 2; p*p <= root; p++ {
		if !base[p] {
			for j := p * p; j <= root; j += p {
				base[j] = true
			}
		}
	}
	for left := 2; left <= limit; left += block {
		right := left + block - 1
		if right > limit {
			right = limit
		}
		for i := range composite {
			composite[i] = false
		}
		for q := 2; q*q <= right; q++ {
			if base[q] {
				continue
			}
			first := (left + q - 1) / q * q
			if first < q*q {
				first = q * q
			}
			for j := first; j <= right; j += q {
				composite[j-left] = true
			}
		}
		for p := left; p <= right; p++ {
			if composite[p-left] {
				continue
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
