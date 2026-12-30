package main

import (
	"fmt"
	"math"
)

func first(row int) int64 {
	return int64(row)*int64(row-1)/2 + 1
}

func sieve(limit int) []int {
	composite := make([]bool, limit+1)
	var primes []int
	for p := 2; p <= limit; p++ {
		if composite[p] {
			continue
		}
		primes = append(primes, p)
		if p <= limit/p {
			for i := p * p; i <= limit; i += p {
				composite[i] = true
			}
		}
	}
	return primes
}

func rowSum(n int, primes []int) int64 {
	// A triplet touching row n can span at most rows n-2 through n+2.
	low, high := first(max(1, n-2))|1, first(n+3)
	composite := make([]bool, (high-low+1)/2)
	if low == 1 {
		composite[0] = true
	}
	for _, p := range primes {
		if p == 2 {
			continue
		}
		step := int64(p)
		if step*step >= high {
			break
		}
		start := max(step*step, (low+step-1)/step*step)
		if start%2 == 0 {
			start += step
		}
		for v := start; v < high; v += 2 * step {
			composite[(v-low)/2] = true
		}
	}

	// Each entry represents low + 2*i. Handle the only even prime separately.
	isPrime := func(value int64) bool {
		return value == 2 || value%2 != 0 && !composite[(value-low)/2]
	}
	isCentre := func(row, col int) bool {
		if !isPrime(first(row) + int64(col)) {
			return false
		}
		count := 0
		for r := row - 1; r <= row+1; r++ {
			base := first(r)
			for c := max(0, col-1); c <= min(r-1, col+1); c++ {
				if isPrime(base + int64(c)) {
					count++
				}
			}
		}
		return count >= 3 // The centre itself and two prime neighbours.
	}

	var total int64
	for col := 0; col < n; col++ {
		value := first(n) + int64(col)
		if !isPrime(value) {
			continue
		}
		member := false
		for r := n - 1; r <= n+1 && !member; r++ {
			for c := max(0, col-1); c <= min(r-1, col+1); c++ {
				if isCentre(r, c) {
					member = true
					break
				}
			}
		}
		if member {
			total += value
		}
	}
	return total
}

func main() {
	primes := sieve(int(math.Sqrt(float64(first(7208785+3) - 1))))
	fmt.Println(rowSum(5678027, primes) + rowSum(7208785, primes))
}
