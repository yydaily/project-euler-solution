package main

import "fmt"

const limit = 2000000000
const step = 840

var primes []int

func prime(n int) bool {
	for _, p := range primes {
		if p > n/p {
			break
		}
		if n%p == 0 {
			return false
		}
	}
	return n > 1
}

func practical(n int) bool {
	sigma := int64(1)
	for _, p := range primes {
		if p > n/p {
			break
		}
		// Every remaining prime factor is at least p and at most n.
		if int64(n) <= sigma+1 {
			return true
		}
		if int64(p) > sigma+1 {
			return false
		}
		if n%p != 0 {
			continue
		}
		factor := int64(1)
		for n%p == 0 {
			n /= p
			factor = factor*int64(p) + 1
		}
		sigma *= factor
	}
	return int64(n) <= sigma+1
}

func sieve(start int) []bool {
	blocked := make([]bool, (limit-start)/step+1)
	for _, p := range primes {
		if p <= 7 {
			continue
		}
		// Find the first index in each arithmetic progression divisible by p.
		multiple := 1
		for (1+multiple*p)%step != 0 {
			multiple++
		}
		inverse := (1 + multiple*p) / step
		for delta := -9; delta <= 9; delta += 6 {
			first := (p - (start+delta)%p) * inverse % p
			if start+delta+first*step == p {
				first += p
			}
			for j := first; j < len(blocked); j += p {
				blocked[j] = true
			}
		}
	}
	return blocked
}

func valid(n int) bool {
	for j := -8; j <= 8; j += 4 {
		if !practical(n + j) {
			return false
		}
	}
	for _, j := range []int{1, 5, 7} {
		if prime(n-j) || prime(n+j) {
			return false
		}
	}
	return true
}

func main() {
	for p := 2; p <= (limit+9)/p; p++ {
		if prime(p) {
			primes = append(primes, p)
		}
	}
	blocked := [2][]bool{sieve(20), sieve(820)}
	found, sum := 0, 0
	for i := range blocked[0] {
		for j := 0; j < 2; j++ {
			n := step*i + 20 + 800*j
			if n > limit || blocked[j][i] || !valid(n) {
				continue
			}
			sum += n
			found++
			if found == 4 {
				fmt.Println(sum)
				return
			}
		}
	}
}
