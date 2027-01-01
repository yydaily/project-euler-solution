package main

import (
	"fmt"
)

const p int64 = 10000019
const mod = p * p

var fac = make([]int64, p)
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
	// Reflected factorials give both H[i] and H[p-1-i].
	wilson := (fac[p-1] + 1) / p
	for i := int64(1); i <= (p-1)/2; i++ {
		pair := mul(fac[i], fac[p-1-i])
		if i%2 == 1 {
			pair = mod - pair
		}
		h[i] = int32((wilson + p - (pair+1)/p) % p)
		h[p-1-i] = h[i]
	}
}

func choose(n, k int64) int64 {
	if k < 0 || k > n {
		return 0
	}
	r, value := n-k, int64(1)
	var correction, carries int64
	wilson := (fac[p-1] + 1) / p
	for n > 0 {
		a, b, c := n%p, k%p, r%p
		n, k, r = n/p, k/p, r/p
		carries += n - k - r
		if carries >= 2 {
			return 0
		}
		value = mul(value, mul(fac[a], mul(fac[p-1-b], fac[p-1-c])))
		if (b+c)%2 == 1 {
			value = mod - value
		}
		correction += n%p*int64(h[a]) - (k%p+1)*int64(h[b]) - (r%p+1)*int64(h[c]) + 2*wilson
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
