package main

import "fmt"

func power(exponent int64) int64 {
	const modulus = 100000000
	var base, result int64 = 1777, 1
	for exponent > 0 {
		if exponent&1 != 0 {
			result = result * base % modulus
		}
		base = base * base % modulus
		exponent >>= 1
	}
	return result
}

func main() {
	value := int64(1)
	for height := 1; height <= 1855; height++ {
		// The period of powers of 1777 modulo 10^8 divides 10^8.
		next := power(value)
		if next == value {
			break
		}
		value = next
	}
	fmt.Printf("%08d\n", value)
}
