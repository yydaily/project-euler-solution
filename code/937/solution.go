package main

import (
	"fmt"
	"math/bits"
)

func solve(limit int) int64 {
	composite := make([]bool, limit/2+1)
	flip := make([]byte, limit+1)
	for p := 3; p <= limit; p += 2 {
		if composite[p/2] {
			continue
		}
		small := p <= limit/p
		if small {
			for j := p * p; j <= limit; j += 2 * p {
				composite[j/2] = true
			}
		}
		if p%8 < 5 {
			continue
		}
		exponent, old := 0, 0
		for j := p; j <= limit; j += p {
			exponent++
			if small {
				q := j / p
				for q%p == 0 {
					q /= p
					exponent++
				}
			}
			next := bits.OnesCount(uint(exponent)) & 1
			flip[j] ^= byte(old ^ next)
			old = next
		}
	}
	var factorial, total int64 = 1, 0
	odd, twos := 0, 0
	for n := 1; n <= limit; n++ {
		factorial = factorial * int64(n) % 1000000007
		odd ^= int(flip[n])
		twos += bits.TrailingZeros(uint(n))
		if odd == bits.OnesCount(uint(twos))&1 {
			total += factorial
		}
	}
	return total % 1000000007
}

func main() {
	fmt.Println(solve(100000000))
}
