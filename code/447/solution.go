package main

import (
	"fmt"
	"math"
)

const mod = 1000000007

func triangle(x int64) int64 {
	x %= mod
	return x * (x + 1) / 2 % mod
}

func divisorSum(x int64) int64 {
	root := int64(math.Sqrt(float64(x)))
	total := -root * triangle(root)
	for i := int64(1); i <= root; i++ {
		q := x / i
		total += i*q%mod + triangle(q)
	}
	return (total%mod + mod) % mod
}

func main() {
	const n, bound, cutoff = 100000000000000, 10000000, 1000000
	mu := make([]int8, bound+1)
	composite := make([]bool, bound+1)
	for i := 1; i <= bound; i++ {
		mu[i] = 1
	}
	for p := 2; p <= bound; p++ {
		if composite[p] {
			continue
		}
		for j := p; j <= bound; j += p {
			mu[j] *= -1
		}
		if p > bound/p {
			continue
		}
		for j := p * p; j <= bound; j += p {
			composite[j] = true
		}
		for j := p * p; j <= bound; j += p * p {
			mu[j] = 0
		}
	}
	small := make([]int64, cutoff+1)
	for i := 1; i <= cutoff; i++ {
		for j := i; j <= cutoff; j += i {
			small[j] += int64(i)
		}
	}
	for i := 1; i <= cutoff; i++ {
		small[i] = (small[i] + small[i-1]) % mod
	}
	total := -triangle(n)
	for d := int64(1); d <= bound; d++ {
		if mu[d] == 0 {
			continue
		}
		x := n / (d * d)
		var t int64
		if x <= cutoff {
			t = small[x]
		} else {
			t = divisorSum(x)
		}
		total += int64(mu[d]) * d * t % mod
	}
	fmt.Println((total%mod + mod) % mod)
}
