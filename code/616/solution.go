package main

import (
	"fmt"
)

func solve(size int64) int64 {
	limit := size * size
	composite, power := make([]bool, size+65), make([]bool, size+1)
	for p := int64(2); p*p <= size+64; p++ {
		if !composite[p] {
			for i := p * p; i <= size+64; i += p {
				composite[i] = true
			}
		}
	}
	var total int64
	for a := int64(2); a <= size; a++ {
		if power[a] {
			continue
		}
		x := a * a
		for b := 2; x <= limit; b++ {
			if x <= size {
				power[x] = true
			}
			if x != 16 && (composite[a] || composite[b]) {
				total += x
			}
			if x > limit/a {
				break
			}
			x *= a
		}
	}
	return total
}
func main() { fmt.Println(solve(1000000)) }
