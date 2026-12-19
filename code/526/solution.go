package main

import (
	"fmt"
	"math/bits"
)

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func mul(a, b, m int64) int64 {
	hi, lo := bits.Mul64(uint64(a), uint64(b))
	_, r := bits.Div64(hi, lo, uint64(m))
	return int64(r)
}
func prime(n int64) bool {
	d := n - 1
	for d%2 == 0 {
		d /= 2
	}
	// Deterministic Miller-Rabin for our large 64-bit candidates.
	for _, a := range []int64{2, 325, 9375, 28178, 450775, 9780504, 1795265022} {
		x := int64(1)
		for e := d; e > 0; e >>= 1 {
			if e&1 != 0 {
				x = mul(x, a, n)
			}
			a = mul(a, a, n)
		}
		if x == 1 {
			continue
		}
		for e := d; e < (n-1)/2 && x != n-1; e *= 2 {
			x = mul(x, x, n)
		}
		if x != n-1 {
			return false
		}
	}
	return true
}
func search(n, r int64) int64 {
	start := n - (n-r)%2520
	var step [9]int64
	for i := range step {
		step[i] = gcd(r+int64(i), 2520)
	}
	offsets := []int64{0}
	period := int64(1)
	// Extend the wheel of admissible offsets in sorted order.
	for _, p := range []int64{2, 3, 5, 7, 11, 13, 17, 19} {
		var next []int64
		for t := int64(0); t < p; t++ {
		outer:
			for _, j := range offsets {
				j += t * period
				x := start - 2520*j
				for i, d := range step {
					if (x+int64(i))/d%p == 0 {
						continue outer
					}
				}
				next = append(next, j)
			}
		}
		offsets = next
		period *= p
	}
	var primes []int64
	for p := int64(23); p <= 2000; p++ {
		d := int64(2)
		for d*d <= p && p%d != 0 {
			d++
		}
		if d*d > p {
			primes = append(primes, p)
		}
	}
	for b := int64(0); b < n/5040; b += period {
	candidate:
		for _, j := range offsets {
			x := start - 2520*(b+j)
			if x <= n/2 {
				return 0
			}
			for _, p := range primes {
				if (x+8)%p <= 8 {
					continue candidate
				}
			}
			var total int64
			for i, d := range step {
				q := (x + int64(i)) / d
				if !prime(q) {
					continue candidate
				}
				total += q
			}
			return total
		}
	}
	return 0
}
func solve(n int64) int64 {
	best := max(search(n, 311), search(n, 2201))
	if best <= 12499*((n+8)/2520+1) {
		panic("bound insufficient")
	}
	return best
}
func main() { fmt.Println(solve(10000000000000000)) }
