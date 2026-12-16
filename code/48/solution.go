package main

import "fmt"

const split int64 = 100_000
const mod = split * split

func multiplyMod(a, b int64) int64 {
	// The product of the two high parts is a multiple of 10^10.
	// Each remaining product has a factor below 10^5, so it fits in 64 bits.
	low := a % split
	return (low*b + (a-low)*(b%split)) % mod
}

func selfPower(n int) int64 {
	result, base := int64(1), int64(n)
	for exponent := n; exponent > 0; exponent >>= 1 {
		if exponent&1 != 0 {
			result = multiplyMod(result, base)
		}
		base = multiplyMod(base, base)
	}
	return result
}

func lastTenDigits(limit int) int64 {
	var sum int64
	for n := 1; n <= limit; n++ {
		// Multiples of 10 contribute at least ten trailing zeros.
		if n%10 != 0 {
			sum += selfPower(n)
		}
	}
	return sum % mod
}

func main() {
	fmt.Printf("%010d\n", lastTenDigits(1000))
}
