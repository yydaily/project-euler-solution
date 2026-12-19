package main

import "fmt"

const mod int64 = 999999937

func inverse(a int64) int64 {
	result := int64(1)
	for e := mod - 2; e > 0; e >>= 1 {
		if e&1 != 0 {
			result = result * a % mod
		}
		a = a * a % mod
	}
	return result
}
func choose(n, k int64) int64 {
	// Lucas: one small binomial coefficient per base-mod digit.
	top, bottom := int64(1), int64(1)
	for k > 0 {
		a, b := n%mod, k%mod
		if b > a {
			return 0
		}
		b = min(b, a-b)
		for j := int64(1); j <= b; j++ {
			top = top * (a - j + 1) % mod
			bottom = bottom * j % mod
		}
		n /= mod
		k /= mod
	}
	return top * inverse(bottom) % mod
}
func coefficient(n, m, d int64) int64 { return choose(n, d) * choose(n-d-1, m-d-1) % mod }
func main()                           { fmt.Println(coefficient(10000000000000, 1000000000000, 10000)) }
