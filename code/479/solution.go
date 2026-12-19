package main

import "fmt"

const mod int64 = 1000000007

func power(a, n int64) int64 {
	result := int64(1)
	for n > 0 {
		if n&1 != 0 {
			result = result * a % mod
		}
		a = a * a % mod
		n >>= 1
	}
	return result
}

func solve(n int64) int64 {
	inv := make([]int64, n+1)
	inv[1] = 1
	var sum int64
	for k := int64(2); k <= n; k++ {
		// mod = q*k+r gives inv(k) = -q*inv(r) modulo mod.
		inv[k] = mod - mod/k*inv[mod%k]%mod
		a := (mod + 1 - k*k%mod) % mod
		factor := inv[k] * inv[k] % mod
		series := a * (mod + 1 - power(a, n)) % mod
		sum = (sum + series*factor) % mod
	}
	return sum
}

func main() { fmt.Println(solve(1000000)) }
