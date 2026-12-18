package main

import "fmt"

const power = 1234567890
const mod = 1000000000000000000

func inverse(p, target int64) int64 {
	// A block of p^j contributes weight = 1 + p + ... + p^(j-1).
	weight := int64(1)
	for weight*p+1 <= target {
		weight = weight*p + 1
	}
	var result int64
	for target > 0 {
		result += (target / weight) * (weight*(p-1) + 1)
		target %= weight
		weight /= p
	}
	return result
}

func solve(limit int) int64 {
	divisor := make([]int, limit+1)
	for p := 2; p <= limit; p++ {
		if divisor[p] != 0 {
			continue
		}
		for j := p; j <= limit; j += p {
			divisor[j] = p
		}
	}
	need := make([]int64, limit+1)
	var best, total int64
	for i := 2; i <= limit; i++ {
		for x := i; x > 1; {
			p := divisor[x]
			for x%p == 0 {
				need[p] += power
				x /= p
			}
			// The base-p digit sum of best is at most 64*(p-1).
			if (need[p]+64)*int64(p-1) > best {
				if n := inverse(int64(p), need[p]); n > best {
					best = n
				}
			}
		}
		if i >= 10 {
			total = (total + best) % mod
		}
	}
	return total
}

func main() { fmt.Println(solve(1000000)) }
