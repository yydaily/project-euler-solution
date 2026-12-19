package main

import (
	"fmt"
)

const mod int64 = 10000000000000000

func matching(n int64, k, l int) int64 {
	bits := 0
	for t := n; t > 0; t /= 2 {
		bits++
	}
	zero := bits * (1 << (k - 1))
	size := 2*zero + 1
	count, sum := make([]int64, size), make([]int64, size)
	exact := zero
	var prefix int64
	for i := bits - 1; i >= 0; i-- {
		step := (1 << (i % k)) - (1 << (i % l))
		next, total := make([]int64, size), make([]int64, size)
		for d, c := range count {
			if c == 0 && sum[d] == 0 {
				continue
			}
			for b := 0; b <= 1; b++ {
				j := d + b*step
				next[j] = (next[j] + c) % mod
				total[j] = (total[j] + 2*sum[d] + int64(b)*c) % mod
			}
		}
		bit := (n >> i) & 1
		if bit == 1 {
			next[exact]++
			total[exact] = (total[exact] + 2*prefix) % mod
			exact += step
		}
		prefix = 2*prefix + bit
		count, sum = next, total
	}
	if exact == zero {
		sum[zero] += n
	}
	return sum[zero] % mod
}
func solve() int64 {
	var ans int64
	for k := 3; k <= 6; k++ {
		for l := 1; l <= k-2; l++ {
			ans += matching(mod, k, l)
		}
	}
	return ans % mod
}
func main() { fmt.Printf("%016d\n", solve()) }
