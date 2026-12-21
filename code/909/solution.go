package main

import (
	"fmt"
)

const mod int64 = 1000000000

func f(x int64) int64 { return x * (x + 1) % mod }

func solve() int64 {
	const x = 42
	base, value := f(x), int64(1)
	for e := x; e > 0; e /= 2 {
		if e%2 == 1 {
			value = value * base % mod
		}
		base = base * base % mod
	}
	return f(f(value))
}

func main() {
	fmt.Println(solve())
}
