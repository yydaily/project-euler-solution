package main

import (
	"fmt"
)

const mod int64 = 1000000007

func solve(n int) int64 {
	k := n / 2
	a := int64(1)
	for e, x := k, int64(2); e > 0; e, x = e/2, x*x%mod {
		if e%2 != 0 {
			a = a * x % mod
		}
	}
	b := a * a % mod
	c := a * b % mod
	regular := ((c-a)*166666668 + b - a) % mod
	special := (2*(b-1)*333333336 - int64(k)) % mod
	extra := b
	if n%2 != 0 {
		extra = regular + c
	}
	return (regular + special + extra + 3*mod) % mod
}
func main() { fmt.Println(solve(12345678)) }
