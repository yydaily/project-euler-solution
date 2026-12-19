package main

import (
	"fmt"
)

const mod int64 = 123454321
const inv int64 = 96007682 // inverse of 999999 modulo mod
func series(count int64) int64 {
	base, power := int64(1000000), int64(1)
	for ; count > 0; count >>= 1 {
		if count&1 != 0 {
			power = power * base % mod
		}
		base = base * base % mod
	}
	return (power - 1 + mod) * inv % mod
}
func solve(n int64) int64 {
	digits := [6]int64{1, 2, 3, 4, 3, 2}
	pos := 0
	var total int64
	for i := int64(1); i <= 15 && i <= n; i++ {
		var first, tail int64
		for left := i; left > 0; pos = (pos + 1) % 6 {
			first = first*10 + digits[pos]
			left -= digits[pos]
		}
		// The next term in this class appends exactly six digits.
		for j := 0; j < 6; j++ {
			tail = tail*10 + digits[(pos+j)%6]
		}
		count, shift := (n-i)/15+1, tail*inv%mod
		total += (first+shift)*series(count)%mod - (count%mod)*shift%mod
	}
	return (total%mod + mod) % mod
}
func main() { fmt.Println(solve(100000000000000)) }
