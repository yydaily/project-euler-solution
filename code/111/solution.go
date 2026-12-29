package main

import "fmt"

func primesUpTo(limit int) []int64 {
	composite := make([]bool, limit+1)
	var primes []int64
	for p := 2; p <= limit; p++ {
		if composite[p] {
			continue
		}
		primes = append(primes, int64(p))
		if p <= limit/p {
			for i := p * p; i <= limit; i += p {
				composite[i] = true
			}
		}
	}
	return primes
}

var primes = primesUpTo(100000)

func isPrime(n int64) bool {
	for _, p := range primes {
		if p*p > n {
			break
		}
		if n%p == 0 {
			return false
		}
	}
	return n >= 2
}

// Fill the remaining places with exactly 'changes' digits different from d.
func search(d, left, changes int, prefix int64) int64 {
	if left == 0 {
		if isPrime(prefix) {
			return prefix
		}
		return 0
	}
	reserved := 0
	if left > 1 && (d%2 == 0 || d == 5) {
		reserved = 1
	}
	var sum int64
	for digit := 0; digit <= 9; digit++ {
		if prefix == 0 && digit == 0 {
			continue
		}
		if left == 1 && (digit%2 == 0 || digit == 5) {
			continue
		}
		remaining := changes
		if digit != d {
			remaining--
		}
		if remaining >= reserved && remaining < left {
			sum += search(d, left-1, remaining, 10*prefix+int64(digit))
		}
	}
	return sum
}

func main() {
	const length = 10
	var total int64
	for d := 0; d <= 9; d++ {
		for changes := 0; changes <= length; changes++ {
			if sum := search(d, length, changes, 0); sum != 0 {
				total += sum
				break
			}
		}
	}
	fmt.Println(total)
}
