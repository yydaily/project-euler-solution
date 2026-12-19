package main

import "fmt"

const mod int64 = 1000000000

func expected(k, a, b, c, cross, power int64) int64 {
	// Directed walks b -> a and a -> c, plus the extra round trips.
	first := (b-a)*(2*k-a-b) + (c-a)*(a+c-2)
	extra := (k - 1) * (c - a) % mod * (cross + power - 3) % mod
	return ((first+extra)%mod + mod) % mod
}
func solve(limit int) int64 {
	var k, a, b, c, power int64 = 1, 1, 1, 1, 1
	var cross, same, total int64 = 1, 0, 0
	for n := 1; n <= limit; n++ {
		k, a, b, c = k*10%mod, a*3%mod, b*6%mod, c*9%mod
		power = power * 2 % mod
		total += expected(k, a, b, c, cross, power)
		cross, same = (cross+same)%mod, 2*cross%mod
	}
	return total % mod
}
func main() { fmt.Printf("%09d\n", solve(10000)) }
