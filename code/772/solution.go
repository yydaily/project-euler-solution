package main

import (
	"fmt"
	"math"
)

func solve(k int) int64 {
	total := int64(2)
	for total <= int64(k) {
		total *= 2
	}
	root := int(math.Sqrt(float64(k)))
	base := make([]bool, (root+1)/2)
	var primes []int
	for p := 3; p <= root; p += 2 {
		if base[p/2] {
			continue
		}
		primes = append(primes, p)
		for j := p * p / 2; j < len(base); j += p {
			base[j] = true
		}
		power := int64(p)
		for power*int64(p) <= int64(k) {
			power *= int64(p)
		}
		total = total * power % 1000000007
	}

	// Each surviving odd number above sqrt(k) contributes exactly once.
	stop, block := (k+1)/2, max(root, 1<<16)
	composite := make([]bool, block)
	for lo := len(base); lo < stop; lo += block {
		hi := min(stop, lo+block)
		clear(composite[:hi-lo])
		for _, p := range primes {
			if p*p/2 >= hi {
				break
			}
			first := max(p*p/2-lo, (p/2-lo%p+p)%p)
			for j := first; j < hi-lo; j += p {
				composite[j] = true
			}
		}
		for j := lo; j < hi; j++ {
			if !composite[j-lo] {
				total = total * int64(2*j+1) % 1000000007
			}
		}
	}
	return total
}
func main() { fmt.Println(solve(100000000)) }
