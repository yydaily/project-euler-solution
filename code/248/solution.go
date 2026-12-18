package main

import (
	"fmt"
	"sort"
)

const target int64 = 6_227_020_800 // 13!

var primes, answers []int64
var cache = make(map[int64][]int64)

func prime(n int64) bool {
	if n%2 == 0 {
		return n == 2
	}
	for p := int64(3); p*p <= n; p += 2 {
		if n%p == 0 {
			return false
		}
	}
	return true
}

func candidates(rem int64) []int64 {
	if list, ok := cache[rem]; ok {
		return list
	}
	// The largest remaining prime factor of n must cover this factor of rem.
	largest := int64(2)
	for _, q := range []int64{3, 5, 7, 11, 13} {
		if rem%q == 0 {
			largest = q
		}
	}
	var list []int64
	for _, p := range primes {
		if p >= largest && rem%(p-1) == 0 {
			list = append(list, p)
		}
	}
	cache[rem] = list
	return list
}

func search(rem, bound, value int64) {
	if rem == 1 {
		answers = append(answers, value)
		if bound > 2 {
			answers = append(answers, 2*value)
		} // phi(2) = 1
		return
	}
	for _, p := range candidates(rem) {
		if p >= bound {
			break
		}
		rest, product := rem/(p-1), value*p
		for {
			search(rest, p, product)
			if rest%p != 0 {
				break
			}
			rest /= p
			product *= p
		}
	}
}

func main() {
	for d := int64(1); d*d <= target; d++ {
		if target%d != 0 {
			continue
		}
		if prime(d + 1) {
			primes = append(primes, d+1)
		}
		if d != target/d && prime(target/d+1) {
			primes = append(primes, target/d+1)
		}
	}
	sort.Slice(primes, func(i, j int) bool { return primes[i] < primes[j] })
	search(target, target+2, 1)
	sort.Slice(answers, func(i, j int) bool { return answers[i] < answers[j] })
	fmt.Println(answers[149999])
}
