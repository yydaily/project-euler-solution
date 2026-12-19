package main

import (
	"fmt"
)

const mod int64 = 1234567890

func solve(n int64) int64 {
	var cnt []int64
	for x := n; x > 0; x /= 2 {
		cnt = append(cnt, (x-x/2)%mod)
	}
	v := n % mod
	winning := v * v % mod * v % mod
	for i, a := range cnt {
		for j, b := range cnt {
			k := i ^ j // Only this third value gives a losing position.
			if k < len(cnt) {
				winning = (winning - a*b%mod*cnt[k]) % mod
			}
		}
	}
	return (winning + mod) % mod
}
func main() { fmt.Println(solve(123456787654321)) }
