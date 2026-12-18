package main

import "fmt"

func count(bits int) int {
	// Count strings without adjacent ones by their last bit.
	zero, one := 1, 0
	for i := 0; i < bits; i++ {
		zero, one = zero+one, zero
	}
	// Removing zero and including 2^bits cancel each other.
	return zero + one
}

func main() { fmt.Println(count(30)) }
