package main

import (
	"fmt"
)

func solve(n, k int) int64 {
	if n < 2 {
		return 0
	}
	if n == 2 {
		return 1
	}
	const mod = 1000000007
	length, size := (n+1)/2, 1
	for size < length {
		size *= 2
	}
	composite := make([]bool, length)
	f := make([]int64, size)
	for p := 3; p*p <= n; p += 2 {
		if !composite[p/2] {
			for i := p * p / 2; i < length; i += p {
				composite[i] = true
			}
		}
	}
	for i := 1; i < length; i++ {
		if !composite[i] {
			f[i] = 1
		}
	}
	f[1]++ // 2 and 3 both map to 1
	for bit := 1; bit < size; bit *= 2 {
		for base := bit; base < size; base += 2 * bit {
			for i := base; i < base+bit; i++ {
				f[i] += f[i-bit]
			}
		}
	}
	// Every positive count is below the prime modulus, so its power is nonzero.
	powers := make([]int64, f[size-1]+1)
	for i, v := range f {
		if v > 0 && powers[v] == 0 {
			x, y := v, int64(1)
			for e := k; e > 0; e >>= 1 {
				if e&1 != 0 {
					y = y * x % mod
				}
				x = x * x % mod
			}
			powers[v] = y
		}
		f[i] = powers[v]
	}
	for bit := 1; bit < size; bit *= 2 {
		for base := bit; base < size; base += 2 * bit {
			for i := base; i < base+bit; i++ {
				f[i] -= f[i-bit]
				if f[i] < 0 {
					f[i] += mod
				}
			}
		}
	}
	var total int64
	for i := 1; i < length; i++ {
		if !composite[i] {
			total += f[i]
		}
	}
	return total % mod
}
func main() { fmt.Println(solve(1_000_000, 999983)) }
