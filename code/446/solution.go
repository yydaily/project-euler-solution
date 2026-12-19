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

func main() {
	const limit, mod = 10000001, 1000000007
	composite := make([]bool, limit+1)
	for p := 2; p*p <= limit; p++ {
		if !composite[p] {
			for j := p * p; j <= limit; j += p {
				composite[j] = true
			}
		}
	}
	rest := make([]int64, limit+1)
	product := make([]int64, limit+1)
	for i := int64(0); i <= limit; i++ {
		rest[i] = (i*i + 1) >> (i & 1)
		product[i] = 1
	}
	for p := int64(5); p <= limit; p += 4 {
		if composite[p] {
			continue
		}
		var root int64
		for a := int64(2); ; a++ {
			root = power(a, (p-1)/4, p)
			if root != 1 && root != p-1 {
				break
			}
		}
		for _, start := range [2]int64{root, p - root} {
			for i := start; i <= limit; i += p {
				factor := p
				rest[i] /= p
				for rest[i]%p == 0 {
					factor *= p
					rest[i] /= p
				}
				product[i] = product[i] * ((factor + 1) % mod) % mod
			}
		}
	}
	for i, r := range rest {
		if r > 1 {
			product[i] = product[i] * ((r + 1) % mod) % mod
		}
	}
	var sum int64
	for n := int64(1); n < limit; n++ {
		term := product[n-1] * product[n+1] % mod
		if n%2 == 0 {
			term *= 5
		}
		square := n * n % mod
		sum += term - square*square%mod - 4
	}
	fmt.Println((sum%mod + mod) % mod)
}
