package main

import "fmt"

func main() {
	const p int64 = 61
	modulus := int64(1)
	for i := 0; i < 10; i++ {
		modulus *= p
	}
	var result, weight, tail int64
	s := int64(290797)
	for i := 1; i <= 10000000; i++ {
		s = s * s % 50515093
		if i < 10 {
			weight = weight*p + 1
			result += s % p * weight
		} else {
			tail += s % p
		}
	}
	// (p - 1) * weight is -1 modulo p^10. Reduce before multiplying.
	weight = (modulus - 1) / (p - 1)
	result += tail%(p-1)*weight - tail/(p-1)
	fmt.Println((result + modulus) % modulus)
}
