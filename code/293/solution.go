package main

import "fmt"

const limit = 1000000000

var primes []int
var offsets = make(map[int]bool)

func prime(n int) bool {
	for _, p := range primes {
		if p > n/p {
			break
		}
		if n%p == 0 {
			return false
		}
	}
	return true
}

func visit(value int64, index int) {
	p := int64(primes[index])
	for value*p < limit {
		value *= p
		offset := 3
		for !prime(int(value) + offset) {
			offset += 2
		}
		offsets[offset] = true
		visit(value, index+1)
	}
}

func main() {
	// Bertrand's postulate bounds the next prime by 2*limit.
	for n := 2; n*n <= 2*limit; n++ {
		if prime(n) {
			primes = append(primes, n)
		}
	}
	visit(1, 0)
	sum := 0
	for offset := range offsets {
		sum += offset
	}
	fmt.Println(sum)
}
