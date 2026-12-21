package main

import (
	"fmt"
)

const p int64 = 10000019
const mod = p * p

var fac, inv = make([]int64, p), make([]int64, p)
var h = make([]int32, p)

func mul(a, b int64) int64 {
	x, y := a%p, b%p
	return (x*y + (a/p*y+b/p*x)%p*p) % mod
}

func tables() {
	fac[0] = 1
	for i := int64(1); i < p; i++ {
		fac[i] = mul(fac[i-1], i)
	}
	// Wilson's theorem gives fac[p-1] = -1 mod p.
	inv[p-1] = mod - 2 - fac[p-1]
	for i := p - 1; i > 0; i-- {
		inv[i-1] = mul(inv[i], i)
	}
	for i := int64(1); i < p; i++ {
		h[i] = int32((int64(h[i-1]) + fac[i-1]%p*(inv[i]%p)) % p)
	}
}

func choose(n, k int64) int64 {
	if k < 0 || k > n {
		return 0
	}
	r, value := n-k, int64(1)
	var correction, carries int64
	for n > 0 {
		a, b, c := n%p, k%p, r%p
		n, k, r = n/p, k/p, r/p
		carries += n - k - r
		if carries >= 2 {
			return 0
		}
		value = mul(value, mul(fac[a], mul(inv[b], inv[c])))
		correction += n%p*int64(h[a]) - k%p*int64(h[b]) - r%p*int64(h[c])
	}
	if carries == 1 {
		return (p - value%p) * p
	}
	return mul(value, 1+(correction%p+p)%p*p)
}

func solve(n, k int64) int64 {
	tables()
	var total int64
	for j := int64(0); j <= k/n; j++ {
		m, t := n*(n-2*j), k-n*j
		coeff := choose(m-t, t) + choose(m-t-1, t-1)
		term := mul(choose(n, j), coeff%mod)
		if n*j%2 == 1 {
			term = mod - term
		}
		total = (total + term) % mod
	}
	return total
}

func main() {
	fmt.Println(solve(1000000000, 1000000000000000))
}
