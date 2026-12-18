package main

import "fmt"

func main() {
	// 10^25 consists of the bits of 5^25 followed by 25 zero bits.
	n := int64(1)
	for i := 0; i < 25; i++ {
		n *= 5
	}
	bit := int64(1)
	for bit <= n/2 {
		bit *= 2
	}

	// For the prefix m, keep f(m) and f(m-1), starting with f(-1) = 0.
	var current, previous int64 = 1, 0
	for ; bit > 0; bit >>= 1 {
		if n&bit != 0 {
			previous += current
		} else {
			current += previous
		}
	}
	fmt.Println(current + 25*previous)
}
