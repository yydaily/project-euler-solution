package main

import (
	"fmt"
	"math"
)

func pi(n int) int {
	if n < 2 {
		return 0
	}
	root := int(math.Sqrt(float64(n)))
	small, large := make([]int, root+1), make([]int, root+1)
	for i := 1; i <= root; i++ {
		small[i] = i - 1
		large[i] = n/i - 1
	}
	for p := 2; p <= root; p++ {
		before := small[p-1]
		if small[p] == before {
			continue
		}
		for i := 1; i <= root && i <= n/(p*p); i++ {
			d := i * p
			if d <= root {
				large[i] -= large[d] - before
			} else {
				large[i] -= small[n/d] - before
			}
		}
		for j := root; j >= p*p; j-- {
			small[j] -= small[j/p] - before
		}
	}
	return large[1]
}

func count(n int) int64 {
	primes := pi(n)
	if n < 4 {
		return int64(primes)
	}
	// For n >= 4 only the odd endpoint can contribute to pi(n)-pi(n-2).
	odd, extra := (n-1)|1, 1
	for d := 3; d*d <= odd; d += 2 {
		if odd%d == 0 {
			extra = 0
			break
		}
	}
	pairs := (n/2 - 1) + (primes - extra - 1)
	length := int64(max(0, n/2-2))
	return int64(primes+pairs) + length*(int64(n)-4-length)
}
func solve() int64 {
	a, b := 1, 1
	var total int64
	for i := 3; i <= 44; i++ {
		a, b = b, a+b
		total += count(b)
	}
	return total
}
func main() { fmt.Println(solve()) }
