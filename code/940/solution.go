package main

import (
	"fmt"
)

const mod int64 = 1123581313

type pair struct{ a, b int64 }

func multiply(x, y pair) pair {
	cross := x.b * y.b % mod
	return pair{(x.a*y.a + cross) % mod, (x.a*y.b + x.b*y.a + 3*cross) % mod}
}

func powers(base pair, k int) pair {
	prev, curr := base, base
	var sum pair
	for i := 2; i <= k; i++ {
		sum.a = (sum.a + curr.a) % mod
		sum.b = (sum.b + curr.b) % mod
		prev, curr = curr, multiply(prev, curr)
	}
	return sum
}

func solve(k int) int64 {
	return multiply(powers(pair{0, 1}, k), powers(pair{mod - 1, 1}, k)).b
}

func main() {
	fmt.Println(solve(50))
}
