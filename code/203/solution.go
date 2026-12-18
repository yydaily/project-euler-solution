package main

import "fmt"

func squarefree(v int64) bool {
	// All prime factors of C(n, k) divide n!, with n <= 50.
	for _, p := range [...]int64{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47} {
		if v%(p*p) == 0 {
			return false
		}
	}
	return true
}

func main() {
	values := map[int64]bool{1: true}
	for n := int64(0); n <= 50; n++ {
		value := int64(1)
		for k := int64(1); k <= n/2; k++ {
			value = value * (n - k + 1) / k
			values[value] = true
		}
	}
	var sum int64
	for v := range values {
		if squarefree(v) {
			sum += v
		}
	}
	fmt.Println(sum)
}
