package main

import "fmt"

const full = (1 << 9) - 1

func primesUpTo(limit int) []int {
	composite := make([]bool, limit+1)
	var primes []int
	for p := 2; p <= limit; p++ {
		if composite[p] {
			continue
		}
		primes = append(primes, p)
		for i := p * p; i <= limit; i += p {
			composite[i] = true
		}
	}
	return primes
}

// All nine digits sum to 45, so every possible prime has at most eight digits.
var primes = primesUpTo(10000)

func isPrime(n int) bool {
	if n < 10 {
		return n == 2 || n == 3 || n == 5 || n == 7
	}
	if n%2 == 0 || n%5 == 0 || n%3 == 0 {
		return false
	}
	for _, p := range primes {
		if p*p > n {
			break
		}
		if n%p == 0 {
			return false
		}
	}
	return true
}

func visit(value, used int, counts *[full + 1]int) {
	if isPrime(value) {
		counts[used]++
	}
	if value >= 10_000_000 {
		return
	}
	for digit := 1; digit <= 9; digit++ {
		bit := 1 << (digit - 1)
		if used&bit == 0 {
			visit(value*10+digit, used|bit, counts)
		}
	}
}

func main() {
	var counts, ways [full + 1]int
	visit(0, 0, &counts)
	ways[0] = 1
	for mask := 1; mask <= full; mask++ {
		// Only one prime in the set contains the smallest remaining digit.
		first := mask & -mask
		for part := mask; part != 0; part = (part - 1) & mask {
			if part&first != 0 {
				ways[mask] += counts[part] * ways[mask^part]
			}
		}
	}
	fmt.Println(ways[full])
}
