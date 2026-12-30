package main

import (
	"fmt"
	"math"
)

const mod int64 = 500500507

func solve(count int) int64 {
	limit := 16 * count
	root := int(math.Sqrt(float64(limit)))
	// Index i represents the odd number 2*i+1.
	excluded := make([]bool, limit/2)
	for p := 3; p <= root; p += 2 {
		if excluded[p/2] {
			continue
		}
		for j := p * p / 2; j < len(excluded); j += p {
			excluded[j] = true
		}
	}
	// Restore powers of odd primes, in descending order of the bases.
	for p := (root - 1) | 1; p >= 3; p -= 2 {
		if excluded[p/2] {
			continue
		}
		for power := int64(p * p); power <= int64(limit); power *= power {
			excluded[power/2] = false
		}
	}
	// Merge the even candidates 2, 4, 16, ... into the ordered stream.
	result, even := int64(1), int64(2)
	for i := 1; i <= len(excluded); i++ {
		if i < len(excluded) && excluded[i] {
			continue
		}
		odd := int64(2*i + 1)
		for even < odd {
			result = result * even % mod
			count--
			if count == 0 {
				return result
			}
			even *= even
		}
		if i == len(excluded) {
			break
		}
		result = result * odd % mod
		count--
		if count == 0 {
			return result
		}
	}
	panic("sieve bound too small")
}
func main() { fmt.Println(solve(500500)) }
