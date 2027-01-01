package main

import (
	"fmt"
	"math/bits"
)

func solve(limit int) int64 {
	composite := make([]byte, limit/16+1)
	flip := make([]byte, limit/8+1)
	for p := 3; p <= limit; p += 2 {
		if composite[p/16]&(1<<(p/2%8)) != 0 {
			continue
		}
		square := 0
		if p <= limit/p {
			square = p * p
			for j := p * p; j <= limit; j += 2 * p {
				composite[j/16] |= 1 << (j / 2 % 8)
			}
		}
		if p%8 < 5 {
			continue
		}
		exponent, old, nextSquare := 0, 0, square
		for j := p; j <= limit; j += p {
			exponent++
			if j == nextSquare {
				nextSquare += square
				exponent++
				q := j / square
				for q%p == 0 {
					q /= p
					exponent++
				}
			}
			next := bits.OnesCount(uint(exponent)) & 1
			if old != next {
				flip[j/8] ^= 1 << (j % 8)
			}
			old = next
		}
	}
	var factorial, total int64 = 1, 0
	odd, twos := 0, 0
	for n := 1; n <= limit; n++ {
		factorial = factorial * int64(n) % 1000000007
		odd ^= int(flip[n/8]>>(n%8)) & 1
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
