package main

import (
	"fmt"
	"math"
)

const mod int64 = 715827883

func triangle(x int64) int64 {
	x %= mod
	return x * (x + 1) / 2 % mod
}

func solve(n int64) int64 {
	r := int64(math.Sqrt(float64(n)))
	h := n / (r + 1)
	counts, sums := make([]int64, r+h+1), make([]int64, r+h+1)
	for i := int64(1); i <= r+h; i++ {
		x := i
		if i > r {
			x = n / (i - r)
		}
		counts[i] = x - 1
		if x < 1<<31 {
			sums[i] = x*(x+1)/2 - 1
		} else {
			sums[i] = triangle(x) - 1
		}
	}
	large := n >> 31
	var answer int64
	for p := int64(2); p <= r; p++ {
		if counts[p] == counts[p-1] {
			continue
		}
		c, s := counts[p-1], sums[p-1]
		end := n / (p * p)
		if end > h {
			end = h
		}
		for i := int64(1); i <= end && i <= large; i++ {
			j := i * p
			k := r + j
			if j > h {
				k = n / j
			}
			counts[r+i] -= counts[k] - c
			sums[r+i] = (sums[r+i] - p*((sums[k]-s)%mod)) % mod
		}
		for i := large + 1; i <= end; i++ {
			j := i * p
			k := r + j
			if j > h {
				k = n / j
			}
			counts[r+i] -= counts[k] - c
			sums[r+i] -= p * (sums[k] - s)
		}
		top := r
		for q := r / p; q >= p; q-- {
			dc, ds := counts[q]-c, p*(sums[q]-s)
			for i := top; i >= q*p; i-- {
				counts[i] -= dc
				sums[i] -= ds
			}
			top = q*p - 1
		}
		x := n / p
		answer += (p - 2) * triangle(x)
		for x /= p; x > 0; x /= p {
			answer += (p - 1) * triangle(x)
		}
		answer %= mod
	}
	for i := int64(1); i <= h; i++ {
		j, k := r+i, r+i+1
		if i == h {
			k = r
		}
		weight := sums[j] - sums[k] - 2*(counts[j]-counts[k])
		answer = (answer + weight%mod*triangle(i)) % mod
	}
	return (answer + mod) % mod
}

func main() {
	fmt.Println(solve(1000000000000))
}
