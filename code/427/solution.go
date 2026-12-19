package main

import "fmt"

func main() {
	const n, mod = 7500000, 1000000009
	fact := make([]int64, n+1)
	inv := make([]int64, n+1)
	left := make([]int64, n+1)
	right := make([]int64, n+1)
	fact[0], left[0], inv[1] = 1, 1, 1
	for i := int64(1); i <= n; i++ {
		if i > 1 {
			inv[i] = mod - mod/i*inv[mod%i]%mod
		}
		fact[i] = fact[i-1] * i % mod
		left[i] = left[i-1] * n % mod * inv[i] % mod
		if i == 1 {
			right[i] = 1
		} else {
			right[i] = right[i-1] * (mod + 1 - n) % mod * inv[i] % mod
		}
	}
	var total int64
	for k := int64(1); k <= n; k++ {
		for j, m := int64(1), n-k; m >= 0; j, m = j+1, m-k {
			weight := ((n-1)*m + n*j) % mod
			term := fact[m+j-1] * left[m] % mod
			total += term * right[j] % mod * weight % mod
		}
	}
	fmt.Println(total % mod)
}
