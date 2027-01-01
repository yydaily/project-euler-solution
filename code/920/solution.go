package main

import (
	"fmt"
)

var primes = [...]int64{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47, 53}

func minimum(powers []int, k, limit int64) int64 {
	var need [16]int
	extra := len(powers)
	for i, p := range primes {
		for k%p == 0 {
			k /= p
			need[i]++
			if need[i] == 1 {
				extra--
			}
		}
		if k == 1 {
			break
		}
	}
	if extra < 0 {
		return 0
	}
	for i := 0; extra > 0; i++ {
		if need[i] == 0 {
			need[i] = 1
			extra--
		}
	}
	used := 0
	x := int64(1)
	for i := len(primes) - 1; i >= 0; i-- {
		if need[i] == 0 {
			continue
		}
		j := len(powers) - 1
		for j >= 0 && (used&(1<<j) != 0 || powers[j] < need[i]) {
			j--
		}
		if j < 0 {
			return 0
		}
		used |= 1 << j
		for e := 0; e < powers[j]; e++ {
			if x > limit/primes[i] {
				return 0
			}
			x *= primes[i]
		}
	}
	return x
}

func solve(limit int64) int64 {
	best := map[int64]int64{}
	var visit func([]int, int, int64, int64)
	visit = func(powers []int, maxPower int, bound, k int64) {
		upper := limit
		if current, ok := best[k]; ok {
			upper = current - 1
		}
		if bound <= upper {
			if x := minimum(powers, k, upper); x > 0 {
				best[k] = x
			}
		}
		// Children have different divisor counts, so keep the original limit.
		p := primes[len(powers)]
		for e := 1; e <= maxPower && bound <= limit/p; e++ {
			bound *= p
			visit(append(powers, e), e, bound, k*int64(e+1))
		}
	}
	visit(nil, 53, 1, 1)
	var total int64
	for _, x := range best {
		total += x
	}
	return total
}

func main() {
	fmt.Println(solve(10000000000000000))
}
