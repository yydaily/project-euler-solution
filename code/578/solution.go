package main

import (
	"fmt"
)

const root = 3162277
const limit = 10000000
const small = 50000

var pi [limit + 1]int32
var mu [root + 1]int8
var least [root + 1]int32
var primes []int64
var table [][]int32

func prepare() {
	for j := range mu {
		mu[j] = 1
	}
	for p := int64(2); p <= limit; p++ {
		if pi[p] != 0 {
			pi[p] = pi[p-1]
			continue
		}
		pi[p] = pi[p-1] + 1
		for j := p * p; j <= limit; j += p {
			pi[j] = -1
		}
		if p > root {
			continue
		}
		primes = append(primes, p)
		for j := p; j <= root; j += p {
			mu[j] = -mu[j]
			if least[j] == 0 {
				least[j] = pi[p]
			}
		}
		for j := p * p; j <= root; j += p * p {
			mu[j] = 0
		}
	}
	table = make([][]int32, pi[999]+1)
	for i := range table {
		table[i] = make([]int32, small)
		for j := range table[i] {
			if i == 0 {
				table[i][j] = int32(j)
			} else {
				table[i][j] = table[i-1][j] - table[i-1][int64(j)/primes[i-1]]
			}
		}
	}
}

func rough(x int64, i int) int64 {
	if i == 0 {
		return x
	}
	if x < small {
		return int64(table[i][x])
	}
	return rough(x, i-1) - rough(x/primes[i-1], i-1)
}

func countValid(x int64, i, cap int) int64 {
	if i > 0 && primes[i-1] >= 1000 {
		// At most two prime factors remain, possibly equal.
		total := int64(1 + max(0, int(pi[x])-i))
		for j := i; j < len(primes) && primes[j]*primes[j] <= x; j++ {
			total += int64(pi[x/primes[j]]) - int64(j)
		}
		return total
	}
	total := rough(x, i)
	for d := int64(2); d*d <= x; d++ {
		if mu[d] != 0 && int(least[d]) > i {
			total += int64(mu[d]) * rough(x/(d*d), i)
		}
	}
	for j := i; j < len(primes) && primes[j]*primes[j] <= x; j++ {
		p := primes[j]
		remaining := x / (p * p)
		for e := 2; remaining > 0 && e <= cap; e++ {
			total += countValid(remaining, j+1, e)
			remaining /= p
		}
	}
	return total
}
func main() { prepare(); fmt.Println(countValid(10000000000000, 0, 43)) }
