package main

import (
	"fmt"
)

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func power(base, exp, mod int64) int64 {
	result := int64(1)
	for exp > 0 {
		if exp&1 != 0 {
			result = result * base % mod
		}
		base = base * base % mod
		exp >>= 1
	}
	return result
}

func solve(n int64) int64 {
	var total int64
	for m := int64(2); m < n; m++ {
		mod := 7*m + 10
		// The difference is coprime to 3. Use the residue of 4/3.
		for mod%3 == 0 {
			mod /= 3
		}
		r := (4 + (3-mod%3)*mod) / 3
		value := 2*power(r, m-1, mod) - 1
		if value < 0 {
			value = -value
		}
		total += 6 * gcd(mod, value)
	}
	return total
}
func main() { fmt.Println(solve(10000000)) }
