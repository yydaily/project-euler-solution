package main

import (
	"fmt"
	"math/bits"
)

var required = []int{1, 3, 7, 9, 13, 27}
var gaps = []int{5, 11, 15, 17, 19, 21, 23, 25}
var primes = []int{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37,
	41, 43, 47, 53, 59, 61, 67, 71, 73, 79, 83, 89, 97}

func multiplyMod(a, b, mod uint64) uint64 {
	hi, lo := bits.Mul64(a, b)
	_, rem := bits.Div64(hi, lo, mod)
	return rem
}

func powerMod(base, exponent, mod uint64) uint64 {
	result := uint64(1)
	for exponent > 0 {
		if exponent%2 != 0 {
			result = multiplyMod(result, base, mod)
		}
		base = multiplyMod(base, base, mod)
		exponent /= 2
	}
	return result
}

func isPrime(n uint64) bool {
	// All inputs are odd and >= 101. The first 12 prime bases cover 64 bits.
	s := bits.TrailingZeros64(n - 1)
	d := (n - 1) >> s
	for _, base := range primes[:12] {
		x := powerMod(uint64(base), d, n)
		if x == 1 || x == n-1 {
			continue
		}
		for j := 1; j < s && x != n-1; j++ {
			x = multiplyMod(x, x, n)
		}
		if x != n-1 {
			return false
		}
	}
	return true
}

func matches(square uint64) bool {
	for _, offset := range required {
		if !isPrime(square + uint64(offset)) {
			return false
		}
	}
	for _, offset := range gaps {
		if isPrime(square + uint64(offset)) {
			return false
		}
	}
	return true
}

func main() {
	// n = 10k. Sieve k by the forbidden residues of each required offset.
	const size = 150_000_000 / 10
	blocked := make([]bool, size)
	for _, p := range primes {
		for r := 0; r < p; r++ {
			for _, offset := range required {
				if (100*r*r+offset)%p != 0 {
					continue
				}
				for k := r; k < size; k += p {
					blocked[k] = true
				}
				break
			}
		}
	}

	var total uint64
	for k := 1; k < size; k++ {
		n := uint64(10 * k)
		if !blocked[k] && matches(n*n) {
			total += n
		}
	}
	fmt.Println(total)
}
