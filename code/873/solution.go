package main

import (
	"fmt"
)

const mod int64 = 1000000007

func solve(p, q, r int64) int64 {
	if r < 2 {
		return 0
	}
	n, left := p+q, r-2
	var term, den, sum int64 = 1, 1, 0
	for i := int64(1); i <= n; i++ {
		term = term * (left + i) % mod
		den = den * i % mod
	}
	for k := int64(1); k <= p && k <= q; k++ {
		sum = (sum + 2*term) % mod
		if left < 2 {
			break
		}
		top := n + left
		scale := k * top % mod * (top - 1) % mod
		den = den * scale % mod
		term = term * left % mod * (left - 1) % mod
		sum = (sum*scale + term*(n-2*k)) % mod
		if left < 4 {
			break
		}
		scale = k * (top - 2) % mod * (top - 3) % mod
		den = den * scale % mod
		sum = sum * scale % mod
		term = term * (p - k) % mod * (q - k) % mod
		term = term * (left - 2) % mod * (left - 3) % mod
		left -= 4
	}
	for e := mod - 2; e > 0; e /= 2 {
		if e%2 == 1 {
			sum = sum * den % mod
		}
		den = den * den % mod
	}
	return sum
}

func main() {
	fmt.Println(solve(1000000, 10000000, 100000000))
}
