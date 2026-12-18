package main

import (
	"fmt"
	"math"
)

func power(a, e, p int64) int64 {
	result := int64(1)
	for e > 0 {
		if e&1 != 0 {
			result = result * a % p
		}
		a = a * a % p
		e >>= 1
	}
	return result
}

// Find r with 2*r*r = 1 (mod p).
func root(p int64) int64 {
	if p%8 == 7 {
		return power(2, (p-3)/4, p)
	}
	// Tonelli-Shanks variant maintaining t = 2*r*r (mod p).
	q, s := p-1, 0
	for q%2 == 0 {
		q /= 2
		s++
	}
	z := int64(3)
	for power(z, (p-1)/2, p) == 1 {
		z++
	}
	c := power(z, q, p)
	r := power(2, (q-1)/2, p)
	t := 2 * r * r % p
	for t != 1 {
		i := 0
		for u := t; u != 1; u = u * u % p {
			i++
		}
		b := power(c, 1<<(s-i-1), p)
		r = r * b % p
		c = b * b % p
		t = t * c % p
		s = i
	}
	return r
}

func main() {
	const limit = 50_000_000
	bound := int64(math.Sqrt(2*limit*limit - 1))
	sieve := make([]bool, bound/2+1)
	for p := int64(3); p*p <= bound; p += 2 {
		if sieve[p/2] {
			continue
		}
		for j := p * p; j <= bound; j += 2 * p {
			sieve[j/2] = true
		}
	}
	composite := make([]bool, limit+1)
	for p := int64(7); p <= bound; p += 2 {
		if sieve[p/2] || (p%8 != 1 && p%8 != 7) {
			continue
		}
		r := root(p)
		for _, start := range []int64{r, p - r} {
			if 2*start*start-1 == p {
				start += p
			} // Keep the prime itself.
			for n := start; n <= limit; n += p {
				composite[n] = true
			}
		}
	}
	total := 0
	for _, marked := range composite[2:] {
		if !marked {
			total++
		}
	}
	fmt.Println(total)
}
