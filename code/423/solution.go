package main

import "fmt"

func main() {
	const limit, mod = 50000000, 1000000007
	composite := make([]bool, limit+1)
	for i := 2; i*i <= limit; i++ {
		if !composite[i] {
			for j := i * i; j <= limit; j += i {
				composite[j] = true
			}
		}
	}
	inv := make([]int32, limit)
	inv[1] = 1
	var k, r int64
	var count, boundary, total int64 = 6, 6, 6
	for i := int64(1); i < limit; i++ {
		if i > 1 {
			inv[i] = int32(mod - mod/i*int64(inv[mod%i])%mod)
		}
		if !composite[i+1] {
			k++
			scaled := boundary * int64(inv[k]) % mod
			count = (6*count + scaled*r) % mod
			boundary = scaled * i % mod
		} else {
			r++
			count = (6*count - boundary + mod) % mod
			boundary = boundary * (5 * i) % mod * int64(inv[r]) % mod
		}
		total += count
	}
	fmt.Println(total % mod)
}
