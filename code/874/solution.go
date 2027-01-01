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
	var parts []int
	for i := 1; i <= r; i++ {
		single := best - primes[k-1-i]
		split := single + 1
		for _, j := range parts {
			if 2*j > i {
				break
			}
			if v := loss[j] + loss[i-j]; v < split {
				split = v
			}
		}
		if single < split {
			parts = append(parts, i)
			loss[i] = single
		} else {
			loss[i] = split
		}
	}
	return int64(n)*int64(best) - int64(loss[r])
}

func main() {
	fmt.Println(solve(7000))
}
