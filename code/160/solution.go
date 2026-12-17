package main

import "fmt"

const mod = 3125 // 5^5

func power(base int, exponent int64) int {
	result := 1
	for exponent > 0 {
		if exponent&1 != 0 {
			result = result * base % mod
		}
		base = base * base % mod
		exponent /= 2
	}
	return result
}

func main() {
	var prefix [mod + 1]int
	prefix[0] = 1
	for i := 1; i <= mod; i++ {
		factor := i
		if i%5 == 0 {
			factor = 1
		}
		prefix[i] = prefix[i-1] * factor % mod
	}

	unit := 1
	var fives int64
	for n := int64(1000000000000); n > 0; n /= 5 {
		// Each complete block has product -1 modulo 5^5.
		if n/mod%2 != 0 {
			unit = mod - unit
		}
		unit = unit * prefix[n%mod] % mod
		fives += n / 5
	}

	// The result is divisible by 32. Solve for its quotient modulo 3125.
	inverseTwo := (mod + 1) / 2
	k := unit * power(inverseTwo, fives+5) % mod
	fmt.Printf("%05d\n", 32*k)
}
