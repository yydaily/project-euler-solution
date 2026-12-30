package main

import (
	"fmt"
	"math"
)

const mod int64 = 1234567891011
const block = 4000000

// Only used for the initial fast doubling. Products can exceed 64 bits.
func multiply(a, b int64) int64 {
	var result int64
	for b > 0 {
		if b%2 == 1 {
			result = (result + a) % mod
		}
		a = 2 * a % mod
		b /= 2
	}
	return result
}

func sieve(low int64) []bool {
	high := low + block
	bound := int64(math.Sqrt(float64(high - 1)))
	// The base sieve stores odd 2*i+1. Keep full offsets in the interval.
	composite, marked := make([]bool, (bound+1)/2), make([]bool, block)
	for n := low; n < 2 && n < high; n++ {
		marked[n-low] = true
	}
	for n := max(4, low+(low&1)); n < high; n += 2 {
		marked[n-low] = true
	}
	for p := int64(3); p <= bound; p += 2 {
		if composite[p/2] {
			continue
		}
		for j := p * p; j <= bound; j += 2 * p {
			composite[j/2] = true
		}
		start := max(p*p, (low+p-1)/p*p)
		if start%2 == 0 {
			start += p
		}
		for j := start; j < high; j += 2 * p {
			marked[j-low] = true
		}
	}
	return marked
}

func solve(low int64, needed int) int64 {
	a, b := int64(0), int64(1)
	bit := int64(1)
	for bit <= low/2 {
		bit *= 2
	}
	for ; bit > 0; bit /= 2 {
		c := multiply(a, (2*b-a+mod)%mod)
		d := (multiply(a, a) + multiply(b, b)) % mod
		if low&bit == 0 {
			a, b = c, d
		} else {
			a, b = d, (c+d)%mod
		}
	}
	var total int64
	for needed > 0 {
		for _, marked := range sieve(low) {
			if !marked {
				total = (total + a) % mod
				needed--
				if needed == 0 {
					break
				}
			}
			a, b = b, (a+b)%mod
		}
		low += block
	}
	return total
}

func main() { fmt.Println(solve(100000000000001, 100000)) }
