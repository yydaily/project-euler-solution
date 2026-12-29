package main

import "fmt"

func isOddComposite(n int) bool {
	for d := 3; d*d <= n; d += 2 {
		if n%d == 0 {
			return true
		}
	}
	return false
}

func powerOfTen(exponent int, modulus int64) int64 {
	result, base := int64(1), int64(10)
	for exponent > 0 {
		if exponent%2 != 0 {
			result = result * base % modulus
		}
		base = base * base % modulus
		exponent /= 2
	}
	return result
}

func main() {
	total, count := 0, 0
	for n := 3; count < 25; n += 2 {
		if n%3 == 0 || n%5 == 0 || !isOddComposite(n) {
			continue
		}
		// A(n) divides n-1 exactly when 10^(n-1) is 1 modulo 9n.
		if powerOfTen(n-1, 9*int64(n)) == 1 {
			total += n
			count++
		}
	}
	fmt.Println(total)
}
