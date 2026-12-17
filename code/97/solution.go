package main

import "fmt"

func main() {
	// Factor out 2^10 so products modulo 5^10 fit in 64 bits.
	const factor = 1 << 10
	const mod = 10_000_000_000 / factor
	result, base := int64(28433), int64(2)
	for e := 7830457 - 10; e > 0; e >>= 1 {
		if e&1 != 0 {
			result = result * base % mod
		}
		base = base * base % mod
	}
	fmt.Printf("%010d\n", factor*result+1)
}
