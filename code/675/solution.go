package main

import (
	"fmt"
	"math"
)

const mod int64 = 1000000087

func solve(n int) int64 {
	root := int(math.Sqrt(float64(n)))
	factor := make([]int64, root+1)
	for i := range factor {
		factor[i] = 1
	}
	for p := 2; p <= root; p++ {
		if factor[p] != 0 {
			for j := p * p; j <= root; j += p {
				factor[j] = 0
			}
		}
	}

	size := max(8192, root)
	num, den, rest := make([]int32, size), make([]int32, size), make([]int32, size)
	var product, denominator, total int64 = 1, 1, 0
	for start := 2; start <= n; start += size {
		length := min(size, n+1-start)
		for k := 0; k < length; k++ {
			num[k], den[k], rest[k] = 1, 1, int32(start+k)
		}
		for p := 2; p <= root; p++ {
			weight := factor[p]
			if weight == 0 {
				continue
			}
			for k := (p - start%p) % p; k < length; k += p {
				den[k] = int32(int64(den[k]) * weight % mod)
				x := int(rest[k]) / p
				weight += 2
				for x%p == 0 {
					x /= p
					weight += 2
				}
				rest[k] = int32(x)
				num[k] = int32(int64(num[k]) * weight % mod)
			}
			factor[p] = weight
		}
		for k := 0; k < length; k++ {
			a, b := int64(num[k]), int64(den[k])
			if rest[k] > 1 {
				// The remaining prime exceeds sqrt(n), so its square never occurs.
				weight := 1 + 2*int64((start+k)/int(rest[k]))
				a = a * weight % mod
				b = b * (weight - 2) % mod
			}
			product = product * a % mod
			denominator = denominator * b % mod
			total = (total*b + product) % mod
		}
	}
	for e := mod - 2; e > 0; e /= 2 {
		if e%2 == 1 {
			total = total * denominator % mod
		}
		denominator = denominator * denominator % mod
	}
	return total
}
func main() { fmt.Println(solve(10000000)) }
