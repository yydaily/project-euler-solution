package main

import (
	"fmt"
)

func solve(k int) int64 {
	primes := make([]int, 0, k+1)
	for x := 2; len(primes) <= k; x++ {
		prime := true
		for _, p := range primes {
			if p*p > x {
				break
			}
			if x%p == 0 {
				prime = false
				break
			}
		}
		if prime {
			primes = append(primes, x)
		}
	}
	n, best := primes[k], primes[k-1]
	r := (k - n%k) % k
	loss := make([]int, r+1)
	for i := 1; i <= r; i++ {
		loss[i] = best - primes[k-1-i]
		for j := 1; j <= i/2; j++ {
			if v := loss[j] + loss[i-j]; v < loss[i] {
				loss[i] = v
			}
		}
	}
	return int64(n)*int64(best) - int64(loss[r])
}

func main() {
	fmt.Println(solve(7000))
}
