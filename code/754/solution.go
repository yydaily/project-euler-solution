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
	limit := n / 2
	// mu[i] corresponds to 2*i+1.
	mu := make([]int8, (limit+1)/2+1)
	for i := range mu {
		mu[i] = 2
	} // unvisited
	mu[0] = 1
	for p := 3; p <= limit; p += 2 {
		if mu[p/2] != 2 {
			continue
		}
		for j := p; j <= limit; j += 2 * p {
			if mu[j/2] == 2 {
				mu[j/2] = -1
			} else {
				mu[j/2] = -mu[j/2]
			}
		}
		if p <= limit/p {
			for j := p * p; j <= limit; j += 2 * p * p {
				mu[j/2] = 0
			}
		}
	}
	var top, bottom, factorial, h int64 = 1, 1, 1, 1
	k := 1
	for right := limit; right > 0; {
		q := n / right
		left := n / (q + 1)
		var pos, neg int64 = 1, 1
		var balance int64
		for d := left + 1; d <= right; d++ {
			var sign int8
			if d%2 == 1 {
				sign = mu[d/2]
			} else if d%4 == 2 {
				sign = -mu[d/4]
			}
			switch sign {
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
