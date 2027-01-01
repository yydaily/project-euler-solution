package main

import (
	"fmt"
)

const mod = 1000000007

func power(a int64, e int) int64 {
	r := int64(1)
	for ; e > 0; e /= 2 {
		if e%2 == 1 {
			r = r * a % mod
		}
		a = a * a % mod
	}
	return r
}

func solve(n, suits int) int64 {
	size := 1
	for size < n {
		size *= 2
	}
	f, inv := make([]int32, size), make([]int32, n+1)
	inv[1] = 1
	for i := 2; i <= n; i++ {
		inv[i] = mod - int32(int64(mod/i)*int64(inv[mod%i])%mod)
	}
	// Parity-restricted tails of the one-suit distribution.
	even, x := power(2, n-1), int64(1)
	for m := 0; 2*m < n; m++ {
		odd := (even + mod - x) % mod
		y := x * int64(n-2*m-1) % mod * int64(inv[m+1]) % mod
		nextX := y * int64(n-2*m-2) % mod * int64(inv[n-m-1]) % mod
		nextEven := (odd + mod - y + nextX) % mod * ((mod + 1) / 2) % mod
		f[2*m] = int32((even + mod - nextEven) % mod)
		if 2*m+1 < n {
			f[2*m+1] = int32((odd + mod - nextEven + nextX) % mod)
		}
		even, x = nextEven, nextX
	}
	f[0] = (f[0] + 1) % mod
	for h := 1; h < size; h *= 2 {
		for i := 0; i < size; i += 2 * h {
			for j := i; j < i+h; j++ {
				a, b := f[j], f[j+h]
				plus, minus := a+b, a-b
				if plus >= mod {
					plus -= mod
				}
				if minus < 0 {
					minus += mod
				}
				f[j], f[j+h] = plus, minus
			}
		}
	}
	var total int64
	for _, v := range f {
		total += power(int64(v), suits)
	}
	return total % mod * power(int64(size), mod-2) % mod
}

func main() {
	fmt.Println(solve(10000000, 10000000))
}
