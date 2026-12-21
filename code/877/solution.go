package main

import (
	"fmt"
)

func solve() int64 {
	var a, b, answer int64 = 0, 3, 0
	for b <= 1000000000000000000 {
		answer ^= b
		a, b = b, a^(b<<1)
	}
	return answer
}

func main() {
	fmt.Println(solve())
}
