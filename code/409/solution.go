package main

import "fmt"

const mod = 1_000_000_007

func power(x, n int64) int64 {
	v := int64(1)
	for ; n > 0; n >>= 1 {
		if n&1 != 0 {
			v = v * x % mod
		}
		x = x * x % mod
	}
	return v
}

func winning(n int64) int64 {
	q := power(2, n)
	common, positive, weighted := int64(1), int64(1), int64(1)
	for i := int64(2); i <= n; i += 2 {
		common = common * (q + mod - i) % mod
		positive = positive * (q + mod - i + 1) % mod
		weighted = weighted * (mod + 1 - i) % mod
	}
	if n%2 != 0 {
		positive = positive * (q + mod - n) % mod
		weighted = (mod - weighted) * n % mod
	}
	factor := (q - 1) * power(q, mod-2) % mod
	return factor * common % mod * (positive + mod - weighted) % mod
}

func main() { fmt.Println(winning(10_000_000)) }
