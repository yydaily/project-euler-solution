package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

const limit = 1000000000000

func sieve(maximum int) []int64 {
	composite := make([]bool, maximum+1)
	var primes []int64
	for p := 2; p <= maximum; p++ {
		if composite[p] {
			continue
		}
		primes = append(primes, int64(p))
		if p <= maximum/p {
			for k := p * p; k <= maximum; k += p {
				composite[k] = true
			}
		}
	}
	return primes
}

func isPrime(n int64, primes []int64) bool {
	for _, p := range primes {
		if p*p > n {
			break
		}
		if n%p == 0 {
			return false
		}
	}
	return n > 1
}

func primeProof(n int64, primes []int64) bool {
	for place := int64(1); place <= n; place *= 10 {
		digit := n / place % 10
		for replacement := int64(0); replacement < 10; replacement++ {
			if replacement == digit {
				continue
			}
			if isPrime(n+(replacement-digit)*place, primes) {
				return false
			}
		}
		// Other positions cannot remove the factor 2 or 5.
		if n%2 == 0 || n%5 == 0 {
			break
		}
	}
	return true
}

func main() {
	// A digit change still leaves the number below 10^12.
	primes := sieve(1000000)
	var candidates []int64
	for _, q := range primes {
		cube := q * q * q
		if 4*cube >= limit {
			break
		}
		maxSquare := (limit - 1) / cube
		for _, p := range primes {
			if p*p > maxSquare {
				break
			}
			if p == q {
				continue
			}
			n := p * p * cube
			if strings.Contains(strconv.FormatInt(n, 10), "200") {
				candidates = append(candidates, n)
			}
		}
	}
	sort.Slice(candidates, func(i, j int) bool { return candidates[i] < candidates[j] })
	count := 0
	for _, n := range candidates {
		if primeProof(n, primes) {
			count++
			if count == 200 {
				fmt.Println(n)
				return
			}
		}
	}
	panic("search bound too small")
}
