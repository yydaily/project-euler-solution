package main

import "fmt"

const mod int64 = 1000000007

func solve(n int64) int64 {
	groups, trios := n/4, n/3
	fact, inv := make([]int64, n+1), make([]int64, n+1)
	free, choose, coeff := make([]int64, trios+1), make([]int64, groups+1), make([]int64, 2*groups+1)
	fact[0], inv[1], free[0], choose[0], coeff[0] = 1, 1, 1, 1, 1
	for i := int64(1); i <= n; i++ {
		fact[i] = fact[i-1] * i % mod
		if i > 1 {
			inv[i] = mod - mod/i*inv[mod%i]%mod
		}
	}
	for i := int64(1); i <= trios; i++ {
		free[i] = free[i-1] * inv[i] % mod * inv[6] % mod
	}
	for i := int64(1); i <= groups; i++ {
		choose[i] = choose[i-1] * (groups - i + 1) % mod * inv[i] % mod * 8 % mod
	}
	var total int64
	for k := int64(0); k <= groups; k++ {
		t := groups - k
		// coeff[d] is the coefficient of x^d in (1-6x+3x^2)^k.
		for d := int64(0); d <= 2*k && d+t <= trios; d++ {
			singles := n - 3*t - 2*d
			count := fact[singles] * free[trios-d-t] % mod
			total = (total + choose[t]*coeff[d]%mod*count) % mod
		}
		if k == groups {
			break
		}
		for d := 2*k + 2; d >= 1; d-- {
			v := coeff[d] - 6*coeff[d-1] + 6*mod
			if d >= 2 {
				v += 3 * coeff[d-2]
			}
			coeff[d] = v % mod
		}
	}
	return total
}
func main() { fmt.Println(solve(600)) }
