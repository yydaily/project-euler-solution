package main

import (
	"fmt"
)

const mod int64 = 1000000007

func power(x, e int64) int64 {
	result := int64(1)
	for ; e > 0; e /= 2 {
		if e%2 == 1 {
			result = result * x % mod
		}
		x = x * x % mod
	}
	return result
}

func solve(n int) int64 {
	mu := make([]int8, n+1)
	for i := range mu {
		mu[i] = 2
	} // unvisited
	mu[1] = 1
	for p := 2; p <= n; p++ {
		if mu[p] != 2 {
			continue
		}
		for j := p; j <= n; j += p {
			if mu[j] == 2 {
				mu[j] = -1
			} else {
				mu[j] = -mu[j]
			}
		}
		if p <= n/p {
			for j := p * p; j <= n; j += p * p {
				mu[j] = 0
			}
		}
	}
	var top, bottom, factorial, h int64 = 1, 1, 1, 1
	k := 1
	for right := n; right > 0; {
		q := n / right
		left := n / (q + 1)
		var pos, neg int64 = 1, 1
		var balance int64
		for d := left + 1; d <= right; d++ {
			switch mu[d] {
			case 1:
				pos = pos * int64(d) % mod
				balance++
			case -1:
				neg = neg * int64(d) % mod
				balance--
			}
		}
		for k < q {
			factorial = factorial * int64(k) % mod
			h = h * factorial % mod
			k++
		}
		e := int64(q) * int64(q-1) / 2
		top = top * power(pos, e) % mod
		bottom = bottom * power(neg, e) % mod
		if balance > 0 {
			top = top * power(h, balance) % mod
		} else if balance < 0 {
			bottom = bottom * power(h, -balance) % mod
		}
		right = left
	}
	return top * power(bottom, mod-2) % mod
}
func main() { fmt.Println(solve(100000000)) }
