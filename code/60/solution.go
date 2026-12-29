package main

import (
	"fmt"
	"math"
)

func scale(p int) int {
	factor := 10
	for factor <= p {
		factor *= 10
	}
	return factor
}

func sieve(limit int) []int {
	composite := make([]bool, limit+1)
	for p := 2; p*p <= limit; p++ {
		if !composite[p] {
			for m := p * p; m <= limit; m += p {
				composite[m] = true
			}
		}
	}
	var primes []int
	for p := 2; p <= limit; p++ {
		if !composite[p] {
			primes = append(primes, p)
		}
	}
	return primes
}

// A failed Fermat test proves compositeness. Passing is only a filter.
func passesFermat(n int64) bool {
	power, value := int64(2), int64(1)
	for k := n - 1; k > 0; k /= 2 {
		if k%2 == 1 {
			value = value * power % n
		}
		power = power * power % n
	}
	return value == 1
}

func minimumSum(size, bound int) int {
	// Every member is below bound. Cover the square root of every concatenation.
	primes := sieve(int(math.Sqrt(float64(bound) * float64(scale(bound-1)))))
	var candidates []int
	factors := make([]int64, bound)
	for _, p := range primes {
		if p < bound && p != 2 && p != 5 {
			candidates = append(candidates, p)
			factors[p] = int64(scale(p))
		}
	}

	passes := func(a, b int, exact bool) bool {
		if (a+b)%3 == 0 {
			return false
		}
		ab := int64(a)*factors[b] + int64(b)
		ba := int64(b)*factors[a] + int64(a)
		// Both have the same digit count, so each exceeds sqrt(max(ab, ba)).
		// At bound 30000 each is below 3e9 and their product fits in 64 bits.
		product := ab * ba
		for _, p := range primes {
			if int64(p)*int64(p) > max(ab, ba) {
				break
			}
			if !exact && p > 47 {
				return passesFermat(ab) && passesFermat(ba)
			}
			if product%int64(p) == 0 {
				return false
			}
		}
		return true
	}

	var selected []int
	verify := func(last int) bool {
		for i, a := range selected {
			if !passes(a, last, true) {
				return false
			}
			for _, b := range selected[:i] {
				if !passes(b, a, true) {
					return false
				}
			}
		}
		return true
	}

	best := bound
	var search func([]int, int, int)
	search = func(options []int, need, total int) {
		if len(options) < need {
			return
		}
		if need == 1 {
			for _, p := range options {
				if total+p >= best {
					break
				}
				if verify(p) {
					best = total + p
					break
				}
			}
			return
		}
		for i, p := range options {
			if len(options)-i < need || total+need*p >= best {
				break
			}
			// Any later q needs room for p and another need - 2 primes above p.
			cutoff := best - total - (need-1)*p
			var remaining []int
			for _, q := range options[i+1:] {
				if q >= cutoff {
					break
				}
				if passes(p, q, false) {
					remaining = append(remaining, q)
				}
			}
			selected = append(selected, p)
			search(remaining, need-1, total+p)
			selected = selected[:len(selected)-1]
		}
	}
	search(candidates, size, 0)
	if best == bound {
		panic("No set found below the sum bound")
	}
	return best
}

func main() {
	fmt.Println(minimumSum(5, 30_000))
}
