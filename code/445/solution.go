package main

import "fmt"

func power(a, e, mod int64) int64 {
	r := int64(1)
	for ; e > 0; e >>= 1 {
		if e&1 != 0 {
			r = r * a % mod
		}
		a = a * a % mod
	}
	return r
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func main() {
	const n, mod = 10000000, 1000000007
	factor := make([]int32, n+1)
	powers := make([]int32, n+1)
	inverse := make([]int32, n+2)
	for p := 2; p*p <= n; p++ {
		if factor[p] == 0 {
			for j := p * p; j <= n; j += p {
				factor[j] = int32(p)
			}
		}
	}
	for i := 1; i <= n; i++ {
		powers[i] = 1
	}
	var total, product int64 = 0, 1
	for k := 1; k <= n/2; k++ {
		common := gcd(n+1, k)
		for side, x := range [2]int32{int32((n + 1 - k) / common), int32(k / common)} {
			for x > 1 {
				p := factor[x]
				if p == 0 {
					p = x
				}
				old, value := powers[p], powers[p]
				for x%p == 0 {
					x /= p
					if side == 0 {
						value *= p
					} else {
						value /= p
					}
				}
				powers[p] = value
				if old > 1 {
					if inverse[old+1] == 0 {
						inverse[old+1] = int32(power(int64(old+1), mod-2, mod))
					}
					product = product * int64(inverse[old+1]) % mod
				}
				if value > 1 {
					product = product * int64(value+1) % mod
				}
			}
		}
		total += product
		if 2*k != n {
			total += product
		}
	}
	fmt.Println((total - power(2, n, mod) + 2 + mod) % mod)
}
