package main

import "fmt"

func squares(n int64) int64 {
	// Polynomial differences also work across negative indices.
	return n * (n + 1) * (2*n + 1) / 6
}

func solve(length int64) int64 {
	seed := 123456
	var mass, moment, initial int64
	for i := int64(1); i <= length; i++ {
		if seed&1 == 1 {
			seed = (seed >> 1) ^ 926252
		} else {
			seed >>= 1
		}
		beans := int64(seed&2047) + 1
		mass += beans
		moment += i * beans
		initial += i * i * beans
	}
	// A consecutive interval of mass+1 bowls, with one missing bean.
	offset := moment - mass*(mass-1)/2
	rem := (offset%mass + mass) % mass
	left := (offset - rem) / mass
	right := left + mass
	gap := right - rem
	return (squares(right) - squares(left-1) - gap*gap - initial) / 2
}

func main() { fmt.Println(solve(1500)) }
