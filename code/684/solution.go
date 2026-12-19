package main

import (
	"fmt"
)

const mod int64 = 1000000007

func prefix(k int64) int64 {
	power, base, r := int64(1), int64(10), k%9
	for q := k / 9; q > 0; q /= 2 {
		if q%2 == 1 {
			power = power * base % mod
		}
		base = base * base % mod
	}
	return ((6+r*(r+3)/2)*power - k%mod - 6 + 2*mod) % mod
}
func solve() int64 {
	var a, b, ans int64 = 0, 1, 0
	for i := 2; i <= 90; i++ {
		a, b = b, a+b
		ans += prefix(b)
	}
	return ans % mod
}
func main() { fmt.Println(solve()) }
