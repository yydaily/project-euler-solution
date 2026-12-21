package main

import (
	"fmt"
)

const mod int64 = 1000000007

func power(x int64, e int) int64 {
	result := int64(1)
	for e > 0 {
		if e%2 == 1 {
			result = result * x % mod
		}
		x = x * x % mod
		e /= 2
	}
	return result
}

func solve(n int) int64 {
	composite := make([]bool, n+1)
	var exps, counts []int
	for p := 2; p <= n; p++ {
		if composite[p] {
			continue
		}
		if p <= n/p {
			for j := p * p; j <= n; j += p {
				composite[j] = true
			}
		}
		e := 0
		for x := n / p; x > 0; x /= p {
			e += x
		}
		if len(exps) == 0 || exps[len(exps)-1] != e {
			exps = append(exps, e)
			counts = append(counts, 0)
		}
		counts[len(counts)-1]++
	}
	var total int64
	for start := 1; start <= exps[0]; {
		end := exps[0]
		ways := int64(1)
		for i, e := range exps {
			if e < start {
				break
			}
			q := e / start
			if e/q < end {
				end = e / q
			}
			ways = ways * power(int64(q+1), counts[i]) % mod
		}
		total = (total + int64(end-start+1)*(ways-1)) % mod
		start = end + 1
	}
	return (total + mod) % mod
}

func main() {
	fmt.Println(solve(10000000))
}
