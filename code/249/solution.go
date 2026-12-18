package main

import "fmt"

const mod int64 = 10_000_000_000_000_000

func sieve(n int) []bool {
	prime := make([]bool, n+1)
	for i := 2; i <= n; i++ {
		prime[i] = true
	}
	for p := 2; p*p <= n; p++ {
		if !prime[p] {
			continue
		}
		for i := p * p; i <= n; i += p {
			prime[i] = false
		}
	}
	return prime
}

func solve(limit int) int64 {
	prime := sieve(limit - 1)
	total := 0
	for i, ok := range prime {
		if ok {
			total += i
		}
	}
	ways := make([]int64, total/2+1)
	ways[0] = 1
	used := 0
	for p, ok := range prime {
		if !ok {
			continue
		}
		half := (used + p) / 2
		// Restore the old coefficients needed beyond the previous midpoint.
		for s := used/2 + 1; s <= half; s++ {
			if s <= used {
				ways[s] = ways[used-s]
			}
		}
		for s := half; s >= p; s-- {
			ways[s] += ways[s-p]
			if ways[s] >= mod {
				ways[s] -= mod
			}
		}
		used += p
	}
	var answer int64
	for s, ok := range sieve(total) {
		if ok {
			index := s
			if total-s < index {
				index = total - s
			}
			answer = (answer + ways[index]) % mod
		}
	}
	return answer
}

func main() { fmt.Printf("%016d\n", solve(5000)) }
